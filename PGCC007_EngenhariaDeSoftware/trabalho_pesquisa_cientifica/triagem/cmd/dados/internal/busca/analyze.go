package busca

import (
	"cmp"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/table"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/textkey"
)

type tally struct {
	key    string
	counts []int
	total  int
}

type baseStat struct {
	entries int
	withDOI int
	dois    map[string]struct{}
	titles  map[string]struct{}
}

type doiUse struct {
	bases   map[string]struct{}
	entries int
}

func Analyze(root string) ([]table.Output, error) {
	source, err := table.Read(filepath.Join(root, Stage, "normalizado", "busca.csv"))
	if err != nil {
		return nil, fmt.Errorf("read search table: %w", err)
	}
	if err = source.Require(normalizedHeader()...); err != nil {
		return nil, fmt.Errorf("check search table: %w", err)
	}
	bases := distinct(source.Records, "base")
	years := tallies(source.Records, "ano", "sem ano", bases)
	slices.SortFunc(years, func(left, right tally) int { return cmp.Compare(left.key, right.key) })
	kinds := tallies(source.Records, "tipo", "sem tipo", bases)
	slices.SortFunc(kinds, func(left, right tally) int {
		return cmp.Or(cmp.Compare(right.total, left.total), cmp.Compare(left.key, right.key))
	})
	dir := filepath.Join(root, Stage, "analises")
	return []table.Output{
		{Path: filepath.Join(dir, "por_base.csv"), Rows: perBase(source.Records, bases)},
		{Path: filepath.Join(dir, "por_ano.csv"), Rows: render("ano", bases, years)},
		{Path: filepath.Join(dir, "tipos_documento.csv"), Rows: render("tipo", bases, kinds)},
		{Path: filepath.Join(dir, "doi_em_varias_bases.csv"), Rows: sharedDOIs(source.Records)},
	}, nil
}

func distinct(records []table.Record, column string) []string {
	seen := map[string]struct{}{}
	for _, record := range records {
		seen[record[column]] = struct{}{}
	}
	return slices.Sorted(maps.Keys(seen))
}

func tallies(records []table.Record, column, empty string, bases []string) []tally {
	byKey := map[string]*tally{}
	for _, record := range records {
		key := cmp.Or(record[column], empty)
		entry, isKnown := byKey[key]
		if !isKnown {
			entry = &tally{key: key, counts: make([]int, len(bases))}
			byKey[key] = entry
		}
		position, _ := slices.BinarySearch(bases, record["base"])
		entry.counts[position]++
		entry.total++
	}
	result := make([]tally, 0, len(byKey))
	for _, entry := range byKey {
		result = append(result, *entry)
	}
	return result
}

func render(header string, bases []string, tallies []tally) [][]string {
	rows := [][]string{append(append([]string{header}, bases...), table.TotalColumn)}
	for _, entry := range tallies {
		row := []string{entry.key}
		for _, count := range entry.counts {
			row = append(row, strconv.Itoa(count))
		}
		rows = append(rows, append(row, strconv.Itoa(entry.total)))
	}
	return rows
}

func newStat() *baseStat {
	return &baseStat{dois: map[string]struct{}{}, titles: map[string]struct{}{}}
}

func (stat *baseStat) add(record table.Record) {
	stat.entries++
	if record["doi"] != "" {
		stat.withDOI++
		stat.dois[record["doi"]] = struct{}{}
	}
	stat.titles[textkey.Compact(record["titulo"])] = struct{}{}
}

func (stat *baseStat) row(label string) []string {
	return []string{
		label,
		strconv.Itoa(stat.entries),
		strconv.Itoa(stat.withDOI),
		strconv.Itoa(stat.entries - stat.withDOI),
		strconv.Itoa(len(stat.dois)),
		strconv.Itoa(len(stat.titles)),
	}
}

func perBase(records []table.Record, bases []string) [][]string {
	stats := map[string]*baseStat{table.TotalRow: newStat()}
	for _, base := range bases {
		stats[base] = newStat()
	}
	for _, record := range records {
		stats[record["base"]].add(record)
		stats[table.TotalRow].add(record)
	}
	rows := [][]string{{"base", "entradas", "com_doi", "sem_doi", "doi_unicos", "titulos_unicos"}}
	for _, base := range append(slices.Clone(bases), table.TotalRow) {
		rows = append(rows, stats[base].row(base))
	}
	return rows
}

func sharedDOIs(records []table.Record) [][]string {
	uses := map[string]*doiUse{}
	for _, record := range records {
		if record["doi"] == "" {
			continue
		}
		use, isKnown := uses[record["doi"]]
		if !isKnown {
			use = &doiUse{bases: map[string]struct{}{}}
			uses[record["doi"]] = use
		}
		use.bases[record["base"]] = struct{}{}
		use.entries++
	}
	dois := slices.DeleteFunc(slices.Sorted(maps.Keys(uses)), func(doi string) bool {
		return len(uses[doi].bases) < 2
	})
	slices.SortStableFunc(dois, func(left, right string) int {
		return cmp.Compare(len(uses[right].bases), len(uses[left].bases))
	})
	rows := [][]string{{"doi", "bases", "lista_bases", "entradas"}}
	for _, doi := range dois {
		use := uses[doi]
		rows = append(rows, []string{
			doi,
			strconv.Itoa(len(use.bases)),
			strings.Join(slices.Sorted(maps.Keys(use.bases)), ";"),
			strconv.Itoa(use.entries),
		})
	}
	return rows
}
