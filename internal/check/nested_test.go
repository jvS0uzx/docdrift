package check

import (
	"io/fs"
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

// nxAll roda um Checker so (as estatisticas somam) em todos os .md embaixo de cada pasta, como o
// binario faz.
func nxAll(t *testing.T, opt Options, dirs ...string) ([]Finding, Stats) {
	t.Helper()
	opt.Home = t.TempDir()
	c := New(opt)
	var out []Finding
	for _, d := range dirs {
		err := filepath.WalkDir(d, func(p string, e fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if e.IsDir() && strings.HasPrefix(e.Name(), ".") && p != d {
				return filepath.SkipDir
			}
			if !e.IsDir() && strings.HasSuffix(p, ".md") {
				b, err := os.ReadFile(p)
				if err != nil {
					return err
				}
				out = append(out, c.File(p, b)...)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return out, c.Stats
}

// nxWant confere os findings (valores ordenados) e a contagem de generated; ign < 0 nao confere.
func nxWant(t *testing.T, label string, fs []Finding, st Stats, want []string, ign int) {
	t.Helper()
	if got := values(fs); strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("%s: findings = %v, want %v", label, got, want)
	}
	if ign >= 0 && st.Ignored != ign {
		t.Errorf("%s: generated (Stats.Ignored) = %d, want %d", label, st.Ignored, ign)
	}
}

// TI-6 (CA-1 a CA-4, CA-6): Checker.File em N1, N2, N3, N4 e N6. Em 5093537 os 5 falham.
func TestNestedTI6_CA1a4_CA6(t *testing.T) {
	t.Run("N1_CA1", func(t *testing.T) {
		root := nxPrep(t, "N1")
		fs, st := nxAll(t, Options{}, root)
		nxWant(t, "N1", fs, st, nil, 1)
	})
	t.Run("N2_CA2", func(t *testing.T) {
		root := nxPrep(t, "N2")
		fs, st := nxAll(t, Options{}, root)
		nxWant(t, "N2 da raiz", fs, st, nil, 1)
		fs, st = nxAll(t, Options{}, filepath.Join(root, "frontend"))
		nxWant(t, "N2 de dentro de frontend/", fs, st, nil, 1)
	})
	t.Run("N3_CA3", func(t *testing.T) {
		root := nxPrep(t, "N3")
		fs, st := nxAll(t, Options{}, root)
		nxWant(t, "N3", fs, st, []string{"src/util.go"}, -1)
		if len(fs) == 1 {
			eq(t, "N3 suggestions", fs[0].Suggestions, []string{"pkg/util.go"})
		}
	})
	t.Run("N4_CA4", func(t *testing.T) {
		root := nxPrep(t, "N4")
		fs, st := nxAll(t, Options{}, root)
		nxWant(t, "N4", fs, st, []string{"config/app.json"}, 1)
	})
	t.Run("N6_CA6", func(t *testing.T) {
		root := nxPrep(t, "N6")
		fs, st := nxAll(t, Options{}, root)
		nxWant(t, "N6", fs, st, []string{"other/cache/a.ts", "sub/deep/cache/a.ts"}, 1)
	})
}

// TI-7 (CA-5, CA-8 a CA-10): N5, N7, N8, N8b, N9, N16 e N20. Em 5093537, N5, N8, N8b e N9 passam
// (guardas); N7, N16 e N20 falham.
func TestNestedTI7_CA5_CA8a10(t *testing.T) {
	t.Run("N5_CA5_guarda", func(t *testing.T) {
		fs, st := nxAll(t, Options{}, nxPrep(t, "N5"))
		nxWant(t, "N5", fs, st, nil, 1)
	})
	t.Run("N7_CA8", func(t *testing.T) {
		root := nxPrep(t, "N7")
		fs, st := nxAll(t, Options{}, root)
		nxWant(t, "N7 normal", fs, st, nil, 1)
		eq(t, "N7 normal unanchored", st.Unresolved, 1)
		fs, st = nxAll(t, Options{Strict: true}, root)
		nxWant(t, "N7 -strict", fs, st, []string{"nope/a.json"}, -1)
	})
	for _, n := range []string{"N8", "N8b", "N9"} {
		t.Run(n+"_CA9_guarda", func(t *testing.T) {
			fs, st := nxAll(t, Options{}, nxPrep(t, n))
			nxWant(t, n, fs, st, []string{"src/gone.go"}, -1)
		})
	}
	for _, n := range []string{"N16", "N20"} {
		t.Run(n+"_CA10", func(t *testing.T) {
			fs, st := nxAll(t, Options{}, nxPrep(t, n))
			nxWant(t, n, fs, st, nil, 1)
		})
	}
}

// TI-8 (CA-11 a CA-14): N10 a N15 e N17 a N19. Em 5093537, N12, N15, N18 e N19 passam (guardas);
// N10, N11, N13, N14 e N17 falham.
func TestNestedTI8_CA11a14(t *testing.T) {
	t.Run("N10_CA12", func(t *testing.T) {
		fs, st := nxAll(t, Options{}, nxPrep(t, "N10"))
		nxWant(t, "N10", fs, st, []string{"src/gone.json"}, 2)
	})
	t.Run("N11_CA11", func(t *testing.T) {
		root := nxPrep(t, "N11")
		fs, st := nxAll(t, Options{}, nxN11(t, root))
		nxWant(t, "N11", fs, st, []string{"pkg/gone.json"}, 1)
	})
	t.Run("N12_CA11_guarda", func(t *testing.T) {
		root := nxPrep(t, "N12")
		fs, st := nxAll(t, Options{Also: []string{nxOutro(t)}}, root)
		nxWant(t, "N12", fs, st, []string{"src/gen/x.ts"}, -1)
	})
	t.Run("N13_CA13", func(t *testing.T) {
		fs, st := nxAll(t, Options{}, nxPrep(t, "N13"))
		nxWant(t, "N13", fs, st, []string{"src/forced.go"}, -1)
		if len(fs) == 1 {
			eq(t, "N13 suggestions", len(fs[0].Suggestions), 0)
		}
	})
	t.Run("N14_CA12", func(t *testing.T) {
		fs, st := nxAll(t, Options{}, nxPrep(t, "N14"))
		nxWant(t, "N14", fs, st, nil, 1)
	})
	t.Run("N15_CA13_guarda", func(t *testing.T) {
		xdg := t.TempDir()
		nxPut(t, filepath.Join(xdg, "git", "ignore"), "*.tsx\n")
		t.Setenv("XDG_CONFIG_HOME", xdg)
		fs, st := nxAll(t, Options{}, nxPrep(t, "N15"))
		nxWant(t, "N15", fs, st, []string{"src/b.tsx", "src/gen/a.ts"}, -1)
	})
	t.Run("N17_CA11", func(t *testing.T) {
		fs, st := nxAll(t, Options{}, nxPrep(t, "N17"))
		nxWant(t, "N17", fs, st, nil, 1)
	})
	t.Run("N18_CA14_guarda", func(t *testing.T) {
		fs, st := nxAll(t, Options{}, nxPrep(t, "N18"))
		nxWant(t, "N18", fs, st, []string{"app/i/gen/a.ts"}, -1)
	})
	t.Run("N19_CA14_guarda", func(t *testing.T) {
		fs, st := nxAll(t, Options{}, nxPrep(t, "N19"))
		nxWant(t, "N19", fs, st, []string{"pkg/gen/a.ts", "sub/gen/a.ts"}, -1)
	})
}
