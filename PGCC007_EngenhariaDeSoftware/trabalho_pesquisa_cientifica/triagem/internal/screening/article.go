package screening

import (
	"errors"
	"strconv"
	"strings"
)

var ErrInvalidRange = errors.New("invalid row range")

type Article struct {
	Row                int
	Title              string
	Authors            string
	Venue              string
	Year               string
	Source             string
	Pages              string
	Volume             string
	Abstract           string
	DocumentType       string
	DOI                string
	URL                string
	AuthorKeywords     string
	Keywords           string
	Publisher          string
	Language           string
	Status             string
	ExclusionCriterion string
}

func (article Article) PageCount() int {
	first, last, isRange := strings.Cut(strings.ReplaceAll(article.Pages, "--", "-"), "-")
	if !isRange {
		return 0
	}
	start, startErr := strconv.Atoi(strings.TrimSpace(first))
	end, endErr := strconv.Atoi(strings.TrimSpace(last))
	if startErr != nil || endErr != nil || end < start {
		return 0
	}
	return end - start + 1
}

type RowRange struct {
	First int `json:"first"`
	Last  int `json:"last"`
}

func (rows RowRange) Validate() error {
	if rows.First < 2 || rows.Last < rows.First {
		return ErrInvalidRange
	}
	return nil
}

func (rows RowRange) Contains(row int) bool {
	return row >= rows.First && row <= rows.Last
}
