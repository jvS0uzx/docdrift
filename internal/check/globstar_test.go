package check

import (
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

// fixture monta um repositorio minimo (.git/HEAD como em TestFile) e devolve a raiz e o README.
func fixture(t *testing.T, gitignore, readme string, files ...string) (string, string) {
	t.Helper()
	repo := t.TempDir()
	write(t, filepath.Join(repo, ".git", "HEAD"), "ref: refs/heads/main\n")
	write(t, filepath.Join(repo, ".gitignore"), gitignore)
	for _, f := range files {
		write(t, filepath.Join(repo, f), "")
	}
	md := filepath.Join(repo, "README.md")
	write(t, md, readme)
	return repo, md
}

func values(fs []Finding) []string {
	var out []string
	for _, f := range fs {
		out = append(out, f.Value)
	}
	sort.Strings(out)
	return out
}

func run(t *testing.T, opt Options, md string, content string) ([]Finding, Stats) {
	t.Helper()
	opt.Home = t.TempDir()
	c := New(opt)
	return c.File(md, []byte(content)), c.Stats
}

func eq(t *testing.T, what string, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

// Fixtures compartilhados com os TS de cmd/docdrift (mesmo conteudo).
const (
	ca5Ignore  = "/data/**/*.csv\n"
	ca5Readme  = "`data/raw.csv`\n`data/2026/raw.csv`\n`data/2026/11/raw.csv`\n`data/2026/notes.txt`\n"
	ca6Ignore  = "gen/**/cache/\n"
	ca6Readme  = "`src/util.go`\n"
	ca7Ignore  = "*.json\n!config/**/*.json\n"
	ca7Readme  = "`config/app.json`\n`config/prod/eu/app.json`\n`other/app.json`\n"
	ca14Ignore = "/**/logs\n"
	ca14Readme = "`lib/util.go`\n`logs/gone.go`\n`src/x/logs/gone.go`\n"
	ca15Ignore = "bin/\n!**/src/main/**/bin/\n"
	ca15Readme = "`src/main/java/bin/tool.sh`\n`src/main/bin/run.sh`\n`bin/tool.sh`\n`src/test/bin/x.sh`\n"
)

// TI-3 (CA-5)
func TestTI3_CA5_FalsoPositivoSome(t *testing.T) {
	_, md := fixture(t, ca5Ignore, ca5Readme, "data/schema.json")
	got, st := run(t, Options{}, md, ca5Readme)
	eq(t, "findings", values(got), []string{"data/2026/notes.txt"})
	eq(t, "Claims", st.Claims, 4)
	eq(t, "Ignored", st.Ignored, 3)
}

// TI-4 (CA-6)
func TestTI4_CA6_SugestaoNaoApontaParaIgnorado(t *testing.T) {
	_, md := fixture(t, ca6Ignore, ca6Readme, "src/main.go", "pkg/util.go", "gen/cache/util.go", "gen/a/b/cache/util.go")
	got, _ := run(t, Options{}, md, ca6Readme)
	if len(got) != 1 || got[0].Value != "src/util.go" {
		t.Fatalf("findings = %+v", got)
	}
	eq(t, "Suggestions", got[0].Suggestions, []string{"pkg/util.go"})
}

// TI-5 (CA-7)
func TestTI5_CA7_NegacaoNoMeioReinclui(t *testing.T) {
	_, md := fixture(t, ca7Ignore, ca7Readme, "config/base.yml")
	got, st := run(t, Options{}, md, ca7Readme)
	eq(t, "findings", values(got), []string{"config/app.json", "config/prod/eu/app.json"})
	eq(t, "Ignored", st.Ignored, 1)
}

// TI-6 (CA-8): a/**/b nao tira a/ de children().
func TestTI6_CA8_ChildrenAindaListaA(t *testing.T) {
	readme := "`lib/util.go`\n"
	_, md := fixture(t, "a/**/b\n", readme, "a/lib/util.go")
	got, st := run(t, Options{}, md, readme)
	eq(t, "findings", len(got), 0)
	eq(t, "Unresolved", st.Unresolved, 0)
	eq(t, "Ignored", st.Ignored, 0)
}

// TI-8 (CA-14)
func TestTI8_CA14_BarraBarraXTiraPastaDeChildren(t *testing.T) {
	_, md := fixture(t, ca14Ignore, ca14Readme, "logs/lib/util.go", "src/main.go")
	got, st := run(t, Options{}, md, ca14Readme)
	eq(t, "findings", len(got), 0)
	eq(t, "Ignored", st.Ignored, 2)
	eq(t, "Unresolved", st.Unresolved, 1)
	got, _ = run(t, Options{Strict: true}, md, ca14Readme)
	eq(t, "strict findings", values(got), []string{"lib/util.go"})
}

// TI-9 (CA-15)
func TestTI9_CA15_NegacaoComAsteriscosNoInicio(t *testing.T) {
	_, md := fixture(t, ca15Ignore, ca15Readme, "src/main/java/App.java")
	got, st := run(t, Options{}, md, ca15Readme)
	eq(t, "findings", values(got), []string{"src/main/bin/run.sh", "src/main/java/bin/tool.sh"})
	eq(t, "Ignored", st.Ignored, 2)
}
