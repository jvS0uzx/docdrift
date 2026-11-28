package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"testing"
)

type out struct {
	Findings []struct {
		Value       string   `json:"value"`
		Suggestions []string `json:"suggestions"`
	} `json:"findings"`
	Stats struct {
		Claims     int `json:"claims"`
		Generated  int `json:"generated"`
		Unanchored int `json:"unanchored"`
	} `json:"stats"`
}

// repo monta o fixture e roda run() como o binario faz (-format json), devolvendo saida e codigo.
func repo(t *testing.T, gitignore, readme string, files []string, args ...string) (out, int, string) {
	t.Helper()
	dir := t.TempDir()
	put := func(rel, body string) {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put(".git/HEAD", "ref: refs/heads/main\n")
	put(".gitignore", gitignore)
	put("README.md", readme)
	for _, f := range files {
		put(f, "")
	}
	var so, se bytes.Buffer
	code := run(append(args, dir), &so, &se)
	var o out
	if len(args) > 0 && args[0] == "-format" && args[1] == "json" {
		if err := json.Unmarshal(so.Bytes(), &o); err != nil {
			t.Fatalf("json: %v\n%s", err, so.String())
		}
	}
	return o, code, so.String()
}

func vals(o out) []string {
	r := []string{}
	for _, f := range o.Findings {
		r = append(r, f.Value)
	}
	sort.Strings(r)
	return r
}

func is(t *testing.T, what string, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s = %v, want %v", what, got, want)
	}
}

var js = []string{"-format", "json"}

// TS-1 (CA-5). Base b9cdca7: 3 findings, generated 1, saida 1.
func TestTS1_CA5(t *testing.T) {
	o, code, _ := repo(t, "/data/**/*.csv\n", "`data/raw.csv`\n`data/2026/raw.csv`\n`data/2026/11/raw.csv`\n`data/2026/notes.txt`\n", []string{"data/schema.json"}, js...)
	is(t, "findings", vals(o), []string{"data/2026/notes.txt"})
	is(t, "generated", o.Stats.Generated, 3)
	is(t, "saida", code, 1)
}

// TS-2 (CA-6). Base: 3 sugestoes.
func TestTS2_CA6(t *testing.T) {
	o, _, _ := repo(t, "gen/**/cache/\n", "`src/util.go`\n", []string{"src/main.go", "pkg/util.go", "gen/cache/util.go", "gen/a/b/cache/util.go"}, js...)
	if len(o.Findings) != 1 {
		t.Fatalf("findings = %+v", o.Findings)
	}
	is(t, "suggestions", o.Findings[0].Suggestions, []string{"pkg/util.go"})
	_, _, txt := repo(t, "gen/**/cache/\n", "`src/util.go`\n", []string{"src/main.go", "pkg/util.go", "gen/cache/util.go", "gen/a/b/cache/util.go"})
	n := bytes.Count([]byte(txt), []byte("maybe moved to:"))
	is(t, "linhas maybe moved to", n, 1)
}

// TS-3 (CA-7). Base: 0 findings, generated 3, saida 0.
func TestTS3_CA7(t *testing.T) {
	o, code, _ := repo(t, "*.json\n!config/**/*.json\n", "`config/app.json`\n`config/prod/eu/app.json`\n`other/app.json`\n", []string{"config/base.yml"}, js...)
	is(t, "findings", vals(o), []string{"config/app.json", "config/prod/eu/app.json"})
	is(t, "generated", o.Stats.Generated, 1)
	is(t, "saida", code, 1)
}

// TS-4 (CA-8). Igual a base: passa antes e depois.
func TestTS4_CA8(t *testing.T) {
	o, code, _ := repo(t, "a/**/b\n", "`lib/util.go`\n", []string{"a/lib/util.go"}, js...)
	is(t, "claims", o.Stats.Claims, 1)
	is(t, "findings", len(o.Findings), 0)
	is(t, "unanchored", o.Stats.Unanchored, 0)
	is(t, "generated", o.Stats.Generated, 0)
	is(t, "saida", code, 0)
}

// TS-7 (CA-14). Base: findings [logs/gone.go src/x/logs/gone.go], generated 0, unanchored 0, saida 1.
func TestTS7_CA14(t *testing.T) {
	ign, md := "/**/logs\n", "`lib/util.go`\n`logs/gone.go`\n`src/x/logs/gone.go`\n"
	files := []string{"logs/lib/util.go", "src/main.go"}
	o, code, _ := repo(t, ign, md, files, js...)
	is(t, "findings", vals(o), []string{})
	is(t, "generated", o.Stats.Generated, 2)
	is(t, "unanchored", o.Stats.Unanchored, 1)
	is(t, "saida", code, 0)
	o, _, _ = repo(t, ign, md, files, "-format", "json", "-strict")
	is(t, "strict findings", vals(o), []string{"lib/util.go"})
}

// TS-8 (CA-15). Base: 0 findings, generated 4, saida 0.
func TestTS8_CA15(t *testing.T) {
	o, code, _ := repo(t, "bin/\n!**/src/main/**/bin/\n", "`src/main/java/bin/tool.sh`\n`src/main/bin/run.sh`\n`bin/tool.sh`\n`src/test/bin/x.sh`\n", []string{"src/main/java/App.java"}, js...)
	is(t, "findings", vals(o), []string{"src/main/bin/run.sh", "src/main/java/bin/tool.sh"})
	is(t, "generated", o.Stats.Generated, 2)
	is(t, "saida", code, 1)
}
