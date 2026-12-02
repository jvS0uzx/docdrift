package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Fixtures dos AJUSTES 1 a 3 do Revisor (ficha 2026-12-01 gitignore aninhados). Sem chamar o git:
// o veredito do git de cada caminho esta na ficha (secao 4). Mesmo conteudo em cmd/docdrift e em
// internal/check.
var ambFix = map[string]map[string]string{
	// AJUSTE 1: a pasta do doc ignora uma pasta/extensao, e o doc fala da raiz.
	"D":       {"docs/.gitignore": "/api/\n", "docs/guide.md": "`api/gone.go`\n", "api/main.go": ""},
	"E":       {"infra/.gitignore": "*.js\n", "infra/README.md": "`src/gone.js`\n", "src/main.js": ""},
	"S":       {"docs/.gitignore": "*.json\n", "docs/guide.md": "`src/old.json`\n", "src/main.go": ""},
	"STARDOT": {"docs/.gitignore": "*.*\n!*.md\n", "docs/guide.md": "`src/gone.go`\n", "src/main.go": ""},
	// AJUSTE 2: `*/` ignora toda pasta. A2 cai na regra do AJUSTE 1 (src so na raiz); PROT nao (src
	// existe nos dois lugares), so a protecao da pasta que ignora qualquer nome o salva.
	"A2":   {"storage/.gitignore": "*/\n", "storage/README.md": "`src/gone.go`\n", "src/main.go": ""},
	"PROT": {"storage/.gitignore": "*/\n", "storage/README.md": "`src/gone.go`\n", "storage/src/x.go": "", "src/main.go": ""},
	// Guardas do AJUSTE 1: a pasta do doc continua julgando. G6: nome sem barra; em codigo ele nem vira
	// citacao (so link), entao a guarda e o link `old.json`.
	"G1": {"docs/.gitignore": "/api/\n", "docs/api/old.go": "", "api/main.go": "", "docs/guide.md": "`api/gone.go`\n"},
	"G2": {"docs/.gitignore": "/gen/\n", "docs/gen/old.go": "", "src/main.go": "", "docs/guide.md": "`gen/gone.go`\n"},
	"G3": {"docs/.gitignore": "/gen/\n", "src/main.go": "", "docs/guide.md": "`gen/gone.go`\n"},
	"G4": {"docs/.gitignore": "/api/\n", "api/main.go": "", "docs/guide.md": "[x](api/gone.md)\n"},
	"G6": {"docs/.gitignore": "*.json\n", "src/main.go": "", "docs/guide.md": "[x](old.json)\n"},
	// AJUSTE 3 (a): a citacao termina em `/`, entao a leitura pela pasta do doc pergunta por pasta.
	"DIR": {"frontend/.gitignore": "/src/gen/\n", "frontend/src/app.ts": "", "frontend/README.md": "`src/gen/`\n"},
}

func ambTree(t *testing.T, name string) string {
	t.Helper()
	root := t.TempDir()
	nxPut(t, filepath.Join(root, ".git", "HEAD"), nxHead)
	for rel, body := range ambFix[name] {
		nxPut(t, filepath.Join(root, filepath.FromSlash(rel)), body)
	}
	return root
}

// AJUSTE 1 e 2 pelo binario: findings e saida 1. Hoje: 0 findings, saida 0.
func TestAmbiguousTS_Ajustes1e2(t *testing.T) {
	for _, c := range []struct{ n, want string }{
		{"D", "api/gone.go"}, {"E", "src/gone.js"}, {"S", "src/old.json"}, {"STARDOT", "src/gone.go"},
		{"A2", "src/gone.go"}, {"PROT", "src/gone.go"},
	} {
		t.Run(c.n, func(t *testing.T) {
			o, code := nxRun(t, ambTree(t, c.n))
			nxWant(t, c.n, o, code, []string{c.want}, -1, 1)
		})
	}
}

// Guardas: 0 findings, generated 1, saida 0, hoje e depois.
func TestAmbiguousTS_Guardas(t *testing.T) {
	for _, n := range []string{"G1", "G2", "G3", "G4", "G6", "DIR"} {
		t.Run(n, func(t *testing.T) {
			o, code := nxRun(t, ambTree(t, n))
			nxWant(t, n, o, code, nil, 1, 0)
		})
	}
}

// NIT do README: a leitura a partir da pasta do doc e a excecao do `*` entram nas Limitations, nos
// dois idiomas, uma vez cada. Compara com espacos e quebras de linha normalizados, para o texto
// poder ser quebrado no arquivo.
func TestAmbiguousReadmeLimitacoes(t *testing.T) {
	space := regexp.MustCompile(`\s+`)
	for file, want := range map[string]string{
		"README.md": "A path is also tested from the folder of the document that cites it, so a `.gitignore` in that folder can silence it. " +
			"That is skipped when the document's folder ignores every name (a `*`, even with exceptions) and, for a path in code with no `..`, " +
			"when its first folder exists in the root but not beside the document: then the path is read as relative to the root.",
		"README.pt-BR.md": "O caminho também é testado a partir da pasta do documento que o cita, então um `.gitignore` dessa pasta pode silenciá-lo. " +
			"Isso não vale quando a pasta do documento ignora qualquer nome (um `*`, mesmo com exceções) nem, para um caminho em código sem `..`, " +
			"quando a primeira pasta existe na raiz e não ao lado do documento: aí o caminho é lido como relativo à raiz.",
	} {
		b, err := os.ReadFile(filepath.Join("..", "..", file))
		if err != nil {
			t.Fatal(err)
		}
		is(t, file+": frase da pasta do documento", strings.Count(space.ReplaceAllString(string(b), " "), want), 1)
	}
}
