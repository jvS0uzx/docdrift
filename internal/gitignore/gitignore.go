package gitignore

import (
	"bufio"
	"os"
	"path"
	"slices"
	"strings"
)

type rule struct {
	pattern  string
	negate   bool
	dirOnly  bool
	anchored bool
	// globstar is set for an anchored rule with a `**` segment anywhere, trailing
	// included. path.Match can't span `/`, so it reads `dir/**` as `dir/*`: one
	// level only. That passes while Match stops at the first ignored prefix, but
	// a negation that re-includes a directory under `dir` sends Match on to the
	// deeper prefixes, and each one must match as git matches it. A negated rule
	// is set too: `!dir/**` must re-include at any depth, and read as `!dir/*` it
	// re-includes nothing below the first level. Unanchored rules are a single
	// base-name pattern and stay on path.Match.
	//
	// It is a flag and not the split pattern because a Tree keeps every rule of
	// every folder: a slice here would double the size of each one.
	globstar bool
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
	// A .gitignore is small and a Tree reads one per folder: with the Scanner's
	// default 4 KB, these buffers are a quarter of all the walk allocates when
	// every folder has one. The line limit stays the default one.
	sc.Buffer(make([]byte, 0, 512), bufio.MaxScanTokenSize)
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
	if segs := strings.Split(r.pattern, "/"); r.anchored && slices.Contains(segs, "**") {
		r.pattern = strings.Join(fuseGlobstars(segs), "/")
		r.globstar = true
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
	// One buffer for every prefix and rule: buildIndex asks about every file it
	// walks, so allocating per rule adds up.
	buf := make([]bool, 2*(len(parts)+1))
	for i := range parts {
		last := i == len(parts)-1
		if m.matchOne(parts[:i+1], !last || isDir, buf, false) {
			return true
		}
	}
	return false
}

// matchOne applies the rules to name alone. ignored is the verdict of the
// .gitignore files above this one, which stands if no rule here matches.
func (m *Matcher) matchOne(name []string, isDir bool, buf []bool, ignored bool) bool {
	p := strings.Join(name, "/")
	for _, r := range m.rules {
		if r.dirOnly && !isDir {
			continue
		}
		if r.globstar {
			if matchSegments(r.pattern, name, buf) {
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
// would be exponential in the number of `**`. buf is scratch space of at least
// 2*(len(name)+1), overwritten on every call.
func matchSegments(pat string, name []string, buf []bool) bool {
	n := len(name) + 1
	cur, next := buf[:n], buf[n:2*n]
	clear(cur)
	cur[0] = true
	for more := true; more; {
		var seg string
		seg, pat, more = strings.Cut(pat, "/")
		if seg == "**" && !more {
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
