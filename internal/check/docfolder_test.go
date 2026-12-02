package check

import (
	"path/filepath"
	"testing"
)

// A pasta do doc so deixa de julgar quando ignora qualquer nome. Um `?` ignora so nomes de um
// caractere: nao pode desligar a leitura a partir dela.
func TestDocFolderInterrogacaoNaoDesligaALeitura(t *testing.T) {
	readme := "`src/generated/api.ts`\n"
	root := t.TempDir()
	nxPut(t, filepath.Join(root, ".git", "HEAD"), nxHead)
	nxPut(t, filepath.Join(root, "frontend", ".gitignore"), "?\n/src/generated/\n")
	nxPut(t, filepath.Join(root, "frontend", "src", "app.ts"), "")
	md := filepath.Join(root, "frontend", "README.md")
	nxPut(t, md, readme)

	got, st := run(t, Options{}, md, readme)
	eq(t, "findings", values(got), []string(nil))
	eq(t, "Ignored", st.Ignored, 1)
}
