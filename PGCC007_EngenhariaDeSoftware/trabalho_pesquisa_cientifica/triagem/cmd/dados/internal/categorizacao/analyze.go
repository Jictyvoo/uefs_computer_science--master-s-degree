package categorizacao

import (
	"fmt"
	"path/filepath"
	"strconv"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/duplas"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/table"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/swebok"
)

func Analyze(root string) ([]table.Output, error) {
	catalog, err := swebok.Load()
	if err != nil {
		return nil, fmt.Errorf("load catalog: %w", err)
	}
	articles, err := loadArticles(root)
	if err != nil {
		return nil, err
	}
	areas := make([]string, 0, len(catalog.Areas()))
	for _, area := range catalog.Areas() {
		areas = append(areas, area.Label())
	}
	dir := filepath.Join(root, Stage, "analises")
	files := []struct {
		name string
		rows [][]string
	}{
		{"resumo_ka.csv", areaSummary(areas, articles)},
		{"resumo_duplas.csv", pairSummary(articles)},
		{"analise_1_indicadores.csv", indicators(articles)},
		{"analise_2_tematica.csv", thematic(areas, articles)},
		{"analise_3_duplas.csv", pairProgress(articles)},
		{"analise_4_tipologia.csv", documentTypes(articles)},
		{"analise_4_anos.csv", publicationYears(articles)},
		{"analise_5_concordancia.csv", concordance(articles)},
		{"analise_6_situacao.csv", statuses(articles)},
		{"evolucao_ka_ano.csv", evolutionCounts(areas, articles)},
		{"evolucao_participacao.csv", evolutionShares(areas, articles)},
		{"evolucao_tendencia.csv", evolutionTrends(areas, articles)},
	}
	outputs := make([]table.Output, 0, len(files))
	for _, file := range files {
		outputs = append(outputs, table.Output{Path: filepath.Join(dir, file.name), Rows: file.rows})
	}
	return outputs, nil
}

func areaCounts(articles []article) (principal, secondary map[string]int) {
	principal, secondary = map[string]int{}, map[string]int{}
	for _, entry := range articles {
		if entry.area != "" {
			principal[entry.area]++
		}
		if entry.secondary != "" {
			secondary[entry.secondary]++
		}
	}
	return principal, secondary
}

func areaSummary(areas []string, articles []article) [][]string {
	principal, secondary := areaCounts(articles)
	rows := [][]string{{"ka", "artigos_ka_principal", "artigos_ka_secundaria", table.TotalColumn}}
	for _, area := range areas {
		rows = append(rows, []string{
			area,
			strconv.Itoa(principal[area]),
			strconv.Itoa(secondary[area]),
			strconv.Itoa(principal[area] + secondary[area]),
		})
	}
	without := len(articles) - countWhere(articles, hasArea)
	return append(rows,
		[]string{OutOfScope, strconv.Itoa(principal[OutOfScope]), "", strconv.Itoa(principal[OutOfScope])},
		[]string{"Sem KA principal (pendente / n\u00e3o classificado / sem dados)", strconv.Itoa(without), "", strconv.Itoa(without)},
		[]string{"Total de artigos", strconv.Itoa(len(articles)), "", ""},
	)
}

func pairTally(articles []article, number int) (total, with int) {
	inPair := func(entry article) bool { return entry.pair == number }
	total = countWhere(articles, inPair)
	with = countWhere(articles, func(entry article) bool { return inPair(entry) && hasArea(entry) })
	return total, with
}

func pairSummary(articles []article) [][]string {
	rows := [][]string{{"dupla", "artigos_na_faixa", "com_ka_principal", "sem_ka_principal"}}
	for _, pair := range duplas.All() {
		total, with := pairTally(articles, pair.Number)
		rows = append(rows, []string{pair.Name, strconv.Itoa(total), strconv.Itoa(with), strconv.Itoa(total - with)})
	}
	return rows
}
