package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"strconv"
	"strings"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/swebok"
)

var ErrMissingColumn = errors.New("csv lacks an expected column")

const sourceHeuristic = "heuristica"

type source struct {
	name    string
	byRow   map[int]swebok.Categorization
	aligned []swebok.Categorization
}

func (application app) compare(_ context.Context, args []string) error {
	flags := flag.NewFlagSet("compare", flag.ContinueOnError)
	sheet := flags.String("xlsx", "", "consensus spreadsheet")
	out := flags.String("out", "", "workspace created by prepare")
	runs := flags.String("runs", "", "comma separated reviewer names collected before")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}
	if *sheet == "" || *out == "" {
		return fmt.Errorf("compare needs -xlsx and -out: %w", ErrMissingFlags)
	}
	studies, err := application.readStudies(*sheet)
	if err != nil {
		return err
	}
	dir := workspace(*out)
	partner := source{name: "planilha", byRow: map[int]swebok.Categorization{}}
	for _, current := range studies {
		partner.byRow[current.dossier.Row] = current.partner
	}
	sources := []source{partner}
	heuristic, err := application.readSource(dir.csvPath(sourceHeuristic), sourceHeuristic, "heuristica_1", "heuristica_2")
	if err != nil {
		return err
	}
	sources = append(sources, heuristic)
	for name := range strings.SplitSeq(*runs, ",") {
		if name = strings.TrimSpace(name); name == "" {
			continue
		}
		run, readErr := application.readSource(dir.csvPath(name), name, "ka_principal", "ka_secundaria")
		if readErr != nil {
			return readErr
		}
		sources = append(sources, run)
	}
	for index := range sources {
		for _, current := range studies {
			sources[index].aligned = append(sources[index].aligned, sources[index].byRow[current.dossier.Row])
		}
	}
	return errors.Join(
		writeCSV(dir.csvPath("comparacao"), application.comparisonRows(studies, sources)),
		application.writeAgreements(dir, sources),
	)
}

func (application app) readSource(path, name, principal, secondary string) (source, error) {
	table, err := readTable(path, principal, secondary)
	if err != nil {
		return source{}, fmt.Errorf("read source: %w", err)
	}
	loaded := source{name: name, byRow: map[int]swebok.Categorization{}}
	for _, row := range table {
		categorization, catErr := application.categorization(row.values[0], row.values[1])
		if catErr != nil {
			return source{}, catErr
		}
		loaded.byRow[row.number] = categorization
	}
	return loaded, nil
}

func (application app) comparisonRows(studies []study, sources []source) [][]string {
	header := []string{"row", "title", "doi"}
	for _, current := range sources {
		header = append(header, current.name+"_principal", current.name+"_secundaria")
	}
	header = append(header, "principal_unanime")
	rows := [][]string{header}
	for index, current := range studies {
		row := []string{strconv.Itoa(current.dossier.Row), current.dossier.Title, current.dossier.DOI}
		isUnanimous := true
		for _, from := range sources {
			categorization := from.aligned[index]
			row = append(row, application.label(categorization.Principal), application.label(categorization.Secondary))
			isUnanimous = isUnanimous && categorization.Principal == sources[0].aligned[index].Principal
		}
		rows = append(rows, append(row, strconv.FormatBool(isUnanimous)))
	}
	return rows
}

func (application app) label(number int) string {
	for _, area := range application.catalog.Areas() {
		if area.Number == number {
			return area.Label()
		}
	}
	return ""
}

func (application app) writeAgreements(dir workspace, sources []source) error {
	rows := [][]string{{"referencia", "candidato", "comparados", "mesma_principal", "principal_em_ka_referencia", "kappa"}}
	for referenceIndex, reference := range sources {
		for _, candidate := range sources[referenceIndex+1:] {
			agreement := swebok.Agree(reference.aligned, candidate.aligned)
			rows = append(rows, []string{
				reference.name, candidate.name, strconv.Itoa(agreement.Compared),
				strconv.Itoa(agreement.SamePrincipal), strconv.Itoa(agreement.WithinAreas),
				fmt.Sprintf("%.3f", agreement.Kappa),
			})
			if err := application.printf("%s x %s: %d/%d same principal, %d within reference areas, kappa %.3f\n",
				reference.name, candidate.name, agreement.SamePrincipal, agreement.Compared,
				agreement.WithinAreas, agreement.Kappa); err != nil {
				return err
			}
		}
	}
	return writeCSV(dir.csvPath("concordancia"), rows)
}
