package check

import (
	"path/filepath"
	"testing"
)

// A protecao pergunta por um arquivo na propria pasta e por um dentro de uma subpasta. Cada caso
// so e visto por uma das duas perguntas: sem ela, o finding some.
func TestEveryNamePrecisaDasDuasPerguntas(t *testing.T) {
	for _, c := range []struct{ name, ignore, cite, want string }{
		{"arquivo direto", "/*\n!/*/\n", "[x](old.md)\n", "old.md"},
		{"dentro de subpasta", "*/*\n", "`src/gone.go`\n", "src/gone.go"},
	} {
		t.Run(c.name, func(t *testing.T) {
			root := t.TempDir()
			nxPut(t, filepath.Join(root, ".git", "HEAD"), nxHead)
			nxPut(t, filepath.Join(root, "src", "main.go"), "")
			nxPut(t, filepath.Join(root, "storage", ".gitignore"), c.ignore)
			nxPut(t, filepath.Join(root, "storage", "src", "x.go"), "")
			md := filepath.Join(root, "storage", "README.md")
			nxPut(t, md, c.cite)

			got, st := run(t, Options{Strict: true}, md, c.cite)
			eq(t, "findings", values(got), []string{c.want})
			eq(t, "Ignored", st.Ignored, 0)
		})
	}
}
