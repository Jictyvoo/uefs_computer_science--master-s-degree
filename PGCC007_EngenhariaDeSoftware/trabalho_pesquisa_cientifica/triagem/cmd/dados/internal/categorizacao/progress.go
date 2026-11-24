package categorizacao

import (
	"strconv"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/duplas"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/table"
)

func thematic(areas []string, articles []article) [][]string {
	principal, secondary := areaCounts(articles)
	base, secondaryTotal := 0, 0
	for _, area := range areas {
		base += principal[area]
		secondaryTotal += secondary[area]
	}
	rows := [][]string{{"ka", "ka_principal", "ka_secundaria", "pct_entre_as_18_kas"}}
	for _, area := range areas {
		rows = append(rows, []string{
			area,
			strconv.Itoa(principal[area]),
			strconv.Itoa(secondary[area]),
			table.Ratio(principal[area], base),
		})
	}
	return append(rows,
		[]string{OutOfScope, strconv.Itoa(principal[OutOfScope]), strconv.Itoa(secondary[OutOfScope]), ""},
		[]string{
			"Total com KA principal (inclui fora do escopo)",
			strconv.Itoa(countWhere(articles, hasArea)),
			strconv.Itoa(secondaryTotal),
			table.Ratio(base, base),
		},
	)
}

func pairProgress(articles []article) [][]string {
	const noPairLabel = "Nenhuma (ID sem dupla)"
	rows := [][]string{{"dupla", "artigos_na_faixa", "com_ka_principal", "sem_ka_principal", "pct_concluido"}}
	progress := func(label string, number int) {
		total, with := pairTally(articles, number)
		rows = append(rows, []string{
			label, strconv.Itoa(total), strconv.Itoa(with), strconv.Itoa(total - with), table.Ratio(with, total),
		})
	}
	for _, pair := range duplas.All() {
		progress(pair.Name, pair.Number)
	}
	if total, _ := pairTally(articles, 0); total > 0 {
		progress(noPairLabel, 0)
	}
	with := countWhere(articles, hasArea)
	return append(rows, []string{
		table.TotalRow,
		strconv.Itoa(len(articles)),
		strconv.Itoa(with),
		strconv.Itoa(len(articles) - with),
		table.Ratio(with, len(articles)),
	})
}
