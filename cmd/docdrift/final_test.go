package main

import (
	"bytes"
	"testing"
)

const (
	fIgn1  = "dir/**\n!dir/**/keep/\n"
	fRd1   = "`dir/keep/gone.txt`\n"
	fRd2   = "`src/util.go`\n"
	fIgn3  = "dir/**\n!dir/keep/\n"
	fIgn4  = "*.json\n!config/**\n"
	fRd4   = "`config/app.json`\n`config/prod/eu/app.json`\n`other/app.json`\n"
	fIgn5  = "dir/**\n"
	fRd5   = "`dir/a/b/gone.txt`\n`lib/util.go`\n"
	fIgn6  = "/**\n!/keep/\n!/keep/**\n"
	fRd6   = "`lib/util.go`\n`keep/sub/gone.txt`\n`other/gone.txt`\n"
	fSugg  = "maybe moved to:"
	strict = "-strict"
)

// TS-1 (CA-6). Em 62023d3: 1 finding, generated 0, saida 1.
func TestFinalTS1_CA6(t *testing.T) {
	o, code, _ := repo(t, fIgn1, fRd1, []string{"dir/keep/kept.txt"}, js...)
	is(t, "findings", vals(o), []string{})
	is(t, "generated", o.Stats.Generated, 1)
	is(t, "saida", code, 0)
}

// TS-2 (CA-7). Em 62023d3: 2 sugestoes e 2 linhas.
func TestFinalTS2_CA7(t *testing.T) {
	files := []string{"src/main.go", "pkg/util.go", "dir/keep/sub/util.go"}
	o, _, _ := repo(t, fIgn1, fRd2, files, js...)
	if len(o.Findings) != 1 {
		t.Fatalf("findings = %+v", o.Findings)
	}
	is(t, "suggestions", o.Findings[0].Suggestions, []string{"pkg/util.go"})
	_, _, txt := repo(t, fIgn1, fRd2, files)
	is(t, "linhas maybe moved to", countOf(txt, fSugg), 1)
}

// TS-3 (CA-8). Em 62023d3 e b9cdca7: 1 finding, saida 1.
func TestFinalTS3_CA8(t *testing.T) {
	o, code, _ := repo(t, fIgn3, fRd1, []string{"dir/keep/kept.txt"}, js...)
	is(t, "findings", vals(o), []string{})
	is(t, "generated", o.Stats.Generated, 1)
	is(t, "saida", code, 0)
}

// TS-4 (CA-9). Em 62023d3: 1 finding sem sugestao, generated 2.
func TestFinalTS4_CA9(t *testing.T) {
	o, code, _ := repo(t, fIgn4, fRd4, []string{"config/base.yml", "config/eu/old/app.json"}, js...)
	is(t, "findings", vals(o), []string{"config/app.json", "config/prod/eu/app.json"})
	for _, f := range o.Findings {
		is(t, "suggestions de "+f.Value, f.Suggestions, []string{"config/eu/old/app.json"})
	}
	is(t, "generated", o.Stats.Generated, 1)
	is(t, "saida", code, 1)
}

// TS-5 (CA-10), F5 e F6 pelo binario (a igualdade entre as tres versoes e o roteiro ts5-fixtures.sh).
// Verde antes e depois.
func TestFinalTS5_CA10(t *testing.T) {
	o, code, _ := repo(t, fIgn5, fRd5, []string{"dir/lib/util.go", "src/main.go"}, js...)
	is(t, "F5 findings", vals(o), []string{})
	is(t, "F5 generated", o.Stats.Generated, 1)
	is(t, "F5 saida", code, 0)
	for _, args := range [][]string{js, {"-format", "json", strict}} {
		o, code, _ = repo(t, fIgn6, fRd6, []string{"keep/lib/util.go", "other/x.txt"}, args...)
		is(t, "F6 findings", vals(o), []string{"keep/sub/gone.txt"})
		is(t, "F6 generated", o.Stats.Generated, 1)
		is(t, "F6 saida", code, 1)
	}
	o, _, _ = repo(t, fIgn6, fRd6, []string{"keep/lib/util.go", "other/x.txt"}, js...)
	is(t, "F6 unanchored", o.Stats.Unanchored, 0)
}

func countOf(s, sub string) int { return bytes.Count([]byte(s), []byte(sub)) }
