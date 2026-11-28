package gitignore

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Esperado: coluna "git" da tabela T1 da ficha, medida em 2026-11-28 com
// `git check-ignore --no-index` (git 2.56.1, Linux). Nao chama o git em tempo de execucao.
type t1Case struct {
	n     int
	rules []string
	path  string
	isDir bool
	want  bool
}

var t1 = []t1Case{
	{1, []string{"a/**/b"}, "a/b", false, true},
	{2, []string{"a/**/b"}, "a/x/b", false, true},
	{3, []string{"a/**/b"}, "a/x/y/b", false, true},
	{4, []string{"a/**/b"}, "a/x/y/b/c.txt", false, true},
	{5, []string{"a/**/b"}, "a/bb", false, false},
	{6, []string{"a/**/b"}, "x/a/b", false, false},
	{7, []string{"a/**/b"}, "a/x/y/notb", false, false},
	{8, []string{"a/**/b"}, "A/x/B", false, false},
	{9, []string{"docs/**/*.md"}, "docs/a.md", false, true},
	{10, []string{"docs/**/*.md"}, "docs/x/a.md", false, true},
	{11, []string{"docs/**/*.md"}, "docs/x/y/a.md", false, true},
	{12, []string{"docs/**/*.md"}, "docs/x/a.txt", false, false},
	{13, []string{"docs/**/*.md"}, "other/docs/a.md", false, false},
	{14, []string{"a/**/b/"}, "a/b", true, true},
	{15, []string{"a/**/b/"}, "a/x/y/b", true, true},
	{16, []string{"a/**/b/"}, "a/x/y/b/f.txt", false, true},
	{17, []string{"a/**/b/"}, "a/x/c/b", false, false},
	{18, []string{"/a/**/b"}, "a/b", false, true},
	{19, []string{"/a/**/b"}, "a/x/y/b", false, true},
	{20, []string{"/a/**/b"}, "z/a/x/b", false, false},
	{21, []string{"a/**/b/**/c"}, "a/b/c", false, true},
	{22, []string{"a/**/b/**/c"}, "a/x/b/y/z/c", false, true},
	{23, []string{"a/**/b/**/c"}, "a/x/y/c", false, false},
	{24, []string{"a/**/**/b"}, "a/b", false, true},
	{25, []string{"a/**/**/b"}, "a/x/y/b", false, true},
	{26, []string{"a/**/b/**"}, "a/b", true, false},
	{27, []string{"a/**/b/**"}, "a/b/c", false, true},
	{28, []string{"a/**/b/**"}, "a/x/b/c", false, true},
	{29, []string{"a/**/[bc]"}, "a/b", false, true},
	{30, []string{"a/**/[bc]"}, "a/x/c", false, true},
	{31, []string{"a/**/[bc]"}, "a/x/y/d", false, false},
	{32, []string{"docs/**/*.md", "!docs/**/keep.md"}, "docs/x/y/a.md", false, true},
	{33, []string{"docs/**/*.md", "!docs/**/keep.md"}, "docs/x/y/keep.md", false, false},
	{34, []string{"docs/**/*.md", "!docs/**/keep.md"}, "docs/keep.md", false, false},
	{35, []string{"*.md", "!docs/**/*.md"}, "docs/x/y/a.md", false, false},
	{36, []string{"*.md", "!docs/**/*.md"}, "docs/a.md", false, false},
	{37, []string{"*.md", "!docs/**/*.md"}, "other/a.md", false, true},
	{38, []string{"a/**/b", "!a/x/b/keep.txt"}, "a/x/b/keep.txt", false, true},
	{39, []string{"a/**/[b"}, "a/[b", false, false},
	{40, []string{"a/**/[b"}, "a/x/[b", false, false},
	{41, []string{"**/foo/bar"}, "foo/bar", false, true},
	{42, []string{"**/foo/bar"}, "x/foo/bar", false, true},
	{43, []string{"**/foo/bar"}, "x/y/foo/bar", false, true},
	{44, []string{"**/foo/bar"}, "bar", false, false},
	{45, []string{"**/foo/bar"}, "foo/x/bar", false, false},
	{46, []string{"**/foo/bar"}, "q/foo/bar/z.txt", false, true},
	{47, []string{"/**/foo"}, "foo", true, true},
	{48, []string{"/**/foo"}, "x/foo", false, true},
	{49, []string{"/**/foo"}, "x/y/foo", false, true},
	{50, []string{"/**/foo"}, "xfoo", false, false},
	{51, []string{"/**/foo"}, "q/foo/z.txt", false, true},
	{52, []string{"**/a/**/b"}, "a/b", false, true},
	{53, []string{"**/a/**/b"}, "q/a/b", false, true},
	{54, []string{"**/a/**/b"}, "q/a/x/y/b", false, true},
	{55, []string{"**/a/**/b"}, "a/x", false, false},
	{56, []string{"**/a/**/b"}, "q/b", false, false},
	{57, []string{"**/abc/**"}, "abc", true, false},
	{58, []string{"**/abc/**"}, "x/abc", true, false},
	{59, []string{"**/abc/**"}, "abc/y", false, true},
	{60, []string{"**/abc/**"}, "x/abc/y", false, true},
	{61, []string{"bin/", "!**/src/main/**/bin/"}, "src/main/bin", true, false},
	{62, []string{"bin/", "!**/src/main/**/bin/"}, "src/main/java/bin", true, false},
	{63, []string{"bin/", "!**/src/main/**/bin/"}, "src/main/java/bin/tool.sh", false, false},
	{64, []string{"bin/", "!**/src/main/**/bin/"}, "bin/tool.sh", false, true},
	{65, []string{"bin/", "!**/src/main/**/bin/"}, "src/test/bin", true, true},
}

// Esperado: tabela T2 (git e b9cdca7 concordam hoje; nao pode mudar).
var t2 = []t1Case{
	{1, []string{"**/foo"}, "foo", false, true},
	{2, []string{"**/foo"}, "x/foo", false, true},
	{3, []string{"**/foo"}, "x/y/foo/z.txt", false, true},
	{4, []string{"abc/**"}, "abc", true, false},
	{5, []string{"abc/**"}, "abc/x", false, true},
	{6, []string{"abc/**"}, "abc/x/y/z.txt", false, true},
	{7, []string{"abc/**"}, "xabc/q", false, false},
	{8, []string{"abc/**/"}, "abc", true, false},
	{9, []string{"abc/**/"}, "abc/x", true, true},
	{10, []string{"abc/**/"}, "abc/f.txt", false, false},
	{11, []string{"a/**b"}, "a/xb", false, true},
	{12, []string{"a/**b"}, "a/x/yb", false, false},
	{13, []string{"a/**b"}, "a/b", false, true},
	{14, []string{"**"}, "anything", false, true},
	{15, []string{"**"}, "d/e.txt", false, true},
	{16, []string{"**/foo/"}, "x/foo", true, true},
	{17, []string{"**/foo/"}, "foo", true, true},
	{18, []string{"**/foo/"}, "x/foo2", false, false},
}

func loadRules(t *testing.T, rules []string) *Matcher {
	t.Helper()
	dir := t.TempDir()
	file := filepath.Join(dir, ".gitignore")
	body := "# comentário\r\n" + strings.Join(rules, "\r\n") + "\r\n"
	if err := os.WriteFile(file, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return Load(file)
}

// TI-1 (CA-1 a CA-4, CA-13): 65 caminhos da T1 via Load, com \r\n e comentario.
func TestTI1_T1ContraGit(t *testing.T) {
	bad := 0
	for _, c := range t1 {
		m := loadRules(t, c.rules)
		if got := m.Match(c.path, c.isDir); got != c.want {
			bad++
			t.Errorf("T1 #%d %q Match(%q, dir=%v) = %v, git = %v", c.n, c.rules, c.path, c.isDir, got, c.want)
		}
	}
	if bad > 0 {
		t.Errorf("CA-4: %d de %d divergem do git", bad, len(t1))
	}
}

// TI-2 (CA-8): 18 linhas da T2, via Add. TestMatch original fica intocado em gitignore_test.go.
func TestTI2_T2NaoMuda(t *testing.T) {
	for _, c := range t2 {
		m := &Matcher{}
		for _, r := range c.rules {
			m.Add(r)
		}
		if got := m.Match(c.path, c.isDir); got != c.want {
			t.Errorf("T2 #%d %q Match(%q, dir=%v) = %v, want %v", c.n, c.rules, c.path, c.isDir, got, c.want)
		}
	}
}

func matchCases(t *testing.T, rule string, cases []struct {
	path  string
	isDir bool
	want  bool
}) {
	t.Helper()
	m := &Matcher{}
	m.Add(rule)
	for _, c := range cases {
		if got := m.Match(c.path, c.isDir); got != c.want {
			t.Errorf("%q: Match(%q, dir=%v) = %v, want %v", rule, c.path, c.isDir, got, c.want)
		}
	}
}

type mc = struct {
	path  string
	isDir bool
	want  bool
}

// CA-1: zero pastas.
func TestCA1_ZeroPastas(t *testing.T) {
	matchCases(t, "a/**/b", []mc{{"a/b", false, true}, {"a/b", true, true}})
}

// CA-2: duas ou mais pastas.
func TestCA2_DuasOuMaisPastas(t *testing.T) {
	matchCases(t, "a/**/b", []mc{{"a/x/y/b", false, true}, {"a/x/y/b/c.txt", false, true}, {"a/x/b", false, true}})
}

// CA-3: nao casa a mais.
func TestCA3_NaoCasaAMais(t *testing.T) {
	matchCases(t, "a/**/b", []mc{{"a/bb", false, false}, {"x/a/b", false, false}, {"a/x/y/notb", false, false}, {"A/x/B", false, false}})
}

// CA-13: ** no inicio.
func TestCA13_AsteriscosNoInicio(t *testing.T) {
	matchCases(t, "**/foo/bar", []mc{
		{"foo/bar", false, true}, {"x/foo/bar", false, true}, {"x/y/foo/bar", false, true},
		{"q/foo/bar/z.txt", false, true}, {"bar", false, false}, {"foo/x/bar", false, false},
	})
	matchCases(t, "/**/foo", []mc{
		{"foo", true, true}, {"x/y/foo", false, true}, {"x/foo", false, true},
		{"q/foo/z.txt", false, true}, {"xfoo", false, false},
	})
	matchCases(t, "**/a/**/b", []mc{
		{"a/b", false, true}, {"q/a/b", false, true}, {"q/a/x/y/b", false, true},
		{"a/x", false, false}, {"q/b", false, false},
	})
}

// TI-7 / CA-12: sem explosao de tempo com 8 `**` e caminho de 60 niveis.
func TestTI7_CA12_SemExplosaoDeTempo(t *testing.T) {
	m := &Matcher{}
	m.Add("x/**/a/**/a/**/a/**/a/**/a/**/a/**/a/**/b")
	p := "x/" + strings.Repeat("a/", 60) + "c"
	start := time.Now()
	for i := 0; i < 100; i++ {
		if m.Match(p, false) {
			t.Fatalf("chamada %d retornou true, esperado false", i)
		}
	}
	if d := time.Since(start); d > 2*time.Second {
		t.Fatalf("100 chamadas levaram %v, limite 2s", d)
	}
}
