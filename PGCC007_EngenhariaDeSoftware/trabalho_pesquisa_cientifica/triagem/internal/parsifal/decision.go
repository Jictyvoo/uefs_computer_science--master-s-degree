package parsifal

import (
	"cmp"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"
)

var (
	ErrEmptyCSV      = errors.New("csv has no header line")
	ErrMissingColumn = errors.New("csv needs the status column and the id or title column")
	ErrMissingKey    = errors.New("line has neither an article id nor a title")
)

type Format struct {
	Delimiter rune
	ArticleID string
	Title     string
	DOI       string
	Status    string
	Criterion string
	Comment   string
}

type Decision struct {
	Line      int
	ArticleID ArticleID
	Title     string
	DOI       string
	Status    Status
	Criterion string
	Comment   string
	Problem   error
}

type columns struct{ id, title, doi, status, criterion, comment int }

func ReadDecisions(reader io.Reader, format Format) ([]Decision, error) {
	sheet := csv.NewReader(reader)
	sheet.Comma = cmp.Or(format.Delimiter, ',')
	sheet.FieldsPerRecord = -1
	header, err := sheet.Read()
	if errors.Is(err, io.EOF) {
		return nil, ErrEmptyCSV
	}
	if err != nil {
		return nil, fmt.Errorf("read csv header: %w", err)
	}
	layout, err := locate(header, format)
	if err != nil {
		return nil, err
	}
	var decisions []Decision
	for {
		record, readErr := sheet.Read()
		if errors.Is(readErr, io.EOF) {
			return decisions, nil
		}
		if readErr != nil {
			return nil, fmt.Errorf("read csv line: %w", readErr)
		}
		if strings.TrimSpace(strings.Join(record, "")) == "" {
			continue
		}
		line, _ := sheet.FieldPos(0)
		decisions = append(decisions, layout.decision(line, record))
	}
}

func locate(header []string, format Format) (columns, error) {
	positions := make(map[string]int, len(header))
	for index, name := range header {
		positions[fold(name)] = index
	}
	column := func(name string) int {
		if index, isPresent := positions[fold(name)]; isPresent && name != "" {
			return index
		}
		return -1
	}
	layout := columns{
		column(format.ArticleID), column(format.Title), column(format.DOI),
		column(format.Status), column(format.Criterion), column(format.Comment),
	}
	if layout.status < 0 || layout.id < 0 && layout.title < 0 {
		return columns{}, ErrMissingColumn
	}
	return layout, nil
}

func (layout columns) decision(line int, record []string) Decision {
	cell := func(index int) string {
		if index < 0 || index >= len(record) {
			return ""
		}
		return strings.TrimSpace(record[index])
	}
	parsed := Decision{
		Line: line, ArticleID: ArticleID(cell(layout.id)), Title: cell(layout.title), DOI: cell(layout.doi),
		Criterion: cell(layout.criterion), Comment: cell(layout.comment),
	}
	parsed.Status, parsed.Problem = ParseStatus(cell(layout.status))
	if parsed.ArticleID == "" && parsed.Title == "" {
		parsed.Problem = ErrMissingKey
	}
	return parsed
}
