package check

import "testing"

// Fixtures F1 a F6 da ficha 2026-11-28 (globstar final e negacao); mesmo conteudo dos TS de cmd/docdrift.
const (
	f1Ignore = "dir/**\n!dir/**/keep/\n"
	f1Readme = "`dir/keep/gone.txt`\n"
	f2Readme = "`src/util.go`\n"
	f3Ignore = "dir/**\n!dir/keep/\n"
	f4Ignore = "*.json\n!config/**\n"
	f4Readme = "`config/app.json`\n`config/prod/eu/app.json`\n`other/app.json`\n"
	f5Ignore = "dir/**\n"
	f5Readme = "`dir/a/b/gone.txt`\n`lib/util.go`\n"
	f6Ignore = "/**\n!/keep/\n!/keep/**\n"
	f6Readme = "`lib/util.go`\n`keep/sub/gone.txt`\n`other/gone.txt`\n"
)

// TI-3 (CA-6)
func TestFinalTI3_CA6_FalsoPositivoDaRegressao(t *testing.T) {
	_, md := fixture(t, f1Ignore, f1Readme, "dir/keep/kept.txt")
	got, st := run(t, Options{}, md, f1Readme)
	eq(t, "Claims", st.Claims, 1)
	eq(t, "findings", values(got), []string(nil))
	eq(t, "Ignored", st.Ignored, 1)
}

// TI-4 (CA-7)
func TestFinalTI4_CA7_SugestaoNaoApontaParaIgnorado(t *testing.T) {
	_, md := fixture(t, f1Ignore, f2Readme, "src/main.go", "pkg/util.go", "dir/keep/sub/util.go")
	got, _ := run(t, Options{}, md, f2Readme)
	if len(got) != 1 || got[0].Value != "src/util.go" {
		t.Fatalf("findings = %+v", got)
	}
	eq(t, "Suggestions", got[0].Suggestions, []string{"pkg/util.go"})
}

// TI-5 (CA-8)
func TestFinalTI5_CA8_FalsoPositivoAntigo(t *testing.T) {
	_, md := fixture(t, f3Ignore, f1Readme, "dir/keep/kept.txt")
	got, st := run(t, Options{}, md, f1Readme)
	eq(t, "findings", len(got), 0)
	eq(t, "Ignored", st.Ignored, 1)
}

// TI-6 (CA-9)
func TestFinalTI6_CA9_NegacaoComGlobstarFinalConfere(t *testing.T) {
	_, md := fixture(t, f4Ignore, f4Readme, "config/base.yml", "config/eu/old/app.json")
	got, st := run(t, Options{}, md, f4Readme)
	eq(t, "findings", values(got), []string{"config/app.json", "config/prod/eu/app.json"})
	for _, f := range got {
		eq(t, "Suggestions de "+f.Value, f.Suggestions, []string{"config/eu/old/app.json"})
	}
	eq(t, "Ignored", st.Ignored, 1)
}

// TI-7 (CA-10), F5. Verde antes e depois.
func TestFinalTI7_CA10_F5(t *testing.T) {
	_, md := fixture(t, f5Ignore, f5Readme, "dir/lib/util.go", "src/main.go")
	got, st := run(t, Options{}, md, f5Readme)
	eq(t, "findings", len(got), 0)
	eq(t, "Ignored", st.Ignored, 1)
	eq(t, "Unresolved", st.Unresolved, 0)
}

// TI-7 (CA-10), F6, com e sem Strict. Verde antes e depois.
func TestFinalTI7_CA10_F6(t *testing.T) {
	_, md := fixture(t, f6Ignore, f6Readme, "keep/lib/util.go", "other/x.txt")
	got, st := run(t, Options{}, md, f6Readme)
	eq(t, "findings", values(got), []string{"keep/sub/gone.txt"})
	eq(t, "Ignored", st.Ignored, 1)
	eq(t, "Unresolved", st.Unresolved, 0)
	got, _ = run(t, Options{Strict: true}, md, f6Readme)
	eq(t, "strict findings", values(got), []string{"keep/sub/gone.txt"})
}
