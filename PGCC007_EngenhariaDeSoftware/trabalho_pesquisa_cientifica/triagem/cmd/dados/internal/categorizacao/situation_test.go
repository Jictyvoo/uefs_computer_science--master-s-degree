package categorizacao

import (
	"slices"
	"testing"
)

func TestKnownStatuses(t *testing.T) {
	t.Parallel()

	known := knownStatuses()
	pending := pendingStatuses()
	if got := known[len(known)-len(pending):]; !slices.Equal(got, pending) {
		t.Fatalf("knownStatuses() tail = %q, want the pending statuses %q", got, pending)
	}
	if unique := slices.Compact(slices.Sorted(slices.Values(known))); len(unique) != len(known) {
		t.Fatalf("knownStatuses() = %q, want no repeated status", known)
	}
}

func TestConcordanceCounts(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		articles      []fixtureArticle
		wantSame      int
		wantDifferent int
	}{
		{"fixture", fixtureArticles(), 1, 1},
		{"no articles", nil, 0, 0},
		{
			"second pair other than the reference",
			[]fixtureArticle{{id: "1", secondPair: "Aid\u00ea, Matheus e Thiago", secondMatch: "Sim"}},
			0, 0,
		},
		{
			"second match is empty",
			[]fixtureArticle{{id: "1", secondPair: "Jaime e Lucas"}},
			0, 0,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			same, different := concordanceCounts(loadFixture(t, testCase.articles))
			if same != testCase.wantSame || different != testCase.wantDifferent {
				t.Fatalf("concordanceCounts() = %d, %d, want %d, %d",
					same, different, testCase.wantSame, testCase.wantDifferent)
			}
		})
	}
}

func TestIndicators(t *testing.T) {
	t.Parallel()

	header := []string{
		"total_artigos", "com_ka_principal", "pct_com_ka_principal", "sem_ka_principal",
		"pendencias_abertas", "concordancia_entre_duplas",
	}
	testCases := []struct {
		name     string
		articles []fixtureArticle
		want     [][]string
	}{
		{"fixture", fixtureArticles(), [][]string{header, {"7", "5", "0.7142857143", "2", "2", "0.5"}}},
		{"no articles", nil, [][]string{header, {"0", "0", "0", "0", "0", "0"}}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := indicators(loadFixture(t, testCase.articles))
			if !slices.EqualFunc(got, testCase.want, slices.Equal) {
				t.Fatalf("indicators() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestConcordance(t *testing.T) {
	t.Parallel()

	header := []string{"jaime_e_lucas_x_dupla_da_faixa", "artigos", "pct_comparado"}
	testCases := []struct {
		name     string
		articles []fixtureArticle
		want     [][]string
	}{
		{"fixture", fixtureArticles(), [][]string{
			header,
			{"Mesma KA principal", "1", "0.5"},
			{"KA principal diferente", "1", "0.5"},
			{"Total comparado", "2", "1"},
		}},
		{"no articles", nil, [][]string{
			header,
			{"Mesma KA principal", "0", "0"},
			{"KA principal diferente", "0", "0"},
			{"Total comparado", "0", "0"},
		}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := concordance(loadFixture(t, testCase.articles))
			if !slices.EqualFunc(got, testCase.want, slices.Equal) {
				t.Fatalf("concordance() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestStatuses(t *testing.T) {
	t.Parallel()

	header := []string{"situacao", "artigos", "pct_da_base"}
	testCases := []struct {
		name     string
		articles []fixtureArticle
		want     [][]string
	}{
		{"fixture", fixtureArticles(), [][]string{
			header,
			{"Consenso da dupla", "2", "0.2857142857"},
			{"Concord\u00e2ncia direta", "1", "0.1428571429"},
			{"Classificado pela dupla", "1", "0.1428571429"},
			{"Classificado pela dupla 07 (s\u00f3 accepted)", "0", "0"},
			{"Classificado pela dupla 07 (fora da faixa)", "0", "0"},
			{"PENDENTE - sem consenso", "1", "0.1428571429"},
			{"N\u00e3o classificado", "0", "0"},
			{"Fora da planilha da dupla (n\u00e3o accepted)", "0", "0"},
			{"Sem dados na planilha da dupla", "1", "0.1428571429"},
			{"Situa\u00e7\u00e3o nova", "1", "0.1428571429"},
			{"Total", "7", "1"},
		}},
		{"empty status is shown", []fixtureArticle{{id: "1"}}, [][]string{
			header,
			{"Consenso da dupla", "0", "0"},
			{"Concord\u00e2ncia direta", "0", "0"},
			{"Classificado pela dupla", "0", "0"},
			{"Classificado pela dupla 07 (s\u00f3 accepted)", "0", "0"},
			{"Classificado pela dupla 07 (fora da faixa)", "0", "0"},
			{"PENDENTE - sem consenso", "0", "0"},
			{"N\u00e3o classificado", "0", "0"},
			{"Fora da planilha da dupla (n\u00e3o accepted)", "0", "0"},
			{"Sem dados na planilha da dupla", "0", "0"},
			{"(vazio)", "1", "1"},
			{"Total", "1", "1"},
		}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := statuses(loadFixture(t, testCase.articles))
			if !slices.EqualFunc(got, testCase.want, slices.Equal) {
				t.Fatalf("statuses() = %q, want %q", got, testCase.want)
			}
		})
	}
}
