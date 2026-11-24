package triagem

import (
	"cmp"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strconv"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/duplas"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/table"
)

type pairCount struct {
	rows     int
	accepted int
}

func Analyze(root string) ([]table.Output, error) {
	normalized := filepath.Join(root, Stage, "normalizado")
	screened, err := table.Read(filepath.Join(normalized, "triagem.csv"))
	if err != nil {
		return nil, fmt.Errorf("read screening table: %w", err)
	}
	if err = screened.Require(decisionHeader()...); err != nil {
		return nil, fmt.Errorf("check screening table: %w", err)
	}
	accepted, err := table.Read(filepath.Join(normalized, "aceitos.csv"))
	if err != nil {
		return nil, fmt.Errorf("read accepted table: %w", err)
	}
	if err = accepted.Require(acceptedHeader()...); err != nil {
		return nil, fmt.Errorf("check accepted table: %w", err)
	}
	counts, err := countPairs(screened.Records)
	if err != nil {
		return nil, err
	}
	listed, err := listedPerPair(accepted.Records)
	if err != nil {
		return nil, err
	}
	criteria, err := criteriaPerPair(screened.Records)
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(root, Stage, "analises")
	return []table.Output{
		{Path: filepath.Join(dir, "por_dupla.csv"), Rows: perPairRows(counts)},
		{Path: filepath.Join(dir, "por_criterio.csv"), Rows: criteriaRows(criteria)},
		{Path: filepath.Join(dir, "aceitos_por_dupla.csv"), Rows: listedRows(counts, listed)},
	}, nil
}

func pairNumber(name string) (int, error) {
	pair, err := duplas.Find(name)
	if err != nil {
		return 0, fmt.Errorf("find pair: %w", err)
	}
	return pair.Number, nil
}

func countPairs(records []table.Record) (map[int]pairCount, error) {
	counts := map[int]pairCount{}
	for _, record := range records {
		number, err := pairNumber(record["dupla"])
		if err != nil {
			return nil, err
		}
		entry := counts[number]
		entry.rows++
		if record["status"] == "Accepted" {
			entry.accepted++
		}
		counts[number] = entry
	}
	return counts, nil
}

func listedPerPair(records []table.Record) (map[int]int, error) {
	listed := map[int]int{}
	for _, record := range records {
		number, err := pairNumber(record["dupla"])
		if err != nil {
			return nil, err
		}
		listed[number]++
	}
	return listed, nil
}

func criteriaPerPair(records []table.Record) (map[string]map[int]int, error) {
	criteria := map[string]map[int]int{}
	for _, record := range records {
		if record["status"] != "Rejected" {
			continue
		}
		number, err := pairNumber(record["dupla"])
		if err != nil {
			return nil, err
		}
		criterion := cmp.Or(record["criterio"], "(sem crit\u00e9rio)")
		if criteria[criterion] == nil {
			criteria[criterion] = map[int]int{}
		}
		criteria[criterion][number]++
	}
	return criteria, nil
}

func perPairRows(counts map[int]pairCount) [][]string {
	rows := [][]string{{"dupla", "linhas", "aceitos", "rejeitados", "pct_aceitos"}}
	var sum pairCount
	for _, pair := range duplas.All() {
		entry := counts[pair.Number]
		sum.rows += entry.rows
		sum.accepted += entry.accepted
		rows = append(rows, pairRow(pair.Name, entry))
	}
	return append(rows, pairRow(table.TotalRow, sum))
}

func pairRow(label string, entry pairCount) []string {
	return []string{
		label,
		strconv.Itoa(entry.rows),
		strconv.Itoa(entry.accepted),
		strconv.Itoa(entry.rows - entry.accepted),
		table.Ratio(entry.accepted, entry.rows),
	}
}

func criteriaRows(criteria map[string]map[int]int) [][]string {
	header := []string{"criterio"}
	for _, pair := range duplas.All() {
		header = append(header, pair.Prefix())
	}
	totals := map[string]int{}
	for criterion, perPair := range criteria {
		for _, count := range perPair {
			totals[criterion] += count
		}
	}
	names := slices.SortedFunc(maps.Keys(criteria), func(left, right string) int {
		return cmp.Or(cmp.Compare(totals[right], totals[left]), cmp.Compare(left, right))
	})
	rows := [][]string{append(header, table.TotalColumn)}
	for _, criterion := range names {
		row := []string{criterion}
		for _, pair := range duplas.All() {
			row = append(row, strconv.Itoa(criteria[criterion][pair.Number]))
		}
		rows = append(rows, append(row, strconv.Itoa(totals[criterion])))
	}
	return rows
}

func listedRows(counts map[int]pairCount, listed map[int]int) [][]string {
	rows := [][]string{{"dupla", "aceitos_na_triagem", "aceitos_na_lista"}}
	var screenedSum, listedSum int
	for _, pair := range duplas.All() {
		screenedSum += counts[pair.Number].accepted
		listedSum += listed[pair.Number]
		rows = append(rows, []string{
			pair.Name,
			strconv.Itoa(counts[pair.Number].accepted),
			strconv.Itoa(listed[pair.Number]),
		})
	}
	return append(rows, []string{table.TotalRow, strconv.Itoa(screenedSum), strconv.Itoa(listedSum)})
}
