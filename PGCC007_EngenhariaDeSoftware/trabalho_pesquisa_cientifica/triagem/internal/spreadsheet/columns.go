package spreadsheet

import (
	"strings"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/textkey"
)

func toArticle(row decodedRow, headers map[string]string) screening.Article {
	byHeader := make(map[string]string, len(row.values))
	for column, value := range row.values {
		byHeader[headers[column]] = strings.TrimSpace(value)
	}
	return screening.Article{
		Row:                row.number,
		Title:              byHeader["title"],
		Authors:            byHeader["author"],
		Venue:              byHeader["journal"],
		Year:               byHeader["year"],
		Source:             byHeader["source"],
		Pages:              byHeader["pages"],
		Volume:             byHeader["volume"],
		Abstract:           byHeader["abstract"],
		DocumentType:       byHeader["document_type"],
		DOI:                byHeader["doi"],
		URL:                byHeader["url"],
		AuthorKeywords:     byHeader["author_keywords"],
		Keywords:           byHeader["keywords"],
		Publisher:          byHeader["publisher"],
		Language:           byHeader["language"],
		Status:             byHeader["status"],
		ExclusionCriterion: byHeader["criterio de exclusao"],
	}
}

func normalizeHeaders(row decodedRow) map[string]string {
	headers := make(map[string]string, len(row.values))
	for column, header := range row.values {
		headers[column] = textkey.Fold(header)
	}
	return headers
}
