package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Fixtures N1 a N20 da ficha 2026-12-01 (roteiro fixtures.sh), sem chamar o git: o veredito do
// git para cada caminho esta registrado na ficha. Mesmo conteudo nos testes de cmd/docdrift
// (TS) e de internal/check (TI).
var nxFix = map[string]map[string]string{
	"N1":  {".gitignore": "*.log\n", "frontend/.gitignore": "/src/generated/\n", "frontend/src/app.ts": "", "README.md": "`frontend/src/generated/api.ts`\n"},
	"N2":  {".gitignore": "*.log\n", "frontend/.gitignore": "/src/generated/\n", "frontend/src/app.ts": "", "frontend/README.md": "`src/generated/api.ts`\n"},
	"N3":  {"backend/.gitignore": "/cache/\n", "backend/cache/util.go": "", "pkg/util.go": "", "src/main.go": "", "README.md": "`src/util.go`\n"},
	"N4":  {".gitignore": "*.json\n", "config/.gitignore": "!*.json\n", "config/base.yml": "", "other/x.txt": "", "README.md": "`config/app.json`\n`other/app.json`\n"},
	"N5":  {".gitignore": "/gen/\n", "gen/.gitignore": "!keep.ts\n", "gen/old.ts": "", "README.md": "`gen/keep.ts`\n"},
	"N6":  {"sub/.gitignore": "/cache/\n", "sub/deep/x.txt": "", "other/x.txt": "", "README.md": "`sub/cache/a.ts`\n`sub/deep/cache/a.ts`\n`other/cache/a.ts`\n"},
	"N7":  {"sub/.gitignore": "*.json\n", "sub/x.txt": "", "README.md": "`sub/nope/a.json`\n`nope/a.json`\n"},
	"N8":  {"storage/.gitignore": "*\n!README.md\n!.gitignore\n", "src/main.go": "", "storage/README.md": "`src/gone.go`\n"},
	"N8b": {".gitignore": "/docs/\n", "src/main.go": "", "docs/BRIEF.md": "`src/gone.go`\n"},
	"N9":  {"data/.gitignore": "*\n!.gitignore\n", "src/main.go": "", "README.md": "`src/gone.go`\n"},
	"N10": {".gitignore": "*.json\n", "inner/.git/HEAD": nxHead, "inner/.gitignore": "/src/gen/\n", "inner/src/a.ts": "", "README.md": "`inner/src/gen/x.ts`\n", "inner/README.md": "`src/gone.json`\n`src/gen/y.ts`\n"},
	"N11": {".gitignore": "*.json\n", "frontend/pkg/.gitignore": "/gen/\n", "frontend/pkg/a.ts": ""},
	"N12": {"src/a.go": "", "README.md": "`src/gen/x.ts`\n"},
	"N13": {"sub/.gitignore": "forced.go\n", "sub/forced.go": "", "src/main.go": "", "README.md": "`src/forced.go`\n"},
	"N14": {"sub/.gitignore": "/gen/\n", "sub/a.ts": "", "README.md": "`ln/gen/a.ts`\n"},
	"N15": {"src/a.ts": "", ".git/info/exclude": "/src/gen/\n", "README.md": "`src/gen/a.ts`\n`src/b.tsx`\n"},
	"N16": {".gitignore": "/frontend/src/generated/\n", "frontend/src/app.ts": "", "frontend/README.md": "`src/generated/api.ts`\n"},
	"N17": {"sub/.gitignore": "/gen/\n", "sub/a.ts": "", "README.md": "`sub/gen/a.ts`\n"},
	"N18": {"app/[id]/.gitignore": "/gen/\n", "app/[id]/a.ts": "", "app/i/a.ts": "", "README.md": "`app/i/gen/a.ts`\n"},
	"N19": {"sub/.gitignore": "/gen/\n", "pkg/.gitignore/x": "", "sub/a.ts": "", "pkg/a.ts": "", "README.md": "`sub/gen/a.ts`\n`pkg/gen/a.ts`\n"},
	"N20": {"a/shared/.gitignore": "/gen/\n", "a/shared/x.ts": "", "a/b/README.md": "`../shared/gen/x.ts`\n"},
}

const nxHead = "ref: refs/heads/main\n"

// nxPrep cria a arvore do fixture e devolve a raiz. N17 nao tem .git (a pasta do doc e a raiz);
// N14 ganha o link ln -> sub; N19 ganha o .gitignore sem permissao de leitura (pula se o
// sistema nao deixa ou se roda como root).
func nxPrep(t *testing.T, name string) string {
	t.Helper()
	root := t.TempDir()
	if name == "N17" {
		root = filepath.Join(root, "sem-git", "proj")
	} else {
		nxPut(t, filepath.Join(root, ".git", "HEAD"), nxHead)
	}
	for rel, body := range nxFix[name] {
		nxPut(t, filepath.Join(root, filepath.FromSlash(rel)), body)
	}
	switch name {
	case "N14":
		if err := os.Symlink("sub", filepath.Join(root, "ln")); err != nil {
			t.Skipf("sem link simbolico: %v", err)
		}
	case "N19":
		p := filepath.Join(root, "sub", ".gitignore")
		if err := os.Chmod(p, 0); err != nil {
			t.Skipf("sem chmod: %v", err)
		}
		t.Cleanup(func() { os.Chmod(p, 0o644) })
		if _, err := os.ReadFile(p); err == nil {
			t.Skip("o sistema deixa ler arquivo sem permissao (root?)")
		}
	}
	return root
}

func nxPut(t *testing.T, p, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// nxN11 monta a pasta de notas do N11: o front matter aponta repo: para frontend/ da raiz.
func nxN11(t *testing.T, root string) string {
	notes := t.TempDir()
	nxPut(t, filepath.Join(notes, "n.md"), "---\nrepo: "+filepath.Join(root, "frontend")+"\n---\n`pkg/gen/a.ts`\n`pkg/gone.json`\n")
	return notes
}

// nxOutro monta a segunda arvore do N12 (-also), com um .gitignore que nao deve valer.
func nxOutro(t *testing.T) string {
	outro := t.TempDir()
	nxPut(t, filepath.Join(outro, "src", ".gitignore"), "/gen/\n")
	return outro
}

// nxRun roda run() como o binario (-format json) nos alvos e devolve saida e codigo.
func nxRun(t *testing.T, args ...string) (out, int) {
	t.Helper()
	o, code, _, _ := nxRunRaw(t, append([]string{"-format", "json"}, args...)...)
	return o, code
}

func nxRunRaw(t *testing.T, args ...string) (out, int, string, string) {
	t.Helper()
	var so, se bytes.Buffer
	code := run(args, &so, &se)
	var o out
	if len(args) > 1 && args[0] == "-format" && args[1] == "json" {
		if err := json.Unmarshal(so.Bytes(), &o); err != nil {
			t.Fatalf("json: %v\n%s", err, so.String())
		}
	}
	return o, code, so.String(), se.String()
}

// nxWant confere findings, generated e codigo de saida; gen < 0 nao confere generated.
func nxWant(t *testing.T, label string, o out, code int, want []string, gen, wantCode int) {
	t.Helper()
	is(t, label+" findings", vals(o), append([]string{}, want...))
	if gen >= 0 {
		is(t, label+" generated", o.Stats.Generated, gen)
	}
	is(t, label+" saida", code, wantCode)
}

// TS-1 (CA-1 a CA-4): N1 a N4 pelo binario. Em 5093537 os 4 falham.
func TestNestedTS1_CA1a4(t *testing.T) {
	t.Run("N1_CA1", func(t *testing.T) {
		o, code := nxRun(t, nxPrep(t, "N1"))
		nxWant(t, "N1", o, code, nil, 1, 0)
	})
	t.Run("N2_CA2", func(t *testing.T) {
		root := nxPrep(t, "N2")
		o, code := nxRun(t, root)
		nxWant(t, "N2 da raiz", o, code, nil, 1, 0)
		o, code = nxRun(t, filepath.Join(root, "frontend"))
		nxWant(t, "N2 de dentro de frontend/", o, code, nil, 1, 0)
	})
	t.Run("N3_CA3", func(t *testing.T) {
		root := nxPrep(t, "N3")
		o, code := nxRun(t, root)
		nxWant(t, "N3", o, code, []string{"src/util.go"}, -1, 1)
		if len(o.Findings) == 1 {
			is(t, "N3 suggestions", o.Findings[0].Suggestions, []string{"pkg/util.go"})
		}
		_, _, txt, _ := nxRunRaw(t, root)
		is(t, "N3 linhas maybe moved to", strings.Count(txt, "maybe moved to:"), 1)
	})
	t.Run("N4_CA4", func(t *testing.T) {
		o, code := nxRun(t, nxPrep(t, "N4"))
		nxWant(t, "N4", o, code, []string{"config/app.json"}, 1, 1)
	})
}

// TS-2 (CA-5, CA-6, CA-8): N5 a N7. Em 5093537, N5 passa (guarda); N6 e N7 falham.
func TestNestedTS2_CA5_CA6_CA8(t *testing.T) {
	t.Run("N5_CA5_guarda", func(t *testing.T) {
		o, code := nxRun(t, nxPrep(t, "N5"))
		nxWant(t, "N5", o, code, nil, 1, 0)
	})
	t.Run("N6_CA6", func(t *testing.T) {
		o, code := nxRun(t, nxPrep(t, "N6"))
		nxWant(t, "N6", o, code, []string{"other/cache/a.ts", "sub/deep/cache/a.ts"}, 1, 1)
	})
	t.Run("N7_CA8", func(t *testing.T) {
		root := nxPrep(t, "N7")
		o, code := nxRun(t, root)
		nxWant(t, "N7", o, code, nil, 1, 0)
		is(t, "N7 unanchored", o.Stats.Unanchored, 1)
		o, code = nxRun(t, "-strict", root)
		nxWant(t, "N7 -strict", o, code, []string{"nope/a.json"}, -1, 1)
	})
}

// TS-3 (CA-9, CA-10): N8, N8b, N9, N16 e N20. Em 5093537, N8, N8b e N9 passam (guardas); N16 e
// N20 falham.
func TestNestedTS3_CA9_CA10(t *testing.T) {
	for _, n := range []string{"N8", "N8b", "N9"} {
		t.Run(n+"_CA9_guarda", func(t *testing.T) {
			o, code := nxRun(t, nxPrep(t, n))
			nxWant(t, n, o, code, []string{"src/gone.go"}, -1, 1)
		})
	}
	for _, n := range []string{"N16", "N20"} {
		t.Run(n+"_CA10", func(t *testing.T) {
			o, code := nxRun(t, nxPrep(t, n))
			nxWant(t, n, o, code, nil, 1, 0)
		})
	}
}

// TS-4 (CA-11 a CA-14): N10 a N15 e N17 a N19. Em 5093537, N12, N15, N18 e N19 passam (guardas);
// N10, N11, N13, N14 e N17 falham.
func TestNestedTS4_CA11a14(t *testing.T) {
	t.Run("N10_CA12", func(t *testing.T) {
		o, code := nxRun(t, nxPrep(t, "N10"))
		nxWant(t, "N10", o, code, []string{"src/gone.json"}, 2, 1)
	})
	t.Run("N11_CA11", func(t *testing.T) {
		o, code := nxRun(t, nxN11(t, nxPrep(t, "N11")))
		nxWant(t, "N11", o, code, []string{"pkg/gone.json"}, 1, 1)
	})
	t.Run("N12_CA11_guarda", func(t *testing.T) {
		root := nxPrep(t, "N12")
		o, code := nxRun(t, "-also", nxOutro(t), root)
		nxWant(t, "N12", o, code, []string{"src/gen/x.ts"}, -1, 1)
	})
	t.Run("N13_CA13", func(t *testing.T) {
		o, code := nxRun(t, nxPrep(t, "N13"))
		nxWant(t, "N13", o, code, []string{"src/forced.go"}, -1, 1)
		if len(o.Findings) == 1 {
			is(t, "N13 suggestions", len(o.Findings[0].Suggestions), 0)
		}
	})
	t.Run("N14_CA12", func(t *testing.T) {
		o, code := nxRun(t, nxPrep(t, "N14"))
		nxWant(t, "N14", o, code, nil, 1, 0)
	})
	t.Run("N15_CA13_guarda", func(t *testing.T) {
		xdg := t.TempDir()
		nxPut(t, filepath.Join(xdg, "git", "ignore"), "*.tsx\n")
		t.Setenv("XDG_CONFIG_HOME", xdg)
		o, code := nxRun(t, nxPrep(t, "N15"))
		nxWant(t, "N15", o, code, []string{"src/b.tsx", "src/gen/a.ts"}, -1, 1)
	})
	t.Run("N17_CA11", func(t *testing.T) {
		o, code := nxRun(t, nxPrep(t, "N17"))
		nxWant(t, "N17", o, code, nil, 1, 0)
	})
	t.Run("N18_CA14_guarda", func(t *testing.T) {
		o, code := nxRun(t, nxPrep(t, "N18"))
		nxWant(t, "N18", o, code, []string{"app/i/gen/a.ts"}, -1, 1)
	})
	t.Run("N19_CA14_guarda", func(t *testing.T) {
		o, code := nxRun(t, nxPrep(t, "N19"))
		nxWant(t, "N19", o, code, []string{"pkg/gen/a.ts", "sub/gen/a.ts"}, -1, 1)
	})
}

// TS-8 (CA-19): as linhas antigas do README somem (0 vezes) e as novas aparecem 1 vez, nos dois
// arquivos. Em 5093537: antigas 1 vez cada, novas 0.
func TestNestedTS8_CA19_README(t *testing.T) {
	for _, g := range []struct {
		file string
		old  []string
		new  []string
	}{
		{"README.md",
			[]string{"Only the root `.gitignore` is read"},
			[]string{
				"**Generated path.** Anything a `.gitignore` ignores, in the root or in a subfolder, plus `node_modules`,",
				"Only `.gitignore` files are read, from the root down: not `.git/info/exclude` nor your global excludes file.",
			}},
		{"README.pt-BR.md",
			[]string{"Só o `.gitignore` da raiz é lido"},
			[]string{
				"**Caminho gerado.** Tudo o que um `.gitignore` ignora, na raiz ou numa subpasta, mais `node_modules`,",
				"Só os arquivos `.gitignore` são lidos, da raiz para baixo: nem `.git/info/exclude`, nem o seu excludes global.",
			}},
	} {
		b, err := os.ReadFile(filepath.Join("..", "..", g.file))
		if err != nil {
			t.Fatal(err)
		}
		for _, s := range g.old {
			is(t, g.file+" antiga: "+s, strings.Count(string(b), s), 0)
		}
		for _, s := range g.new {
			is(t, g.file+" nova: "+s, strings.Count(string(b), s), 1)
		}
	}
}

// TS-8 (CA-20), guardas: go.mod sem require e o -h de 5093537 (testdata/help.golden,
// gerado pelo binario daquela versao). Verdes antes e depois.
func TestNestedTS8_CA20_Guardas(t *testing.T) {
	mod, err := os.ReadFile(filepath.Join("..", "..", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	is(t, "go.mod tem require", strings.Contains(string(mod), "require"), false)

	want, err := os.ReadFile(filepath.Join("testdata", "help.golden"))
	if err != nil {
		t.Fatal(err)
	}
	_, code, _, got := nxRunRaw(t, "-h")
	is(t, "-h saida", code, 0)
	// o checkout do Windows pode trocar \n por \r\n no golden: compara so o conteudo
	is(t, "-h texto", got, strings.ReplaceAll(string(want), "\r\n", "\n"))
}
