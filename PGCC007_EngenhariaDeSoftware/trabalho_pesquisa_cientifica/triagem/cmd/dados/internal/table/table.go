package table

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

const (
	TotalRow    = "Total"
	TotalColumn = "total"
)

var (
	ErrNoColumn = errors.New("column not found")
	ErrNoHeader = errors.New("table without header")
)

type Record map[string]string

type Table struct {
	Header  []string
	Records []Record
}

func Read(path string) (Table, error) {
	file, err := os.Open(path)
	if err != nil {
		return Table{}, fmt.Errorf("open table: %w", err)
	}
	defer func() { _ = file.Close() }()
	table, err := Parse(file)
	if err != nil {
		return Table{}, fmt.Errorf("read table: %w", err)
	}
	return table, nil
}

func Parse(reader io.Reader) (Table, error) {
	csvReader := csv.NewReader(reader)
	csvReader.FieldsPerRecord = -1
	rows, err := csvReader.ReadAll()
	if err != nil {
		return Table{}, fmt.Errorf("parse csv: %w", err)
	}
	if len(rows) == 0 {
		return Table{}, ErrNoHeader
	}
	table := Table{Header: rows[0], Records: make([]Record, 0, len(rows)-1)}
	for _, row := range rows[1:] {
		record := make(Record, len(table.Header))
		for position, name := range table.Header {
			if position < len(row) {
				record[name] = row[position]
			}
		}
		table.Records = append(table.Records, record)
	}
	return table, nil
}

func (table Table) Require(names ...string) error {
	var missing []string
	for _, name := range names {
		if !slices.Contains(table.Header, name) {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("%w: %s", ErrNoColumn, strings.Join(missing, ", "))
	}
	return nil
}
