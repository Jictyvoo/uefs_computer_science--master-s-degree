package main

import (
	"cmp"
	"errors"
	"fmt"
	"strings"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/spreadsheet"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/swebok"
)

var ErrNoStudies = errors.New("spreadsheet has no studies")

type study struct {
	dossier     swebok.Dossier
	partner     swebok.Categorization
	observation string
	fields      map[string]string
}

func (application app) readStudies(path string) (studies []study, err error) {
	var workbook *spreadsheet.Workbook
	if workbook, err = spreadsheet.Open(path); err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, workbook.Close()) }()

	for record, readErr := range workbook.Records() {
		if readErr != nil {
			return nil, readErr
		}
		if record.Fields["title"] == "" {
			continue
		}
		found, parseErr := application.toStudy(record)
		if parseErr != nil {
			return nil, parseErr
		}
		studies = append(studies, found)
	}
	if len(studies) == 0 {
		return nil, ErrNoStudies
	}
	return studies, nil
}

func (application app) toStudy(record spreadsheet.Record) (study, error) {
	partner, err := application.categorization(
		record.FieldWithPrefix("categoria swebok v4 (ka principal"),
		record.FieldWithPrefix("categoria swebok v4 (ka secund"),
	)
	if err != nil {
		return study{}, fmt.Errorf("read categorization: %w", err)
	}
	return study{
		dossier: swebok.Dossier{
			Row:      record.Row,
			Title:    strings.Join(strings.Fields(record.Fields["title"]), " "),
			Year:     record.Fields["year"],
			Venue:    record.Fields["journal"],
			DOI:      record.Fields["doi"],
			Keywords: cmp.Or(record.Fields["author_keywords"], record.Fields["keywords"]),
			Abstract: record.Fields["abstract"],
		},
		partner:     partner,
		observation: record.FieldWithPrefix("observa"),
		fields:      record.Fields,
	}, nil
}

func (application app) categorization(principal, secondary string) (swebok.Categorization, error) {
	principalNumber, err := application.areaNumber(principal)
	if err != nil {
		return swebok.Categorization{}, err
	}
	secondaryNumber, err := application.areaNumber(secondary)
	if err != nil {
		return swebok.Categorization{}, err
	}
	return swebok.Categorization{Principal: principalNumber, Secondary: secondaryNumber}, nil
}

func (application app) areaNumber(label string) (int, error) {
	if label == "" {
		return 0, nil
	}
	area, err := application.catalog.Lookup(label)
	if err != nil {
		return 0, err
	}
	return area.Number, nil
}

func readStatuses(path string) (map[int]pdfStatus, error) {
	table, err := readTable(path, "pdf")
	if err != nil {
		return nil, fmt.Errorf("read pdf status: %w", err)
	}
	statuses := make(map[int]pdfStatus, len(table))
	for _, row := range table {
		statuses[row.number] = pdfStatus(row.values[0])
	}
	return statuses, nil
}

func (application app) readOpinions(path string) (map[int]opinion, error) {
	table, err := readTable(path, "ka_principal", "ka_secundaria", "observacao")
	if err != nil {
		return nil, fmt.Errorf("read opinions: %w", err)
	}
	opinions := make(map[int]opinion, len(table))
	for _, row := range table {
		area, catErr := application.categorization(row.values[0], row.values[1])
		if catErr != nil {
			return nil, catErr
		}
		opinions[row.number] = opinion{area: area, observation: row.values[2]}
	}
	return opinions, nil
}

func articleColumns() []string {
	return []string{
		"bibtex_key", "title", "author", "journal", "year", "source", "pages", "volume",
		"abstract", "document_type", "doi", "url", "affiliation", "author_keywords", "keywords",
		"publisher", "issn", "language", "note", "selection_criteria", "created_at",
		"updated_at", "created_by", "updated_by", "status", "comments",
	}
}
