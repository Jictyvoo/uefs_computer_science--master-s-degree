package categorizacao

import (
	"slices"
	"testing"
)

func TestThematic(t *testing.T) {
	t.Parallel()

	const total = "Total com KA principal (inclui fora do escopo)"
	areas := fixtureAreas(t)
	testCases := []struct {
		name     string
		articles []fixtureArticle
		key      string
		want     []string
	}{
		{"header", fixtureArticles(), "ka", []string{"ka", "ka_principal", "ka_secundaria", "pct_entre_as_18_kas"}},
		{"share", fixtureArticles(), "01 - Software Requirements", []string{"01 - Software Requirements", "2", "1", "0.5"}},
		{"secondary only", fixtureArticles(), "16 - Computing Foundations", []string{"16 - Computing Foundations", "0", "1", "0"}},
		{"out of scope", fixtureArticles(), OutOfScope, []string{OutOfScope, "1", "0", ""}},
		{"total", fixtureArticles(), total, []string{total, "5", "2", "1"}},
		{"total without articles", nil, total, []string{total, "0", "0", "0"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := rowByKey(thematic(areas, loadFixture(t, testCase.articles)), testCase.key)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("thematic()[%s] = %q, want %q", testCase.key, got, testCase.want)
			}
		})
	}
}

func TestPairProgress(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		articles []fixtureArticle
		want     [][]string
	}{
		{"fixture", fixtureArticles(), [][]string{
			{"dupla", "artigos_na_faixa", "com_ka_principal", "sem_ka_principal", "pct_concluido"},
			{"Elienaide e Diones", "2", "2", "0", "1"},
			{"Aid\u00ea, Matheus e Thiago", "2", "2", "0", "1"},
			{"Giovanna e Michelle", "2", "1", "1", "0.5"},
			{"Douglas e Thiago", "0", "0", "0", "0"},
			{"Daniel e Jo\u00e3o", "0", "0", "0", "0"},
			{"Eliseu e Jeanderson", "0", "0", "0", "0"},
			{"Jaime e Lucas", "0", "0", "0", "0"},
			{"Nenhuma (ID sem dupla)", "1", "0", "1", "0"},
			{"Total", "7", "5", "2", "0.7142857143"},
		}},
		{"every article has a pair", []fixtureArticle{
			{id: "1", pair: "1", area: "01 - Software Requirements"},
		}, [][]string{
			{"dupla", "artigos_na_faixa", "com_ka_principal", "sem_ka_principal", "pct_concluido"},
			{"Elienaide e Diones", "1", "1", "0", "1"},
			{"Aid\u00ea, Matheus e Thiago", "0", "0", "0", "0"},
			{"Giovanna e Michelle", "0", "0", "0", "0"},
			{"Douglas e Thiago", "0", "0", "0", "0"},
			{"Daniel e Jo\u00e3o", "0", "0", "0", "0"},
			{"Eliseu e Jeanderson", "0", "0", "0", "0"},
			{"Jaime e Lucas", "0", "0", "0", "0"},
			{"Total", "1", "1", "0", "1"},
		}},
		{"no articles", nil, [][]string{
			{"dupla", "artigos_na_faixa", "com_ka_principal", "sem_ka_principal", "pct_concluido"},
			{"Elienaide e Diones", "0", "0", "0", "0"},
			{"Aid\u00ea, Matheus e Thiago", "0", "0", "0", "0"},
			{"Giovanna e Michelle", "0", "0", "0", "0"},
			{"Douglas e Thiago", "0", "0", "0", "0"},
			{"Daniel e Jo\u00e3o", "0", "0", "0", "0"},
			{"Eliseu e Jeanderson", "0", "0", "0", "0"},
			{"Jaime e Lucas", "0", "0", "0", "0"},
			{"Total", "0", "0", "0", "0"},
		}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := pairProgress(loadFixture(t, testCase.articles))
			if !slices.EqualFunc(got, testCase.want, slices.Equal) {
				t.Fatalf("pairProgress() = %q, want %q", got, testCase.want)
			}
		})
	}
}
