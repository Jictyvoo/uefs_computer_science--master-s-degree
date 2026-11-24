package categorizacao

import (
	"slices"
	"strconv"
)

type grid struct {
	years    []int
	rowAreas []string
	counts   map[string]map[int]int
	withArea map[int]int
	all      map[int]int
}

func newGrid(areas []string, articles []article) grid {
	board := grid{
		rowAreas: append(slices.Clone(areas), OutOfScope),
		counts:   map[string]map[int]int{},
		withArea: map[int]int{},
		all:      map[int]int{},
	}
	for _, area := range board.rowAreas {
		board.counts[area] = map[int]int{}
	}
	for _, entry := range articles {
		if entry.year == 0 {
			continue
		}
		board.all[entry.year]++
		if entry.area == "" {
			continue
		}
		board.withArea[entry.year]++
		if perYear, isRow := board.counts[entry.area]; isRow {
			perYear[entry.year]++
		}
	}
	for year := range board.all {
		board.years = append(board.years, year)
	}
	slices.Sort(board.years)
	if len(board.years) > 0 {
		first, last := board.years[0], board.years[len(board.years)-1]
		board.years = board.years[:0]
		for year := first; year <= last; year++ {
			board.years = append(board.years, year)
		}
	}
	return board
}

func fraction(part, whole int) float64 {
	if whole == 0 {
		return 0
	}
	return float64(part) / float64(whole)
}

func (board grid) share(area string, year int) float64 {
	return fraction(board.counts[area][year], board.withArea[year])
}

func (board grid) yearHeader(first string) []string {
	header := []string{first}
	for _, year := range board.years {
		header = append(header, strconv.Itoa(year))
	}
	return header
}

func (board grid) sumOver(area string, from, to int) int {
	sum := 0
	for year := from; year <= to; year++ {
		sum += board.counts[area][year]
	}
	return sum
}

func (board grid) sumWithArea(from, to int) int {
	sum := 0
	for year := from; year <= to; year++ {
		sum += board.withArea[year]
	}
	return sum
}
