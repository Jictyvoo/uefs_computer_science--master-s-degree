package categorizacao

import "testing"

func TestEvolutionTables(t *testing.T) {
	t.Parallel()

	outputs, err := Analyze(writeCategorization(t, fixtureRows(fixtureArticles())))
	if err != nil {
		t.Fatalf("Analyze() = %v", err)
	}
	counts := outputRows(outputs, "evolucao_ka_ano.csv")
	shares := outputRows(outputs, "evolucao_participacao.csv")
	checks := []struct {
		name string
		rows [][]string
		key  string
		want []string
	}{
		{"header", counts, "ka", []string{"ka", "2018", "2019", "2020", "total"}},
		{"requirements", counts, "01 - Software Requirements", []string{"01 - Software Requirements", "2", "0", "0", "2"}},
		{"testing", counts, "05 - Software Testing", []string{"05 - Software Testing", "0", "1", "0", "1"}},
		{"out of scope", counts, OutOfScope, []string{OutOfScope, "0", "1", "0", "1"}},
		{"with area", counts, "Total com KA principal", []string{"Total com KA principal", "2", "2", "0", "4"}},
		{"all", counts, "Total de artigos no ano (com e sem KA)", []string{"Total de artigos no ano (com e sem KA)", "2", "3", "1", "6"}},
		{
			"share of year", counts, "% do ano com KA principal",
			[]string{"% do ano com KA principal", "1", "0.6666666667", "0", "0.6666666667"},
		},
		{"share requirements", shares, "01 - Software Requirements", []string{"01 - Software Requirements", "1", "0", "0"}},
		{"share testing", shares, "05 - Software Testing", []string{"05 - Software Testing", "0", "0.5", "0"}},
		{"share total", shares, "Total", []string{"Total", "1", "1", "0"}},
	}
	for _, check := range checks {
		t.Run(check.name, func(t *testing.T) {
			t.Parallel()
			got := rowByKey(check.rows, check.key)
			if len(got) != len(check.want) {
				t.Fatalf("row %q = %q, want %q", check.key, got, check.want)
			}
			for position := range got {
				if got[position] != check.want[position] {
					t.Fatalf("row %q = %q, want %q", check.key, got, check.want)
				}
			}
		})
	}
}
