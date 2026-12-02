package check

import (
	"path/filepath"
	"testing"
)

// Um caminho com `..` e lido da pasta do doc mesmo com o `..` no meio. No comeco, o proprio `..`
// existe nos dois lugares e a regra ja nao se aplicaria; no meio, so a conferencia do `..` decide.
func TestStartsAtRootPontoPontoNoMeio(t *testing.T) {
	cite := "`api/../gen/x.ts`\n"
	root := t.TempDir()
	nxPut(t, filepath.Join(root, ".git", "HEAD"), nxHead)
	nxPut(t, filepath.Join(root, "api", "main.go"), "")
	nxPut(t, filepath.Join(root, "docs", ".gitignore"), "/gen/\n")
	md := filepath.Join(root, "docs", "guide.md")
	nxPut(t, md, cite)

	got, st := run(t, Options{}, md, cite)
	eq(t, "findings", values(got), []string(nil))
	eq(t, "Ignored", st.Ignored, 1)
}
