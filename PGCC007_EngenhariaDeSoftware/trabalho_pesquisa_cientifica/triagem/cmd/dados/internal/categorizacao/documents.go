package categorizacao

import (
	"maps"
	"slices"
	"strconv"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/table"
)

func documentGroups() map[string]string {
	const (
		journal    = "Artigo de peri\u00f3dico"
		conference = "Trabalho de confer\u00eancia"
		review     = "Revis\u00e3o / survey"
		chapter    = "Cap\u00edtulo de livro"
	)
	groups := map[string]string{"Conference paper": conference}
	for _, name := range []string{
		"Article", "Original Article", "Regular Paper", "Research", "Original Research", "Regular Contribution",
		"Special Section Paper", "Special Issue Paper", "Theme Section Paper", "Regular Article", "Research Paper",
		"Special Issue Article", "General",
	} {
		groups[name] = journal
	}
	for _, name := range []string{"Review", "Review Paper", "Review Article", "Overview Paper", "Survey"} {
		groups[name] = review
	}
	for _, name := range []string{"Book chapter", "Chapter"} {
		groups[name] = chapter
	}
	return groups
}

func documentTypes(articles []article) [][]string {
	const (
		others  = "Outros (anais, editorial, errata, retratado e tipos novos)"
		missing = "N\u00e3o informado (em branco)"
	)
	groups := documentGroups()
	counts := map[string]int{}
	for _, entry := range articles {
		switch group := groups[entry.docType]; {
		case entry.docType == "":
			counts[missing]++
		case group == "":
			counts[others]++
		default:
			counts[group]++
		}
	}
	rows := [][]string{{"grupo", "artigos"}}
	for _, group := range []string{
		"Artigo de peri\u00f3dico", "Trabalho de confer\u00eancia", "Revis\u00e3o / survey", "Cap\u00edtulo de livro", others, missing,
	} {
		rows = append(rows, []string{group, strconv.Itoa(counts[group])})
	}
	return append(rows, []string{table.TotalRow, strconv.Itoa(len(articles))})
}

func publicationYears(articles []article) [][]string {
	counts := map[int]int{}
	for _, entry := range articles {
		counts[entry.year]++
	}
	rows := [][]string{{"ano", "artigos"}}
	for _, year := range slices.Sorted(maps.Keys(counts)) {
		if year > 0 {
			rows = append(rows, []string{strconv.Itoa(year), strconv.Itoa(counts[year])})
		}
	}
	if counts[0] > 0 {
		rows = append(rows, []string{"sem ano", strconv.Itoa(counts[0])})
	}
	return append(rows, []string{table.TotalRow, strconv.Itoa(len(articles))})
}
