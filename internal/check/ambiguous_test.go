package check

import (
	"path/filepath"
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

// AJUSTE 1 (muda o B-1 (b)): um caminho em codigo, sem `..`, nao e lido a partir da pasta do doc
// quando o primeiro pedaco existe na raiz e nao existe na pasta do doc. Hoje cada um dos 4 da lista
// sai com 0 findings e `generated` 1: a regra da pasta do doc cala um alarme verdadeiro.
func TestAmbiguousAjuste1_NaoLeDaPastaDoDocQuandoOPrimeiroPedacoEDaRaiz(t *testing.T) {
	for _, c := range []struct{ n, want string }{
		{"D", "api/gone.go"}, {"E", "src/gone.js"}, {"S", "src/old.json"}, {"STARDOT", "src/gone.go"},
	} {
		t.Run(c.n, func(t *testing.T) {
			fs, st := nxAll(t, Options{}, ambTree(t, c.n))
			nxWant(t, c.n, fs, st, []string{c.want}, 0)
		})
	}
}

// AJUSTE 2: `*/` ignora toda pasta e escapava da protecao (que pergunta por um nome de arquivo).
// A2 e vermelho pela regra do AJUSTE 1 tambem; PROT so pela protecao (src existe na raiz e na pasta
// do doc, entao a regra do AJUSTE 1 nao se aplica). Para o git, storage/src/gone.go e ignorado: a
// protecao e uma decisao do B-1 (b), nao uma resposta do git.
func TestAmbiguousAjuste2_BarraFinalNaoEscapaDaProtecao(t *testing.T) {
	for _, n := range []string{"A2", "PROT"} {
		t.Run(n, func(t *testing.T) {
			fs, st := nxAll(t, Options{}, ambTree(t, n))
			nxWant(t, n, fs, st, []string{"src/gone.go"}, 0)
		})
	}
}

// Guardas do AJUSTE 1: passam hoje e tem de continuar passando. O primeiro pedaco existe nos dois
// lugares (G1), so na pasta do doc (G2) ou em nenhum (G3); link (G4); link sem barra (G6; em codigo, um nome sem barra nao e citacao). O
// caminho com `..` e o N20 de TestNestedTI7.
func TestAmbiguousAjuste1_Guardas(t *testing.T) {
	for _, n := range []string{"G1", "G2", "G3", "G4", "G6"} {
		t.Run(n, func(t *testing.T) {
			fs, st := nxAll(t, Options{}, ambTree(t, n))
			nxWant(t, n, fs, st, nil, 1)
		})
	}
}

// AJUSTE 3 (a): a leitura pela pasta do doc passa isDir da citacao. `src/gen/` com a regra
// `/src/gen/` (so pasta) em frontend/.gitignore. Passa hoje; falha se isDir for fixado em false.
func TestAmbiguousAjuste3a_CitacaoDePastaUsaIsDir(t *testing.T) {
	fs, st := nxAll(t, Options{}, ambTree(t, "DIR"))
	nxWant(t, "DIR", fs, st, nil, 1)
}
