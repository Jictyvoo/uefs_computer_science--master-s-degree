package spreadsheet

import (
	"iter"
	"strings"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/textkey"
)

type Record struct {
	Row    int
	Fields map[string]string
}

func (record Record) FieldWithPrefix(prefix string) string {
	for header, value := range record.Fields {
		if strings.HasPrefix(header, textkey.Fold(prefix)) {
			return value
		}
	}
	return ""
}

func (workbook *Workbook) Records() iter.Seq2[Record, error] {
	return func(yield func(Record, error) bool) {
		part, err := workbook.open("xl/worksheets/sheet1.xml")
		if err != nil {
			yield(Record{}, err)
			return
		}
		defer func() { _ = part.Close() }()

		var headers map[string]string
		for row, rowErr := range workbook.decodeRows(part) {
			if rowErr != nil {
				yield(Record{}, rowErr)
				return
			}
			if row.number == 1 {
				headers = normalizeHeaders(row)
				continue
			}
			fields := make(map[string]string, len(row.values))
			for column, value := range row.values {
				fields[headers[column]] = strings.TrimSpace(value)
			}
			if !yield(Record{Row: row.number, Fields: fields}, nil) {
				return
			}
		}
	}
}
