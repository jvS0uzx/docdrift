package gitignore

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

// Um Tree guarda todas as regras de todas as pastas ate o fim da execucao, e o coletor de lixo
// deixa o heap crescer ate perto do dobro do que esta vivo: cada byte da regra pesa em dobro no
// pico. Com a lista de segmentos dentro da regra ela tinha 48 bytes; hoje tem 24 em 64 bits.
func TestRuleTamanho(t *testing.T) {
	if got := reflect.TypeOf(rule{}).Size(); got > 24 {
		t.Errorf("rule ocupa %d bytes, esperado ate 24", got)
	}
}

// Um Tree le um .gitignore por pasta. Com o buffer padrao do Scanner (4 KB), so os buffers eram um
// quarto do que a caminhada alocava (31 de 120 MB, 8.421 pastas). Medido no Go 1.22.12 e no 1.26.10, com e sem -race: 5.581 a 5.664 bytes
// alocados por pasta com o buffer padrao, 1.525 a 1.608 com o de 512.
func TestTreeAlocacaoPorPasta(t *testing.T) {
	const folders = 500
	dir := t.TempDir()
	paths := make([]string, folders)
	for i := range paths {
		d := filepath.Join(dir, fmt.Sprintf("p%03d", i))
		if err := os.Mkdir(d, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(d, ".gitignore"), []byte("*.exts0\n/sos0/\nnomes0\nnomes1\nnomes2\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		paths[i] = fmt.Sprintf("p%03d/f.go", i)
	}

	tr := NewTree(dir)
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for _, p := range paths {
		tr.MatchEntry(p, false)
	}
	runtime.ReadMemStats(&after)

	got := (after.TotalAlloc - before.TotalAlloc) / folders
	t.Logf("%d bytes alocados por pasta", got)
	if got > 3000 {
		t.Errorf("ler o .gitignore de uma pasta aloca %d bytes, esperado ate 3000", got)
	}
}
