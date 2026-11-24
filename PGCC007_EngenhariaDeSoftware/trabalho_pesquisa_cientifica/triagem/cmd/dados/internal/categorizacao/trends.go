package categorizacao

import (
	"fmt"
	"strconv"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/stats"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/table"
)

const (
	trendFirst = 2015
	trendLast  = 2025
)

func evolutionTrends(areas []string, articles []article) [][]string {
	board := newGrid(areas, articles)
	rows := [][]string{{
		"ka",
		fmt.Sprintf("artigos_%d_%d", trendFirst, trendLast),
		"pct_2015_2019", "pct_2021_2025", "variacao_pp", "inclinacao_pp_ano", "p_regressao",
		"s_mann_kendall", "p_mann_kendall", "ano_pico", "tendencia",
	}}
	for _, area := range board.rowAreas {
		rows = append(rows, trendRow(board, area))
	}
	return rows
}

func trendRow(board grid, area string) []string {
	const (
		earlyLast    = 2019
		lateFirst    = 2021
		percentScale = 100
	)
	var years, shares []float64
	peakYear, peakCount := 0, -1
	for year := trendFirst; year <= trendLast; year++ {
		years = append(years, float64(year))
		shares = append(shares, board.share(area, year))
		if board.counts[area][year] > peakCount {
			peakYear, peakCount = year, board.counts[area][year]
		}
	}
	window := board.sumOver(area, trendFirst, trendLast)
	early := fraction(board.sumOver(area, trendFirst, earlyLast), board.sumWithArea(trendFirst, earlyLast))
	late := fraction(board.sumOver(area, lateFirst, trendLast), board.sumWithArea(lateFirst, trendLast))
	slope := stats.Slope(years, shares) * percentScale
	regression := stats.RegressionP(years, shares)
	kendall := stats.KendallP(shares)
	peak := "\u2014"
	if window > 0 {
		peak = strconv.Itoa(peakYear)
	}
	return []string{
		area,
		strconv.Itoa(window),
		table.Float(early),
		table.Float(late),
		table.Float((late - early) * percentScale),
		table.Float(slope),
		table.Float(regression),
		strconv.Itoa(stats.KendallS(shares)),
		table.Float(kendall),
		peak,
		classify(window, slope, regression, kendall),
	}
}

func classify(window int, slope, regression, kendall float64) string {
	const (
		minimumArticles = 10
		significance    = 0.05
	)
	direction := "queda"
	if slope > 0 {
		direction = "alta"
	}
	switch {
	case window < minimumArticles:
		return "Poucos artigos"
	case regression < significance && kendall < significance && slope > 0:
		return "\u25b2 Crescente"
	case regression < significance && kendall < significance:
		return "\u25bc Decrescente"
	case regression < significance || kendall < significance:
		return "Ind\u00edcio de " + direction + " (s\u00f3 1 teste)"
	}
	return "Est\u00e1vel"
}
