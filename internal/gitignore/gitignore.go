package gitignore

import (
	"bufio"
	"os"
	"path"
	"strings"
)

type rule struct {
	pattern  string
	negate   bool
	dirOnly  bool
	anchored bool
	// segs is set only when a `**` segment sits before the last one. path.Match
	// can't span `/`, so those rules go through matchSegments; every other rule
	// keeps path.Match and decides exactly as before.
	segs []string
}

type Matcher struct {
	rules []rule
}

func Load(file string) *Matcher {
	m := &Matcher{}
	f, err := os.Open(file)
	if err != nil {
		return m
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		m.Add(sc.Text())
	}
	return m
}

func (m *Matcher) Add(line string) {
	line = strings.TrimRight(line, " \t\r")
	if line == "" || strings.HasPrefix(line, "#") {
		return
	}
	var r rule
	if strings.HasPrefix(line, "!") {
		r.negate = true
		line = line[1:]
	}
	if strings.HasSuffix(line, "/") {
		r.dirOnly = true
		line = strings.TrimRight(line, "/")
	}
	// `**/foo` is the base name at any depth, which the unanchored path already
	// does. `**/foo/bar` is not, so it keeps the `**` and goes anchored.
	if rest, ok := strings.CutPrefix(line, "**/"); ok && !strings.Contains(rest, "/") {
		line = rest
	} else if strings.Contains(line, "/") {
		r.anchored = true
	}
	r.pattern = strings.TrimPrefix(line, "/")
	if segs := strings.Split(r.pattern, "/"); innerGlobstar(segs) {
		r.segs = fuseGlobstars(segs)
	}
	if r.pattern != "" {
		m.rules = append(m.rules, r)
	}
}

func (m *Matcher) Match(rel string, isDir bool) bool {
	rel = strings.Trim(path.Clean("/"+rel), "/")
	if rel == "" || len(m.rules) == 0 {
		return false
	}
	parts := strings.Split(rel, "/")
	for i := range parts {
		p := strings.Join(parts[:i+1], "/")
		last := i == len(parts)-1
		if m.matchOne(p, !last || isDir) {
			return true
		}
	}
	return false
}

func (m *Matcher) matchOne(p string, isDir bool) bool {
	ignored := false
	var name []string
	for _, r := range m.rules {
		if r.dirOnly && !isDir {
			continue
		}
		if r.segs != nil {
			// Split once per prefix: buildIndex calls Match for every file it walks.
			if name == nil {
				name = strings.Split(p, "/")
			}
			if matchSegments(r.segs, name) {
				ignored = !r.negate
			}
			continue
		}
		target := p
		if !r.anchored {
			target = path.Base(p)
		}
		if ok, _ := path.Match(r.pattern, target); ok {
			ignored = !r.negate
		}
	}
	return ignored
}

func innerGlobstar(segs []string) bool {
	for _, s := range segs[:len(segs)-1] {
		if s == "**" {
			return true
		}
	}
	return false
}

// fuseGlobstars collapses `a/**/**/b` to `a/**/b`; both mean the same and the
// shorter form is cheaper to match.
func fuseGlobstars(segs []string) []string {
	out := make([]string, 0, len(segs))
	for _, s := range segs {
		if s == "**" && len(out) > 0 && out[len(out)-1] == "**" {
			continue
		}
		out = append(out, s)
	}
	return out
}

// matchSegments matches name against pat one whole segment at a time. A `**`
// that is not last spans zero or more segments; a trailing `**` spans one or
// more, because git does not let `a/**` match `a` itself. It tracks the set of
// positions in name the pattern can have reached instead of backtracking, which
// would be exponential in the number of `**`.
func matchSegments(pat, name []string) bool {
	cur := make([]bool, len(name)+1)
	next := make([]bool, len(name)+1)
	cur[0] = true
	for i, seg := range pat {
		if seg == "**" && i == len(pat)-1 {
			for _, ok := range cur[:len(name)] {
				if ok {
					return true
				}
			}
			return false
		}
		clear(next)
		reached := false
		if seg == "**" {
			for j, ok := range cur {
				reached = reached || ok
				next[j] = reached
			}
		} else {
			for j, ok := range cur[:len(name)] {
				if !ok {
					continue
				}
				// A malformed class like `[b` is an error here; it never matches,
				// same as path.Match on an unmarked rule.
				if hit, _ := path.Match(seg, name[j]); hit {
					next[j+1] = true
					reached = true
				}
			}
		}
		if !reached {
			return false
		}
		cur, next = next, cur
	}
	return cur[len(name)]
}
