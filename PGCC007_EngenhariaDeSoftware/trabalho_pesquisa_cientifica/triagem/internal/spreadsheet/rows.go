package spreadsheet

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"iter"
	"strconv"
	"strings"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening"
)

var (
	ErrMissingRowNumber = errors.New("row without number")
	ErrBadRowNumber     = errors.New("row number outside the sheet limits")
	ErrBadSharedString  = errors.New("shared string index out of range")
)

type sheetRow struct {
	Number int         `xml:"r,attr"`
	Cells  []sheetCell `xml:"c"`
}

type sheetCell struct {
	Ref    string   `xml:"r,attr"`
	Type   string   `xml:"t,attr"`
	Value  string   `xml:"v"`
	Inline richText `xml:"is"`
}

func (workbook *Workbook) Articles(rows screening.RowRange) iter.Seq2[screening.Article, error] {
	return func(yield func(screening.Article, error) bool) {
		part, err := workbook.open("xl/worksheets/sheet1.xml")
		if err != nil {
			yield(screening.Article{}, err)
			return
		}
		defer func() { _ = part.Close() }()

		var headers map[string]string
		for row, rowErr := range workbook.decodeRows(part) {
			if rowErr != nil {
				yield(screening.Article{}, rowErr)
				return
			}
			if row.number == 1 {
				headers = normalizeHeaders(row)
				continue
			}
			if row.number > rows.Last {
				return
			}
			if rows.Contains(row.number) && !yield(toArticle(row, headers), nil) {
				return
			}
		}
	}
}

type decodedRow struct {
	number int
	values map[string]string
}

func (workbook *Workbook) decodeRows(part io.Reader) iter.Seq2[decodedRow, error] {
	return func(yield func(decodedRow, error) bool) {
		decoder := xml.NewDecoder(part)
		for {
			token, err := decoder.Token()
			if errors.Is(err, io.EOF) {
				return
			}
			if err != nil {
				yield(decodedRow{}, fmt.Errorf("read sheet: %w", err))
				return
			}
			start, isStart := token.(xml.StartElement)
			if !isStart || start.Name.Local != "row" {
				continue
			}
			var row sheetRow
			if err = decoder.DecodeElement(&row, &start); err != nil {
				yield(decodedRow{}, fmt.Errorf("decode row: %w", err))
				return
			}
			decoded, err := workbook.decodeRow(row)
			if !yield(decoded, err) || err != nil {
				return
			}
		}
	}
}

func (workbook *Workbook) decodeRow(row sheetRow) (decodedRow, error) {
	if err := checkRowNumber(row.Number); err != nil {
		return decodedRow{}, err
	}
	values := make(map[string]string, len(row.Cells))
	for _, cell := range row.Cells {
		column := strings.TrimRight(cell.Ref, "0123456789")
		switch cell.Type {
		case "s":
			index, err := strconv.Atoi(cell.Value)
			if err != nil || index < 0 || index >= len(workbook.strings) {
				return decodedRow{}, ErrBadSharedString
			}
			values[column] = workbook.strings[index]
		case "inlineStr":
			values[column] = cell.Inline.String()
		default:
			values[column] = cell.Value
		}
	}
	return decodedRow{number: row.Number, values: values}, nil
}

func checkRowNumber(number int) error {
	const maxRows = 1048576
	switch {
	case number == 0:
		return ErrMissingRowNumber
	case number < 0 || number > maxRows:
		return ErrBadRowNumber
	}
	return nil
}
