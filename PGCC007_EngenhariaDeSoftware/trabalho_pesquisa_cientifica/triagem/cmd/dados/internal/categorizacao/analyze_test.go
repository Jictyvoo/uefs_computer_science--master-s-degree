package categorizacao

import (
	"path/filepath"
	"slices"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/table"
)

func outputRows(outputs []table.Output, name string) [][]string {
	for _, output := range outputs {
		if filepath.Base(output.Path) == name {
			return output.Rows
		}
	}
	return nil
}

func rowByKey(rows [][]string, key string) []string {
	for _, row := range rows {
		if len(row) > 0 && row[0] == key {
			return row
		}
	}
	return nil
}

func TestAnalyzeFiles(t *testing.T) {
	t.Parallel()

	outputs, err := Analyze(writeCategorization(t, fixtureRows(fixtureArticles())))
	if err != nil {
		t.Fatalf("Analyze() = %v", err)
	}
	var got []string
	for _, output := range outputs {
		got = append(got, filepath.Base(output.Path))
	}
	want := []string{
		"resumo_ka.csv", "resumo_duplas.csv", "analise_1_indicadores.csv", "analise_2_tematica.csv",
		"analise_3_duplas.csv", "analise_4_tipologia.csv", "analise_4_anos.csv", "analise_5_concordancia.csv",
		"analise_6_situacao.csv", "evolucao_ka_ano.csv", "evolucao_participacao.csv", "evolucao_tendencia.csv",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("Analyze() files = %q, want %q", got, want)
	}
}

func TestAreaSummary(t *testing.T) {
	t.Parallel()

	const without = "Sem KA principal (pendente / n\u00e3o classificado / sem dados)"
	articles := loadFixture(t, fixtureArticles())
	areas := fixtureAreas(t)
	testCases := []struct {
		name string
		key  string
		want []string
	}{
		{"header", "ka", []string{"ka", "artigos_ka_principal", "artigos_ka_secundaria", "total"}},
		{"requirements", "01 - Software Requirements", []string{"01 - Software Requirements", "2", "1", "3"}},
		{"testing", "05 - Software Testing", []string{"05 - Software Testing", "2", "0", "2"}},
		{"secondary only", "16 - Computing Foundations", []string{"16 - Computing Foundations", "0", "1", "1"}},
		{"out of scope", OutOfScope, []string{OutOfScope, "1", "", "1"}},
		{"without area", without, []string{without, "2", "", "2"}},
		{"total", "Total de artigos", []string{"Total de artigos", "7", "", ""}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := rowByKey(areaSummary(areas, articles), testCase.key); !slices.Equal(got, testCase.want) {
				t.Fatalf("areaSummary()[%s] = %q, want %q", testCase.key, got, testCase.want)
			}
		})
	}
}

func TestPairSummary(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		articles []fixtureArticle
		want     [][]string
	}{
		{"fixture", fixtureArticles(), [][]string{
			{"dupla", "artigos_na_faixa", "com_ka_principal", "sem_ka_principal"},
			{"Elienaide e Diones", "2", "2", "0"},
			{"Aid\u00ea, Matheus e Thiago", "2", "2", "0"},
			{"Giovanna e Michelle", "2", "1", "1"},
			{"Douglas e Thiago", "0", "0", "0"},
			{"Daniel e Jo\u00e3o", "0", "0", "0"},
			{"Eliseu e Jeanderson", "0", "0", "0"},
			{"Jaime e Lucas", "0", "0", "0"},
		}},
		{"no articles", nil, [][]string{
			{"dupla", "artigos_na_faixa", "com_ka_principal", "sem_ka_principal"},
			{"Elienaide e Diones", "0", "0", "0"},
			{"Aid\u00ea, Matheus e Thiago", "0", "0", "0"},
			{"Giovanna e Michelle", "0", "0", "0"},
			{"Douglas e Thiago", "0", "0", "0"},
			{"Daniel e Jo\u00e3o", "0", "0", "0"},
			{"Eliseu e Jeanderson", "0", "0", "0"},
			{"Jaime e Lucas", "0", "0", "0"},
		}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := pairSummary(loadFixture(t, testCase.articles))
			if !slices.EqualFunc(got, testCase.want, slices.Equal) {
				t.Fatalf("pairSummary() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestAnalyzeFailure(t *testing.T) {
	t.Parallel()

	if _, err := Analyze(t.TempDir()); err == nil {
		t.Fatal("Analyze() = nil error, want failure for a missing table")
	}
}
