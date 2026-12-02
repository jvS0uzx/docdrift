package gitignore

import (
	"fmt"
	"testing"
)

// O custo de memoria do Match nao pode crescer com o numero de regras com `**`: o buildIndex
// chama Match uma vez por arquivo. Compara 1 regra com 60 em vez de fixar um numero, porque o
// total muda com a versao do Go.
func TestMatchAllocsNaoCrescemComRegras(t *testing.T) {
	allocs := func(n int) float64 {
		m := &Matcher{}
		for i := 0; i < n; i++ {
			m.Add(fmt.Sprintf("d%d/**", i))
		}
		m.Add("*.log")
		return testing.AllocsPerRun(100, func() { m.Match("src/a/b/c/x.go", false) })
	}
	one, many := allocs(1), allocs(60)
	t.Logf("alocacoes por Match: %v com 1 regra, %v com 60", one, many)
	if many > one {
		t.Errorf("alocacoes por Match = %v com 60 regras, %v com 1", many, one)
	}
}

// As regras dividem o mesmo buffer. A primeira deixa a posicao depois de `a` marcada; se ela
// sobrasse para a segunda, `c/**` casaria no meio do caminho. Esperado medido com git check-ignore.
func TestMatchRegraNaoHerdaPosicoesDaAnterior(t *testing.T) {
	rules := []string{"**/a/zzz", "c/**"}
	expect(t, addAll(rules...), rules, []mc{
		{"b/a/c/d", false, false},
		{"c/d", false, true},
	})
}
