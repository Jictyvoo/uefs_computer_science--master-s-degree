package audit

import (
	"strings"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/textkey"
)

type DuplicateIndex struct {
	firstRow map[string]int
}

func NewDuplicateIndex() DuplicateIndex {
	return DuplicateIndex{firstRow: make(map[string]int)}
}

func (index DuplicateIndex) Observe(article screening.Article) (earlierRow int) {
	for _, key := range duplicateKeys(article) {
		first, isSeen := index.firstRow[key]
		if !isSeen {
			index.firstRow[key] = article.Row
			continue
		}
		if first != article.Row && earlierRow == 0 {
			earlierRow = first
		}
	}
	return earlierRow
}

func duplicateKeys(article screening.Article) []string {
	var keys []string
	if doi := textkey.DOI(article.DOI); doi != "" {
		keys = append(keys, "doi:"+doi)
	}
	words := strings.Fields(textkey.Words(article.Title))
	const minDistinctiveTitleWords = 4
	if len(words) >= minDistinctiveTitleWords {
		keys = append(keys, "title:"+strings.Join(words, " "))
	}
	return keys
}
