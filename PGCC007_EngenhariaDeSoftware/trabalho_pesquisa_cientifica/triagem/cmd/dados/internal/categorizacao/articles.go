package categorizacao

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/table"
)

type article struct {
	id          int
	pair        int
	year        int
	docType     string
	area        string
	secondary   string
	status      string
	secondPair  string
	secondMatch string
}

func loadArticles(root string) ([]article, error) {
	source, err := table.Read(filepath.Join(root, Stage, "normalizado", "categorizacao.csv"))
	if err != nil {
		return nil, fmt.Errorf("read categorization table: %w", err)
	}
	if err = source.Require(normalizedHeader()...); err != nil {
		return nil, fmt.Errorf("check categorization table: %w", err)
	}
	articles := make([]article, 0, len(source.Records))
	for _, record := range source.Records {
		id, idErr := optionalInt(record["id"])
		pair, pairErr := optionalInt(record["dupla_numero"])
		year, yearErr := optionalInt(record["ano"])
		if idErr != nil || pairErr != nil || yearErr != nil {
			return nil, fmt.Errorf("article %s: %w", record["id"], ErrBadNumber)
		}
		articles = append(articles, article{
			id:          id,
			pair:        pair,
			year:        year,
			docType:     record["tipo_documento"],
			area:        record["ka_principal"],
			secondary:   record["ka_secundaria"],
			status:      record["situacao"],
			secondPair:  record["segunda_dupla"],
			secondMatch: record["segunda_bate"],
		})
	}
	return articles, nil
}

func optionalInt(text string) (int, error) {
	if strings.TrimSpace(text) == "" {
		return 0, nil
	}
	return strconv.Atoi(strings.TrimSpace(text))
}

func countWhere(articles []article, keep func(article) bool) int {
	count := 0
	for _, entry := range articles {
		if keep(entry) {
			count++
		}
	}
	return count
}

func hasArea(entry article) bool {
	return entry.area != ""
}
