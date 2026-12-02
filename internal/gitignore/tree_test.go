package gitignore

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Testes de gitignore.Tree (ficha 2026-12-01, gitignore aninhados). Enquanto Tree e NewTree nao
// existem, este arquivo nao compila e derruba o pacote inteiro: esse e o vermelho esperado.

// Arvores da T4. Cada chave de ign e uma pasta; o valor, o .gitignore dela. Esperado: coluna "git"
// da T4, medida com `git check-ignore --no-index` (git 2.56.1, Linux). Nao chama o git.
type t4Tree struct {
	ign  map[string]string
	dirs []string
}

var t4Trees = map[string]t4Tree{
	"A": {map[string]string{"": "*.log\n/out2/\n", "sub": "!keep.log\n/gen/\ntmp/x\n*.tmp\n", "sub/deep": "!a.tmp\n", "out2": "!*\n"},
		[]string{"sub/deep", "out2", "pkg"}},
	"B": {map[string]string{"s": "*\n!.gitignore\n"}, []string{"s/t"}},
	"C": {map[string]string{"app/[id]": "/gen/\n*.tmp\n"}, []string{"app/[id]", "app/i"}},
}

type t4Case struct {
	n     int
	tree  string
	path  string
	isDir bool
	want  bool
}

var t4 = []t4Case{
	{1, "A", "x.log", false, true},
	{2, "A", "sub/x.log", false, true},
	{3, "A", "sub/keep.log", false, false},
	{4, "A", "keep.log", false, true},
	{5, "A", "sub/deep/keep.log", false, false},
	{6, "A", "sub/gen/a.ts", false, true},
	{7, "A", "sub/deep/gen/a.ts", false, false},
	{8, "A", "gen/a.ts", false, false},
	{9, "A", "sub/tmp/x", false, true},
	{10, "A", "sub/deep/tmp/x", false, false},
	{11, "A", "sub/a.tmp", false, true},
	{12, "A", "sub/deep/a.tmp", false, false},
	{13, "A", "sub/deep/b.tmp", false, true},
	{14, "A", "pkg/a.tmp", false, false},
	{15, "A", "out2/a.txt", false, true},
	{16, "A", "sub/nope/gen/a.log", false, true},
	{17, "A", "sub/nope/a.tmp", false, true},
	{18, "A", "nope/a.tmp", false, false},
	{19, "A", "nope/nope/a.log", false, true},
	{20, "B", "s", true, false},
	{21, "B", "s/a", false, true},
	{22, "B", "s/t", true, true},
	{23, "B", "s/.gitignore", false, false},
	{24, "B", "s/t/.gitignore", false, true},
	{25, "C", "app/[id]/gen/a", false, true},
	{26, "C", "app/[id]/a.tmp", false, true},
	{27, "C", "app/i/a.tmp", false, false},
	{28, "C", "app/i/gen/a", false, false},
}

// t4Build monta uma arvore da T4 em disco. Os .gitignore levam comentario e \r\n (CA-7 / TI-1).
// Com files, cria tambem cada caminho da tabela como arquivo ou pasta, para a caminhada do TI-5.
func t4Build(t *testing.T, name string, files bool) string {
	t.Helper()
	root := t.TempDir()
	tr := t4Trees[name]
	for _, d := range tr.dirs {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for d, c := range tr.ign {
		body := "# comentario\r\n" + strings.ReplaceAll(c, "\n", "\r\n")
		if err := os.WriteFile(filepath.Join(root, d, ".gitignore"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if files {
		for _, c := range t4 {
			if c.tree != name {
				continue
			}
			p := filepath.Join(root, c.path)
			if c.isDir {
				os.MkdirAll(p, 0o755)
				continue
			}
			os.MkdirAll(filepath.Dir(p), 0o755)
			if _, err := os.Stat(p); err != nil {
				os.WriteFile(p, nil, 0o644)
			}
		}
	}
	return root
}

// TI-1 (CA-7): as 3 arvores da T4, com \r\n e comentario, 28 de 28 contra o git.
// Hoje: Tree nao existe (erro de compilacao); o Matcher da raiz acerta 16.
func TestNestedTI1_CA7_T4ContraGit(t *testing.T) {
	roots := map[string]*Tree{}
	for name := range t4Trees {
		roots[name] = NewTree(t4Build(t, name, false))
	}
	bad := 0
	for _, c := range t4 {
		if got := roots[c.tree].Match(c.path, c.isDir); got != c.want {
			bad++
			t.Errorf("T4 #%d arvore %s Match(%q, dir=%v) = %v, git = %v", c.n, c.tree, c.path, c.isDir, got, c.want)
		}
	}
	if bad > 0 {
		t.Errorf("CA-7: %d de %d divergem do git", bad, len(t4))
	}
}

// CA-7, "sem aninhado, Tree.Match da o resultado de hoje": as tabelas T1, T2 e T3 das fichas
// anteriores, com as regras num .gitignore da raiz, dao pela Tree o mesmo veredito do Matcher.
func TestNestedTI1_RaizSemAninhadoIgualAHoje(t *testing.T) {
	groups := map[string]*Tree{}
	for _, tab := range [][]t1Case{t1, t2, t3} {
		for _, c := range tab {
			key := strings.Join(c.rules, "\n")
			tr, ok := groups[key]
			if !ok {
				dir := t.TempDir()
				if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(key+"\n"), 0o644); err != nil {
					t.Fatal(err)
				}
				tr = NewTree(dir)
				groups[key] = tr
			}
			if got := tr.Match(c.path, c.isDir); got != c.want {
				t.Errorf("#%d %q Match(%q, dir=%v) = %v, want %v", c.n, c.rules, c.path, c.isDir, got, c.want)
			}
		}
	}
}

// TI-3 (CA-18): cada .gitignore e lido uma vez. Depois da primeira pergunta, apagar o arquivo nao
// muda a resposta, e criar um .gitignore numa pasta ja consultada tambem nao.
func TestNestedTI3_CA18_LidoUmaVez(t *testing.T) {
	dir := t.TempDir()
	put := func(rel, body string) {
		t.Helper()
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put(".gitignore", "*.log\n")
	put("sub/.gitignore", "!keep.log\n")
	tr := NewTree(dir)
	if tr.Match("sub/keep.log", false) {
		t.Fatalf("antes de apagar: sub/keep.log deveria ser reincluido por sub/.gitignore")
	}
	if err := os.Remove(filepath.Join(dir, "sub", ".gitignore")); err != nil {
		t.Fatal(err)
	}
	if tr.Match("sub/keep.log", false) {
		t.Errorf("depois de apagar sub/.gitignore: Match = true, a resposta tinha de continuar false (arquivo lido de novo)")
	}
	if !tr.Match("sub/other.log", false) {
		t.Errorf("sub/other.log = false, a regra *.log da raiz tinha de valer")
	}

	// pasta consultada antes de ganhar um .gitignore: continua sem regra
	if tr.Match("late/x.tmp", false) {
		t.Fatalf("late/x.tmp ignorado sem regra nenhuma")
	}
	put("late/.gitignore", "*.tmp\n")
	if tr.Match("late/x.tmp", false) {
		t.Errorf("late/.gitignore criado depois da primeira pergunta passou a valer (arquivo lido de novo)")
	}
}

// NewTree nao le nada, e pasta sem .gitignore, arquivo ilegivel ou pasta com esse nome contam como
// "sem regra", sem erro nem panico.
func TestNestedTree_SemRegraSemErro(t *testing.T) {
	dir := t.TempDir()
	tr := NewTree(filepath.Join(dir, "nao-existe"))
	if tr.Match("a/b.txt", false) {
		t.Errorf("raiz inexistente: Match = true")
	}
	os.MkdirAll(filepath.Join(dir, "p", ".gitignore"), 0o755)
	os.MkdirAll(filepath.Join(dir, "q"), 0o755)
	os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("/gen/\n"), 0o644)
	tr = NewTree(dir)
	for _, p := range []string{"p/a.txt", "q/a.txt"} {
		if tr.Match(p, false) {
			t.Errorf("Match(%q) = true, esperado false (sem regra)", p)
		}
	}
	if !tr.Match("gen/a.txt", false) {
		t.Errorf("Match(gen/a.txt) = false, a regra da raiz tinha de valer")
	}
}

// TI-4 (CA-18): Match nao aloca mais com 60 regras por arquivo do que com 1, em 4 niveis.
//
// O que isto protege: AllocsPerRun conta alocacoes no heap, e um slice de tamanho variavel que o
// compilador deixa na pilha nao aparece na conta. A partir do Go 1.25, make() de tamanho variavel
// com backing store de ate 32 bytes vai para a pilha. Por isso o caminho abaixo tem 18 segmentos
// (buffer por segmento passa de 32 bytes) e mais de 100 bytes (buffer por byte tambem): um make()
// por regra, dimensionado pelo caminho, vai para o heap e e pego no Go 1.22 e no 1.26. Medido com
// 4 mutacoes sobre o prototipo (um make() por regra, de len(buf) ou de len(p), escapando para um
// global ou nao): as 4 falham no Go 1.22.12 e no 1.26.10 com este caminho. Com um caminho de 4
// segmentos, a de len(buf) sem escapar passava no 1.26 (a ficha 1 teve um teste que so protegia
// antes do 1.25 e nao dizia). Nao pega custo constante extra (o prototipo aloca 65 neste caminho
// nas duas versoes, com 1 ou com 60 regras): so o que
// cresce com as regras. Compara 1 com 60, em vez de fixar um numero, porque o total muda com a
// versao do Go.
func TestNestedTI4_CA18_AlocacoesNaoCrescemComRegras(t *testing.T) {
	levels := []string{"alpha-nivel-um-com-nome-bem-comprido", "beta-nivel-dois-com-nome-bem-comprido", "gama-nivel-tres-com-nome-bem-comprido", "delta-nivel-quatro-com-nome-bem-comprido"}
	p := strings.Join(levels, "/") + "/a/b/c/d/e/f/g/h/i/j/k/l/m/n/arquivo.go"
	if len(p) < 100 || strings.Count(p, "/")+1 < 17 {
		t.Fatalf("caminho curto demais (%d bytes) para o teste valer no Go 1.25+", len(p))
	}
	allocs := func(n int) float64 {
		dir := t.TempDir()
		cur := dir
		for _, l := range levels {
			cur = filepath.Join(cur, l)
			if err := os.MkdirAll(cur, 0o755); err != nil {
				t.Fatal(err)
			}
			var b strings.Builder
			for i := 0; i < n; i++ {
				fmt.Fprintf(&b, "d%d/**\n", i)
			}
			b.WriteString("*.log\n")
			if err := os.WriteFile(filepath.Join(cur, ".gitignore"), []byte(b.String()), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		tr := NewTree(dir)
		tr.Match(p, false) // le os 4 arquivos; as medidas seguintes so perguntam
		return testing.AllocsPerRun(100, func() { tr.Match(p, false) })
	}
	one, many := allocs(1), allocs(60)
	t.Logf("alocacoes por Match: %v com 1 regra por arquivo, %v com 60", one, many)
	if many != one {
		t.Errorf("alocacoes por Match = %v com 60 regras por arquivo, %v com 1", many, one)
	}
}

// TI-5 (CA-3, CA-17): caminhando as arvores da T4 com arquivos, pulando pasta ignorada como o
// buildIndex faz, MatchEntry (so o ultimo nivel) da o mesmo que Match (todos os niveis) em cada item.
func TestNestedTI5_MatchEntryIgualMatchNaCaminhada(t *testing.T) {
	for name := range t4Trees {
		root := t4Build(t, name, true)
		tr := NewTree(root)
		seen := 0
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if p == root {
				return nil
			}
			rel, _ := filepath.Rel(root, p)
			rel = filepath.ToSlash(rel)
			seen++
			full, entry := tr.Match(rel, d.IsDir()), tr.MatchEntry(rel, d.IsDir())
			if full != entry {
				t.Errorf("arvore %s: %q (dir=%v): Match = %v, MatchEntry = %v", name, rel, d.IsDir(), full, entry)
			}
			if d.IsDir() && full {
				return fs.SkipDir
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if seen < 3 {
			t.Errorf("arvore %s: a caminhada viu so %d itens", name, seen)
		}
	}
}
