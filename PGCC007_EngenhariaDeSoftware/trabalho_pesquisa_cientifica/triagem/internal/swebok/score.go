package swebok

import (
	"cmp"
	"slices"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/textkey"
)

type Field string

const (
	FieldTitle    Field = "title"
	FieldKeywords Field = "keywords"
	FieldAbstract Field = "abstract"
	FieldBody     Field = "body"
)

type Document struct {
	Title    string
	Keywords string
	Abstract string
	Body     string
}

type Hit struct {
	Field Field
	Term  string
	Count int
}

type Score struct {
	Area   KA
	Points float64
	Hits   []Hit
}

type fieldText struct {
	field     Field
	text      string
	weight    float64
	maxCounts int
}

func (catalog Catalog) Score(document Document) []Score {
	const (
		titleWeight    = 3
		keywordsWeight = 2
		abstractWeight = 1.5
		bodyWeight     = 0.05
		summaryCap     = 3
		bodyCap        = 40
	)
	fields := []fieldText{
		{FieldTitle, document.Title, titleWeight, summaryCap},
		{FieldKeywords, document.Keywords, keywordsWeight, summaryCap},
		{FieldAbstract, document.Abstract, abstractWeight, summaryCap},
		{FieldBody, document.Body, bodyWeight, bodyCap},
	}
	var scores []Score
	for _, area := range catalog.areas {
		score := Score{Area: area}
		for _, signal := range area.Signals {
			for _, source := range fields {
				matches := signal.matcher.FindAllString(source.text, source.maxCounts)
				if len(matches) == 0 {
					continue
				}
				score.Points += signal.Weight * source.weight * float64(len(matches))
				score.Hits = append(score.Hits, Hit{
					Field: source.field,
					Term:  textkey.Fold(matches[0]),
					Count: len(matches),
				})
			}
		}
		if score.Points > 0 {
			scores = append(scores, score)
		}
	}
	slices.SortStableFunc(scores, func(left, right Score) int {
		return cmp.Compare(right.Points, left.Points)
	})
	return scores
}
