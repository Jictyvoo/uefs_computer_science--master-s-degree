package categorizacao

import (
	"cmp"
	"maps"
	"slices"
	"strconv"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/table"
)

func pendingStatuses() []string {
	return []string{
		"PENDENTE - sem consenso",
		"N\u00e3o classificado",
		"Fora da planilha da dupla (n\u00e3o accepted)",
		"Sem dados na planilha da dupla",
	}
}

func knownStatuses() []string {
	return append([]string{
		"Consenso da dupla",
		"Concord\u00e2ncia direta",
		"Classificado pela dupla",
		"Classificado pela dupla 07 (s\u00f3 accepted)",
		"Classificado pela dupla 07 (fora da faixa)",
	}, pendingStatuses()...)
}

func concordanceCounts(articles []article) (same, different int) {
	const jaimeLucas = "Jaime e Lucas"
	byPair := func(match string) func(article) bool {
		return func(entry article) bool { return entry.secondPair == jaimeLucas && entry.secondMatch == match }
	}
	return countWhere(articles, byPair("Sim")), countWhere(articles, byPair("N\u00e3o"))
}

func indicators(articles []article) [][]string {
	with := countWhere(articles, hasArea)
	pending := countWhere(articles, func(entry article) bool {
		return slices.Contains(pendingStatuses(), entry.status)
	})
	same, different := concordanceCounts(articles)
	return [][]string{
		{
			"total_artigos", "com_ka_principal", "pct_com_ka_principal", "sem_ka_principal",
			"pendencias_abertas", "concordancia_entre_duplas",
		},
		{
			strconv.Itoa(len(articles)),
			strconv.Itoa(with),
			table.Ratio(with, len(articles)),
			strconv.Itoa(len(articles) - with),
			strconv.Itoa(pending),
			table.Ratio(same, same+different),
		},
	}
}

func concordance(articles []article) [][]string {
	same, different := concordanceCounts(articles)
	compared := same + different
	return [][]string{
		{"jaime_e_lucas_x_dupla_da_faixa", "artigos", "pct_comparado"},
		{"Mesma KA principal", strconv.Itoa(same), table.Ratio(same, compared)},
		{"KA principal diferente", strconv.Itoa(different), table.Ratio(different, compared)},
		{"Total comparado", strconv.Itoa(compared), table.Ratio(compared, compared)},
	}
}

func statuses(articles []article) [][]string {
	known := knownStatuses()
	counts := map[string]int{}
	for _, entry := range articles {
		counts[entry.status]++
	}
	extra := slices.DeleteFunc(slices.Sorted(maps.Keys(counts)), func(status string) bool {
		return slices.Contains(known, status)
	})
	rows := [][]string{{"situacao", "artigos", "pct_da_base"}}
	for _, status := range append(known, extra...) {
		rows = append(rows, []string{
			cmp.Or(status, "(vazio)"), strconv.Itoa(counts[status]), table.Ratio(counts[status], len(articles)),
		})
	}
	return append(rows, []string{table.TotalRow, strconv.Itoa(len(articles)), table.Ratio(len(articles), len(articles))})
}
