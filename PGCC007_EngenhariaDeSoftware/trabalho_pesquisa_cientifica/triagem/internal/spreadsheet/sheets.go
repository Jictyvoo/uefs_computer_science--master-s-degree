package spreadsheet

import (
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"
)

var (
	ErrUnknownSheet   = errors.New("sheet not found")
	ErrBrokenWorkbook = errors.New("broken workbook")
	ErrBadCellRef     = errors.New("cell without a valid reference")
)

type sheetEntry struct {
	Name  string     `xml:"name,attr"`
	Attrs []xml.Attr `xml:",any,attr"`
}

func (entry sheetEntry) relationID() string {
	for _, attr := range entry.Attrs {
		if attr.Name.Local == "id" {
			return attr.Value
		}
	}
	return ""
}

type workbookIndex struct {
	Sheets []sheetEntry `xml:"sheets>sheet"`
}

type relationships struct {
	Items []struct {
		ID     string `xml:"Id,attr"`
		Target string `xml:"Target,attr"`
	} `xml:"Relationship"`
}

func decodePart[Part any](workbook *Workbook, name string) (Part, error) {
	var decoded Part
	reader, err := workbook.open(name)
	if err != nil {
		return decoded, err
	}
	defer func() { _ = reader.Close() }()
	if err = xml.NewDecoder(reader).Decode(&decoded); err != nil && !errors.Is(err, io.EOF) {
		return decoded, fmt.Errorf("decode %s: %w", name, errors.Join(ErrBrokenWorkbook, err))
	}
	return decoded, nil
}

func (workbook *Workbook) SheetNames() ([]string, error) {
	index, err := decodePart[workbookIndex](workbook, "xl/workbook.xml")
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(index.Sheets))
	for _, entry := range index.Sheets {
		names = append(names, entry.Name)
	}
	return names, nil
}

func (workbook *Workbook) sheetPart(name string) (string, error) {
	index, err := decodePart[workbookIndex](workbook, "xl/workbook.xml")
	if err != nil {
		return "", err
	}
	relationID := ""
	for _, entry := range index.Sheets {
		if entry.Name == name {
			relationID = entry.relationID()
			break
		}
	}
	if relationID == "" {
		return "", fmt.Errorf("find sheet: %w", ErrUnknownSheet)
	}
	rels, err := decodePart[relationships](workbook, "xl/_rels/workbook.xml.rels")
	if err != nil {
		return "", err
	}
	for _, item := range rels.Items {
		if item.ID != relationID {
			continue
		}
		if target, isAbsolute := strings.CutPrefix(item.Target, "/"); isAbsolute {
			return target, nil
		}
		return path.Join("xl", item.Target), nil
	}
	return "", fmt.Errorf("resolve sheet: %w", ErrBrokenWorkbook)
}

func (workbook *Workbook) Sheet(name string) (table [][]string, err error) {
	partName, partErr := workbook.sheetPart(name)
	if partErr != nil {
		return nil, partErr
	}
	part, openErr := workbook.open(partName)
	if openErr != nil {
		return nil, openErr
	}
	defer func() { err = errors.Join(err, part.Close()) }()

	for row, rowErr := range workbook.decodeRows(part) {
		if rowErr != nil {
			return nil, rowErr
		}
		cells, cellsErr := orderedCells(row.values)
		if cellsErr != nil {
			return nil, cellsErr
		}
		for len(table) < row.number {
			table = append(table, nil)
		}
		table[row.number-1] = cells
	}
	return table, nil
}

func orderedCells(values map[string]string) ([]string, error) {
	var cells []string
	for column, value := range values {
		index, err := columnIndex(column)
		if err != nil {
			return nil, err
		}
		if index >= len(cells) {
			cells = append(cells, make([]string, index+1-len(cells))...)
		}
		cells[index] = value
	}
	return cells, nil
}

func columnIndex(letters string) (int, error) {
	const maxColumns = 16384
	position := 0
	for _, letter := range letters {
		if letter < 'A' || letter > 'Z' {
			return 0, ErrBadCellRef
		}
		position = position*('Z'-'A'+1) + int(letter-'A') + 1
		if position > maxColumns {
			return 0, ErrBadCellRef
		}
	}
	if position == 0 {
		return 0, ErrBadCellRef
	}
	return position - 1, nil
}
