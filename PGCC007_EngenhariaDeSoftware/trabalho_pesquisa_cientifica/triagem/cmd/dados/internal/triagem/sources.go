package triagem

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/duplas"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/table"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/textkey"
)

const Stage = "01-triagem"

var (
	ErrBadRow       = errors.New("row is not a number")
	ErrBadStatus    = errors.New("status is neither Accepted nor Rejected")
	ErrDuplicateRow = errors.New("row decided twice")
)

func decisionColumns() []string {
	return []string{
		"row", "title", "doi", "status", "exclusion_criterion", "justification", "original_status", "original_criterion",
	}
}

type decision struct {
	row   int
	cells []string
}

func sourceDir(root string) string {
	return filepath.Join(root, Stage, "fontes")
}

func readOptional(path string) (table.Table, error) {
	source, err := table.Read(path)
	if errors.Is(err, fs.ErrNotExist) {
		return table.Table{}, nil
	}
	return source, err
}

func parsifalIDs(dir string, pair duplas.Pair) (map[string]string, error) {
	ids := map[string]string{}
	for _, suffix := range []string{"_envio_parsifal", "_previa_parsifal", "_consenso_envio_parsifal"} {
		report, err := readOptional(filepath.Join(dir, pair.Slug+suffix+".csv"))
		if err != nil {
			return nil, fmt.Errorf("read report: %w", err)
		}
		for _, record := range report.Records {
			key := textkey.Compact(record["title"])
			known, isKnown := ids[key]
			if isKnown && known != record["article_id"] {
				ids[key] = ""
				continue
			}
			ids[key] = record["article_id"]
		}
	}
	return ids, nil
}

func decisions(dir string, pair duplas.Pair) ([]decision, error) {
	ids, err := parsifalIDs(dir, pair)
	if err != nil {
		return nil, err
	}
	var result []decision
	seen := map[int]struct{}{}
	for _, suffix := range []string{"", "_consenso"} {
		source, readErr := readOptional(filepath.Join(dir, pair.Slug+suffix+".csv"))
		if readErr != nil {
			return nil, fmt.Errorf("read decisions: %w", readErr)
		}
		if suffix == "" || len(source.Header) > 0 {
			if err = source.Require(decisionColumns()...); err != nil {
				return nil, fmt.Errorf("check decisions: %w", err)
			}
		}
		for _, record := range source.Records {
			entry, entryErr := newDecision(pair, record, ids)
			if entryErr != nil {
				return nil, entryErr
			}
			if _, isRepeated := seen[entry.row]; isRepeated {
				return nil, fmt.Errorf("row %d of %s: %w", entry.row, pair.Slug, ErrDuplicateRow)
			}
			seen[entry.row] = struct{}{}
			result = append(result, entry)
		}
	}
	slices.SortFunc(result, func(left, right decision) int { return cmp.Compare(left.row, right.row) })
	return result, nil
}

func newDecision(pair duplas.Pair, record table.Record, ids map[string]string) (decision, error) {
	row, err := strconv.Atoi(strings.TrimSpace(record["row"]))
	if err != nil {
		return decision{}, fmt.Errorf("pair %s: %w", pair.Slug, ErrBadRow)
	}
	if record["status"] != "Accepted" && record["status"] != "Rejected" {
		return decision{}, fmt.Errorf("row %d of %s: %w", row, pair.Slug, ErrBadStatus)
	}
	title := textkey.Spaces(record["title"])
	parsifalID := cmp.Or(record["parsifal_id"], ids[textkey.Compact(title)])
	return decision{row: row, cells: []string{
		pair.Name,
		strconv.Itoa(row),
		parsifalID,
		textkey.DOI(record["doi"]),
		title,
		record["status"],
		record["exclusion_criterion"],
		strings.TrimSpace(record["justification"]),
		record["original_status"],
		record["original_criterion"],
	}}, nil
}
