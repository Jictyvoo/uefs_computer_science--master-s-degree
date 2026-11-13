package screening

import (
	"encoding/csv"
	"io"
	"strconv"
)

func (ledger Ledger) WriteChoices(writer io.Writer, articles []Article) error {
	byRow := make(map[int]Record, len(ledger.Records))
	for _, record := range ledger.Records {
		byRow[record.Row] = record
	}
	rows := [][]string{{
		"row", "parsifal_id", "doi", "url", "title", "authors", "year", "venue", "publisher", "volume", "pages",
		"document_type", "language", "author_keywords", "keywords", "abstract",
		"status", "exclusion_criterion", "justification",
	}}
	for _, article := range articles {
		record := byRow[article.Row]
		final := record.Final()
		rows = append(rows, []string{
			strconv.Itoa(article.Row), record.ParsifalID, article.DOI, article.URL, article.Title, article.Authors,
			article.Year, article.Venue, article.Publisher, article.Volume, article.Pages,
			article.DocumentType, article.Language, article.AuthorKeywords, article.Keywords, article.Abstract,
			string(final.Status), ledger.Criteria.Label(final.Criterion), record.Comment,
		})
	}
	return flush(csv.NewWriter(writer), rows)
}
