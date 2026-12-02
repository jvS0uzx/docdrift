package check

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/jvS0uzx/docdrift/internal/extract"
	"github.com/jvS0uzx/docdrift/internal/gitignore"
)

type Finding struct {
	extract.Claim
	Reason      string   `json:"reason"`
	Root        string   `json:"root,omitempty"`
	Suggestions []string `json:"suggestions,omitempty"`
}

type Options struct {
	Also    []string
	History bool

	Strict      bool
	GitHub      bool
	GitHubToken string
	GitHubAPI   string

	CheckHome bool
	Home      string
}

type Stats struct {
	Files       int `json:"files"`
	Claims      int `json:"claims"`
	Findings    int `json:"findings"`
	Inactive    int `json:"inactive"`
	Historical  int `json:"historical"`
	Negated     int `json:"negated"`
	Placeholder int `json:"placeholder"`
	Ignored     int `json:"generated"`
	Unresolved  int `json:"unanchored"`
	OutOfScope  int `json:"out_of_scope"`
}

var generated = map[string]bool{
	"node_modules": true, "dist": true, "build": true, "out": true, "target": true,
	"vendor": true, ".venv": true, "venv": true, "__pycache__": true, "_site": true,
	"coverage": true, ".next": true, ".nuxt": true, ".turbo": true,
}

const maxIndexed = 200_000

type root struct {
	dir     string
	ignore  *gitignore.Tree
	index   map[string][]string
	indexed bool
	subdirs []string
	listed  bool
}

type ghResult struct {
	reason string
}

type Checker struct {
	opt    Options
	roots  map[string]*root
	gh     map[string]ghResult
	ghDown string
	client *http.Client
	Stats  Stats
}

func New(opt Options) *Checker {
	if opt.Home == "" {
		opt.Home, _ = os.UserHomeDir()
	}
	if opt.GitHubAPI == "" {
		opt.GitHubAPI = "https://api.github.com"
	}
	return &Checker{
		opt:    opt,
		roots:  map[string]*root{},
		gh:     map[string]ghResult{},
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *Checker) File(file string, content []byte) []Finding {
	c.Stats.Files++
	doc := extract.Parse(file, content)
	fileDir := filepath.Dir(file)
	r := c.rootFor(fileDir, doc.Root)

	var out []Finding
	for _, cl := range doc.Claims {
		c.Stats.Claims++
		switch {
		case doc.Inactive && !c.opt.History:
			c.Stats.Inactive++
			continue
		case cl.Placeholder:
			c.Stats.Placeholder++
			continue
		case cl.Historical && !c.opt.History:
			c.Stats.Historical++
			continue
		case cl.Negated && !c.opt.History:
			c.Stats.Negated++
			continue
		}
		var f *Finding
		if cl.Kind == extract.KindGitHub {
			f = c.github(cl)
		} else {
			f = c.path(cl, fileDir, r)
		}
		if f != nil {
			c.Stats.Findings++
			out = append(out, *f)
		}
	}
	return out
}

func (c *Checker) path(cl extract.Claim, fileDir string, r *root) *Finding {
	v := cl.Value
	isDir := strings.HasSuffix(v, "/")

	if strings.HasPrefix(v, "~/") || (strings.HasPrefix(v, "/") && cl.Kind == extract.KindPath) {
		p := c.expandHome(v)

		if !c.opt.CheckHome || c.opt.Home == "" || !within(p, c.opt.Home) {
			c.Stats.OutOfScope++
			return nil
		}
		if exists(p) {
			return nil
		}
		return &Finding{Claim: cl, Reason: "absolute path does not exist"}
	}

	// A root-relative link with no extension is a route on a docs site
	// (/api/authentication), not a file in this tree.
	if cl.Kind == extract.KindLink && strings.HasPrefix(v, "/") && path.Ext(strings.TrimSuffix(v, "/")) == "" && !exists(filepath.Join(r.dir, v)) {
		c.Stats.OutOfScope++
		return nil
	}

	var candidates []string
	if strings.HasPrefix(v, "/") {
		// Docs sites (Mintlify, Docusaurus) serve from a subfolder, so "/" may be
		// any directory between the file and the repository root.
		for d := fileDir; within(d, r.dir); d = filepath.Dir(d) {
			candidates = append(candidates, filepath.Join(d, v))
			if d == r.dir {
				break
			}
		}
	} else {
		candidates = append(candidates, filepath.Join(fileDir, v), filepath.Join(r.dir, v))

		for _, sub := range r.children() {
			candidates = append(candidates, filepath.Join(sub, v))
		}
		for _, a := range c.opt.Also {
			candidates = append(candidates, filepath.Join(a, v))
		}
	}
	// Docusaurus, MkDocs and friends resolve extensionless links to the page file.
	if cl.Kind == extract.KindLink && path.Ext(strings.TrimSuffix(v, "/")) == "" {
		for _, p := range candidates {
			p = strings.TrimSuffix(p, string(filepath.Separator))
			candidates = append(candidates, p+".md", p+".mdx", filepath.Join(p, "index.md"), filepath.Join(p, "README.md"))
		}
	}
	for _, p := range candidates {
		if exists(p) {
			return nil
		}
	}

	rel := strings.TrimPrefix(path.Clean("/"+filepath.ToSlash(v)), "/")
	if isGenerated(rel) || r.ignore.Match(rel, isDir) || r.ignoredFromDoc(cl, fileDir, isDir) {
		c.Stats.Ignored++
		return nil
	}
	if !c.opt.Strict && !c.anchored(rel, fileDir, r) {
		c.Stats.Unresolved++
		return nil
	}
	reason := "path does not exist"
	if cl.Kind == extract.KindLink {
		reason = "link target does not exist"
	}
	return &Finding{Claim: cl, Reason: reason, Root: r.dir, Suggestions: r.suggest(rel)}
}

func (c *Checker) anchored(rel, fileDir string, r *root) bool {
	first := strings.SplitN(rel, "/", 2)[0]
	if first == ".." || exists(filepath.Join(fileDir, first)) || exists(filepath.Join(r.dir, first)) {
		return true
	}
	for _, d := range append(r.children(), c.opt.Also...) {
		if exists(filepath.Join(d, first)) {
			return true
		}
	}
	return false
}

func (c *Checker) github(cl extract.Claim) *Finding {
	if !c.opt.GitHub {
		c.Stats.OutOfScope++
		return nil
	}
	key := strings.ToLower(cl.Value)
	res, ok := c.gh[key]
	if !ok {
		if c.ghDown != "" {
			c.Stats.OutOfScope++
			return nil
		}
		res = c.lookupGitHub(cl.Value)
		if c.ghDown != "" {
			c.Stats.OutOfScope++
			return nil
		}
		c.gh[key] = res
	}
	if res.reason == "" {
		return nil
	}
	return &Finding{Claim: cl, Reason: res.reason}
}

func (c *Checker) lookupGitHub(repo string) ghResult {
	req, err := http.NewRequest(http.MethodGet, c.opt.GitHubAPI+"/repos/"+repo, nil)
	if err != nil {
		return ghResult{}
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	if c.opt.GitHubToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.opt.GitHubToken)
	}
	resp, err := c.client.Do(req)
	if err != nil {
		c.ghDown = err.Error()
		return ghResult{}
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		var body struct {
			FullName string `json:"full_name"`
		}
		if json.NewDecoder(resp.Body).Decode(&body) == nil && !strings.EqualFold(body.FullName, repo) {

			return ghResult{reason: "GitHub repository was renamed to " + body.FullName}
		}
		return ghResult{}
	case http.StatusNotFound:
		return ghResult{reason: "GitHub repository not found (or private without access)"}
	default:
		c.ghDown = fmt.Sprintf("the GitHub API answered %s", resp.Status)
		return ghResult{}
	}
}

func (c *Checker) GitHubUnavailable() string { return c.ghDown }

func (c *Checker) rootFor(fileDir, declared string) *root {
	dir := ""
	if declared != "" {
		if d := c.expandHome(declared); isDirPath(d) {
			dir = d
		}
	}
	if dir == "" {
		dir = gitRoot(fileDir)
	}
	if r, ok := c.roots[dir]; ok {
		return r
	}
	r := &root{dir: dir, ignore: gitignore.NewTree(dir)}
	c.roots[dir] = r
	return r
}

func (c *Checker) expandHome(p string) string {
	if strings.HasPrefix(p, "~/") && c.opt.Home != "" {
		return filepath.Join(c.opt.Home, p[2:])
	}
	return p
}

// ignoredFromDoc reports whether the path in cl is ignored when read from the
// document's own folder. The checks that can veto that reading come after the
// match: few paths match, and one of them goes to disk.
func (r *root) ignoredFromDoc(cl extract.Claim, fileDir string, isDir bool) bool {
	target := filepath.Join(fileDir, cl.Value)
	if fileDir == r.dir || !within(fileDir, r.dir) || !within(target, r.dir) {
		return false
	}
	return r.ignore.Match(r.rel(target), isDir) && !r.ignoresEveryName(fileDir) && !r.startsAtRoot(cl, fileDir)
}

// impossibleName is a name no real file can have, so only a rule that ignores
// every name matches it. It has two characters to keep a lone `?` from counting
// as such a rule.
const impossibleName = "\x00\x00"

// ignoresEveryName reports whether dir ignores any file put in it, because dir is
// ignored itself or because it holds a `*` with a few exceptions. Such a folder
// can't tell a generated path from a wrong one: every stale path in its documents
// would be silenced. The file is tried right in dir, and inside a subfolder too:
// `*/` ignores only folders, and a cited path usually goes through one.
func (r *root) ignoresEveryName(dir string) bool {
	name := r.rel(filepath.Join(dir, impossibleName))
	return r.ignore.Match(name, false) || r.ignore.Match(name+"/"+impossibleName, false)
}

// startsAtRoot reports whether a path in code is taken as relative to the root: its
// first segment exists there and not beside the document, so a rule in the
// document's folder is likely about something else. Not for links and paths with
// `..`, which are written from the document's folder.
func (r *root) startsAtRoot(cl extract.Claim, fileDir string) bool {
	segs := strings.Split(cl.Value, "/")
	if cl.Kind != extract.KindPath || slices.Contains(segs, "..") {
		return false
	}
	return exists(filepath.Join(r.dir, segs[0])) && !exists(filepath.Join(fileDir, segs[0]))
}

// rel returns p, which must be inside the root, as a slash-separated path from it.
func (r *root) rel(p string) string {
	s, _ := filepath.Rel(r.dir, p)
	return filepath.ToSlash(s)
}

func (r *root) children() []string {
	if r.listed {
		return r.subdirs
	}
	r.listed = true
	entries, _ := os.ReadDir(r.dir)
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() && !strings.HasPrefix(name, ".") && !generated[name] && !r.ignore.Match(name, true) {
			r.subdirs = append(r.subdirs, filepath.Join(r.dir, name))
		}
	}
	return r.subdirs
}

func (r *root) suggest(rel string) []string {
	base := path.Base(strings.TrimSuffix(rel, "/"))
	if base == "." || base == "/" {
		return nil
	}
	r.buildIndex()
	cands := r.index[base]
	if len(cands) == 0 {
		return nil
	}
	type scored struct {
		p     string
		score int
	}
	want := strings.Split(strings.TrimSuffix(rel, "/"), "/")
	var list []scored
	for _, p := range cands {
		list = append(list, scored{p, commonSuffix(want, strings.Split(p, "/"))})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].score != list[j].score {
			return list[i].score > list[j].score
		}
		return len(list[i].p) < len(list[j].p)
	})

	if list[0].score <= 1 && len(list) > 3 {
		return nil
	}
	var out []string
	for i := 0; i < len(list) && i < 3; i++ {
		out = append(out, list[i].p)
	}
	return out
}

func (r *root) buildIndex() {
	if r.indexed {
		return
	}
	r.indexed = true
	r.index = map[string][]string{}
	n := 0
	_ = filepath.WalkDir(r.dir, func(p string, d fs.DirEntry, err error) error {
		if n >= maxIndexed {
			return fs.SkipAll
		}
		if err != nil {
			return nil
		}
		if p == r.dir {
			return nil
		}
		rel := filepath.ToSlash(strings.TrimPrefix(p, r.dir+string(filepath.Separator)))
		name := d.Name()
		// MatchEntry instead of Match: the walk skips every ignored folder, so the
		// folders above this entry are already known not to be ignored.
		if d.IsDir() && (strings.HasPrefix(name, ".") || generated[name] || r.ignore.MatchEntry(rel, true)) {
			return fs.SkipDir
		}
		if !d.IsDir() && r.ignore.MatchEntry(rel, false) {
			return nil
		}
		r.index[name] = append(r.index[name], rel)
		n++
		return nil
	})
}

func commonSuffix(a, b []string) int {
	n := 0
	for i, j := len(a)-1, len(b)-1; i >= 0 && j >= 0 && a[i] == b[j]; i, j = i-1, j-1 {
		n++
	}
	return n
}

func isGenerated(rel string) bool {
	for _, seg := range strings.Split(rel, "/") {
		if generated[seg] {
			return true
		}
	}
	return false
}

func gitRoot(dir string) string {
	for d := dir; ; {
		if _, err := os.Stat(filepath.Join(d, ".git")); err == nil {
			return d
		}
		parent := filepath.Dir(d)
		if parent == d {
			return dir
		}
		d = parent
	}
}

func within(p, dir string) bool {
	rel, err := filepath.Rel(dir, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func isDirPath(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}
