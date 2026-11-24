package categorizacao

import (
	"strconv"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/table"
)

func evolutionCounts(areas []string, articles []article) [][]string {
	board := newGrid(areas, articles)
	rows := [][]string{append(board.yearHeader("ka"), table.TotalColumn)}
	for _, area := range board.rowAreas {
		row, total := []string{area}, 0
		for _, year := range board.years {
			row = append(row, strconv.Itoa(board.counts[area][year]))
			total += board.counts[area][year]
		}
		rows = append(rows, append(row, strconv.Itoa(total)))
	}
	withRow, allRow, shareRow := []string{"Total com KA principal"}, []string{"Total de artigos no ano (com e sem KA)"},
		[]string{"% do ano com KA principal"}
	withTotal, allTotal := 0, 0
	for _, year := range board.years {
		withRow = append(withRow, strconv.Itoa(board.withArea[year]))
		allRow = append(allRow, strconv.Itoa(board.all[year]))
		shareRow = append(shareRow, table.Ratio(board.withArea[year], board.all[year]))
		withTotal += board.withArea[year]
		allTotal += board.all[year]
	}
	return append(rows,
		append(withRow, strconv.Itoa(withTotal)),
		append(allRow, strconv.Itoa(allTotal)),
		append(shareRow, table.Ratio(withTotal, allTotal)),
	)
}

func evolutionShares(areas []string, articles []article) [][]string {
	board := newGrid(areas, articles)
	rows := [][]string{board.yearHeader("ka")}
	sums := make([]float64, len(board.years))
	for _, area := range board.rowAreas {
		row := []string{area}
		for position, year := range board.years {
			share := board.share(area, year)
			sums[position] += share
			row = append(row, table.Float(share))
		}
		rows = append(rows, row)
	}
	total := []string{table.TotalRow}
	for _, sum := range sums {
		total = append(total, table.Float(sum))
	}
	return append(rows, total)
}
