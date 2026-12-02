package gitignore

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// AJUSTE 3 (b) da revisao: uma linha de uns 2.000 bytes nao pode cortar as regras que vem depois
// dela. O Scanner do Load para no primeiro token maior que o buffer maximo: com o limite padrao
// (64 KB) a linha passa, com um limite de 512 as regras seguintes somem em silencio. Passa hoje.
func TestLoadLinhaLongaNaoCortaAsRegrasSeguintes(t *testing.T) {
	dir := t.TempDir()
	long := strings.Repeat("x", 2000) + ".tmp"
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(long+"\n*.log\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if !Load(filepath.Join(dir, ".gitignore")).Match("a.log", false) {
		t.Errorf("Load: a regra *.log depois da linha longa nao valeu")
	}
	if !NewTree(dir).Match("sub/a.log", false) {
		t.Errorf("Tree: a regra *.log depois da linha longa nao valeu")
	}
	if NewTree(dir).Match("a.txt", false) {
		t.Errorf("a.txt nao devia ser ignorado")
	}
}
