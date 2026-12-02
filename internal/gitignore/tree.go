package gitignore

import (
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// Tree answers for every .gitignore from dir down, the way git combines them.
// Each file is read once, the first time an answer needs it. Like Matcher, it is
// not safe for concurrent use.
type Tree struct {
	dir string
	// rules is keyed by the slash-separated folder relative to dir. A folder with
	// no rules is kept as nil, so it isn't looked up on disk again.
	rules map[string]*Matcher
}

func NewTree(dir string) *Tree {
	return &Tree{dir: dir, rules: map[string]*Matcher{}}
}

// Match reports whether rel, a path relative to the root of the tree, is ignored.
// The path doesn't need to exist.
func (t *Tree) Match(rel string, isDir bool) bool { return t.match(rel, isDir, false) }

// MatchEntry is Match for a walk: it decides rel alone and takes every folder
// above it as not ignored. Only correct when the walk skips each folder that
// MatchEntry reports as ignored.
func (t *Tree) MatchEntry(rel string, isDir bool) bool { return t.match(rel, isDir, true) }

// scope is a .gitignore that applies to the path being matched. Its rules see the
// path from the folder that holds the file, which is depth segments below the root.
type scope struct {
	m     *Matcher
	depth int
}

func (t *Tree) match(rel string, isDir, entryOnly bool) bool {
	rel = strings.Trim(path.Clean("/"+rel), "/")
	if rel == "" {
		return false
	}
	parts := strings.Split(rel, "/")
	buf := make([]bool, 2*(len(parts)+1))
	// The constant capacity keeps the usual path, with few .gitignore files above
	// it, off the heap.
	scopes := make([]scope, 0, 8)
	parent, end := "", 0
	for i, name := range parts {
		if m := t.load(parent); m != nil {
			scopes = append(scopes, scope{m, i})
		}
		end += len(name)
		parent = rel[:end]
		end++

		last := i == len(parts)-1
		if entryOnly && !last {
			continue
		}
		ignored := false
		for _, s := range scopes {
			ignored = s.m.matchOne(parts[s.depth:i+1], !last || isDir, buf, ignored)
		}
		// git doesn't descend into an ignored folder, so nothing below can
		// re-include the path, not even that folder's own .gitignore.
		if ignored {
			return true
		}
	}
	return false
}

// load returns the rules of the .gitignore in folder, or nil if it has none.
func (t *Tree) load(folder string) *Matcher {
	m, ok := t.rules[folder]
	if !ok {
		m = Load(filepath.Join(t.dir, filepath.FromSlash(folder), ".gitignore"))
		if len(m.rules) == 0 {
			m = nil
		} else {
			// Kept for the whole run, one per folder in the worst case: drop the
			// spare capacity append left.
			m.rules = slices.Clone(m.rules)
		}
		t.rules[folder] = m
	}
	return m
}
