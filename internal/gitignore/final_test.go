package gitignore

import "testing"

// Esperado: coluna "git" da tabela T3 da ficha 2026-11-28 (globstar final e negacao), medida
// em 2026-12-01 com `git check-ignore --no-index` (git 2.56.1, Linux). Nao chama o git.
var t3 = []t1Case{
	{1, []string{"dir/**", "!dir/**/keep/"}, "dir/keep/gone.txt", false, true},
	{2, []string{"dir/**", "!dir/**/keep/"}, "dir/keep", true, false},
	{3, []string{"dir/**", "!dir/**/keep/"}, "dir/keep/sub", true, true},
	{4, []string{"dir/**", "!dir/**/keep/"}, "dir/keep/sub/f.txt", false, true},
	{5, []string{"dir/**", "!dir/**/keep/"}, "dir/x/keep", true, true},
	{6, []string{"dir/**", "!dir/**/keep/"}, "dir/other.txt", false, true},
	{7, []string{"dir/**", "!dir/**/keep/"}, "dir", true, false},
	{8, []string{"dir/**", "!dir/**/keep/"}, "other/keep/gone.txt", false, false},
	{9, []string{"dir/**/", "!dir/**/keep/"}, "dir/keep/sub", true, true},
	{10, []string{"dir/**/", "!dir/**/keep/"}, "dir/keep/f.txt", false, false},
	{11, []string{"dir/**/", "!dir/**/keep/"}, "dir/keep/sub/f.txt", false, true},
	{12, []string{"dir/**", "!dir/**/keep/", "!dir/**/keep/**"}, "dir/keep/f.txt", false, false},
	{13, []string{"dir/**", "!dir/**/keep/", "!dir/**/keep/**"}, "dir/keep/sub/f.txt", false, false},
	{14, []string{"dir/**", "!dir/**/keep/", "!dir/**/keep/**"}, "dir/x/f.txt", false, true},
	{15, []string{"dir/**", "!dir/keep/"}, "dir/keep/gone.txt", false, true},
	{16, []string{"dir/**", "!dir/keep/"}, "dir/keep", true, false},
	{17, []string{"dir/**", "!dir/keep/"}, "dir/keep/sub/f.txt", false, true},
	{18, []string{"/**", "!keep/"}, "keep/gone.txt", false, true},
	{19, []string{"/**", "!keep/"}, "keep", true, false},
	{20, []string{"/**", "!keep/"}, "x/keep/gone.txt", false, true},
	{21, []string{"dir/**", "!dir/*/"}, "dir/x/f.txt", false, true},
	{22, []string{"dir/**", "!dir/*/"}, "dir/x/y/f.txt", false, true},
	{23, []string{"a/*/**", "!a/**/keep/"}, "a/x/keep/f.txt", false, true},
	{24, []string{"a/*/**", "!a/**/keep/"}, "a/keep/f.txt", false, true},
	{25, []string{"*.json", "!config/**"}, "config/app.json", false, false},
	{26, []string{"*.json", "!config/**"}, "config/prod/eu/app.json", false, false},
	{27, []string{"*.json", "!config/**"}, "other/app.json", false, true},
	{28, []string{"build/", "!src/**/"}, "src/a/build", true, false},
	{29, []string{"build/", "!src/**/"}, "src/build", true, false},
	{30, []string{"build/", "!src/**/"}, "build", true, true},
	{31, []string{"/**", "!/keep/", "!/keep/**"}, "keep/a.txt", false, false},
	{32, []string{"/**", "!/keep/", "!/keep/**"}, "keep/sub/a.txt", false, false},
	{33, []string{"/**", "!/keep/", "!/keep/**"}, "other/a.txt", false, true},
	{34, []string{"/**", "!/keep/", "!/keep/**"}, "top.txt", false, true},
	{35, []string{"**/abc/**", "!**/abc/**/keep/"}, "abc/keep/f.txt", false, true},
	{36, []string{"*", "!*/", "!src/**"}, "src/a/b.go", false, false},
	{37, []string{"*", "!*/", "!src/**"}, "src/b.go", false, false},
	{38, []string{"*", "!*/", "!src/**"}, "src/a", true, false},
	{39, []string{"*", "!*/", "!src/**"}, "other/b.go", false, true},
}

// TI-1 (CA-5; cobre CA-1 a CA-4 por linha): 39 caminhos da T3 via Load, com \r\n e comentario.
func TestFinalTI1_T3ContraGit(t *testing.T) {
	bad := 0
	for _, c := range t3 {
		m := loadRules(t, c.rules)
		if got := m.Match(c.path, c.isDir); got != c.want {
			bad++
			t.Errorf("T3 #%d %q Match(%q, dir=%v) = %v, git = %v", c.n, c.rules, c.path, c.isDir, got, c.want)
		}
	}
	if bad > 0 {
		t.Errorf("CA-5: %d de %d divergem do git", bad, len(t3))
	}
}

func addAll(rules ...string) *Matcher {
	m := &Matcher{}
	for _, r := range rules {
		m.Add(r)
	}
	return m
}

func expect(t *testing.T, m *Matcher, rules []string, cases []mc) {
	t.Helper()
	for _, c := range cases {
		if got := m.Match(c.path, c.isDir); got != c.want {
			t.Errorf("%q: Match(%q, dir=%v) = %v, want %v", rules, c.path, c.isDir, got, c.want)
		}
	}
}

// CA-1: dir/** + !dir/**/keep/ reinclui dir/keep, mas o que esta abaixo continua ignorado.
func TestFinalCA1_ReproducaoDoRevisor(t *testing.T) {
	r := []string{"dir/**", "!dir/**/keep/"}
	expect(t, addAll(r...), r, []mc{
		{"dir/keep/gone.txt", false, true},
		{"dir/keep/sub", true, true},
		{"dir/keep/sub/f.txt", false, true},
		{"dir/keep", true, false},
	})
}

// CA-2: so pasta.
func TestFinalCA2_SoPasta(t *testing.T) {
	r := []string{"dir/**/", "!dir/**/keep/"}
	expect(t, addAll(r...), r, []mc{
		{"dir/keep/sub", true, true},
		{"dir/keep/sub/f.txt", false, true},
		{"dir/keep/f.txt", false, false},
	})
}

// CA-3: mesma causa, erro anterior a b9cdca7 (sintoma B).
func TestFinalCA3_SintomaB(t *testing.T) {
	for _, g := range []struct {
		rules []string
		cases []mc
	}{
		{[]string{"dir/**", "!dir/keep/"}, []mc{{"dir/keep/gone.txt", false, true}, {"dir/keep/sub/f.txt", false, true}}},
		{[]string{"/**", "!keep/"}, []mc{{"keep/gone.txt", false, true}}},
		{[]string{"dir/**", "!dir/*/"}, []mc{{"dir/x/f.txt", false, true}, {"dir/x/y/f.txt", false, true}}},
		{[]string{"a/*/**", "!a/**/keep/"}, []mc{{"a/x/keep/f.txt", false, true}}},
	} {
		expect(t, addAll(g.rules...), g.rules, g.cases)
	}
}

// CA-4: negacao que termina em ** reinclui em qualquer nivel (sintoma C).
func TestFinalCA4_SintomaC(t *testing.T) {
	for _, g := range []struct {
		rules []string
		cases []mc
	}{
		{[]string{"*.json", "!config/**"}, []mc{{"config/prod/eu/app.json", false, false}, {"config/app.json", false, false}}},
		{[]string{"build/", "!src/**/"}, []mc{{"src/a/build", true, false}, {"src/build", true, false}}},
		{[]string{"*", "!*/", "!src/**"}, []mc{{"src/a/b.go", false, false}, {"src/b.go", false, false}}},
	} {
		expect(t, addAll(g.rules...), g.rules, g.cases)
	}
}

// CA-10, dois invariantes: (1) regra nao marcada (desancorada ou sem segmento **) decide como em
// 62023d3; (2) regra recem-marcada sozinha, sem negacao (dir/**, abc/**/), tambem. Verde antes e depois.
func TestFinalCA10_NaoMarcadaERecemMarcadaSozinhaNaoMudam(t *testing.T) {
	for _, g := range []struct {
		rules []string
		cases []mc
	}{
		{[]string{"**"}, []mc{{"anything", false, true}, {"d/e.txt", false, true}}},
		{[]string{"**/**"}, []mc{{"x", false, true}, {"d/e.txt", false, true}}},
		{[]string{"**/"}, []mc{{"x", true, true}, {"x", false, false}}},
		{[]string{"a/**b"}, []mc{{"a/xb", false, true}, {"a/x/yb", false, false}}},
		{[]string{"dir/**"}, []mc{{"dir", true, false}, {"dir/x", false, true}, {"dir/x/y/z.txt", false, true}, {"xdir/q", false, false}}},
		{[]string{"abc/**/"}, []mc{{"abc/x", true, true}, {"abc/f.txt", false, false}}},
	} {
		expect(t, addAll(g.rules...), g.rules, g.cases)
	}
}
