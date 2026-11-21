package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/swebok"
)

var (
	ErrRunCount     = errors.New("consolidate needs exactly two runs")
	ErrSameReviewer = errors.New("own and partner must be different names")
)

type consolidateRequest struct {
	sheet  string
	out    string
	merged consolidation
}

type consolidation struct {
	names    []string
	parties  parties
	statuses map[int]pdfStatus
	first    map[int]opinion
	second   map[int]opinion
}

type line struct {
	study      study
	status     pdfStatus
	first      opinion
	second     opinion
	verdict    decision
	comparison string
}

func splitRuns(runs string) ([]string, error) {
	const runCount = 2
	names := strings.Split(runs, ",")
	if len(names) != runCount {
		return nil, fmt.Errorf("split runs: %w", ErrRunCount)
	}
	for _, name := range names {
		if err := checkName(name); err != nil {
			return nil, err
		}
	}
	return names, nil
}

func parseConsolidate(args []string) (consolidateRequest, error) {
	flags := flag.NewFlagSet("consolidate", flag.ContinueOnError)
	sheet := flags.String("xlsx", "", "consensus spreadsheet")
	out := flags.String("out", "", "workspace created by prepare")
	runs := flags.String("runs", "", "two reviewer names collected before, comma separated")
	own := flags.String("own", "", "display name of the owner of the reviews, as in Joao")
	partner := flags.String("partner", "", "display name of the partner whose answers are compared")
	if err := flags.Parse(args); err != nil {
		return consolidateRequest{}, fmt.Errorf("parse flags: %w", err)
	}
	if *sheet == "" || *out == "" || *runs == "" || *own == "" || *partner == "" {
		return consolidateRequest{}, fmt.Errorf(
			"consolidate needs -xlsx, -out, -runs, -own and -partner: %w", ErrMissingFlags,
		)
	}
	if columnName(*own) == columnName(*partner) {
		return consolidateRequest{}, ErrSameReviewer
	}
	names, err := splitRuns(*runs)
	if err != nil {
		return consolidateRequest{}, err
	}
	merged := consolidation{names: names, parties: parties{own: *own, partner: *partner}}
	return consolidateRequest{sheet: *sheet, out: *out, merged: merged}, nil
}

func (application app) consolidate(_ context.Context, args []string) error {
	request, err := parseConsolidate(args)
	if err != nil {
		return err
	}
	studies, err := application.readStudies(request.sheet)
	if err != nil {
		return err
	}
	dir, merged := workspace(request.out), request.merged
	if merged.statuses, err = readStatuses(dir.csvPath(sourceHeuristic)); err != nil {
		return err
	}
	if merged.first, err = application.readOpinions(dir.csvPath(merged.names[0])); err != nil {
		return err
	}
	if merged.second, err = application.readOpinions(dir.csvPath(merged.names[1])); err != nil {
		return err
	}
	return application.writeConsolidation(dir, studies, merged)
}

func (application app) writeConsolidation(
	dir workspace, studies []study, merged consolidation,
) error {
	rows := [][]string{merged.header()}
	tally := map[string]int{}
	own := make([]swebok.Categorization, 0, len(studies))
	partner := make([]swebok.Categorization, 0, len(studies))
	for _, current := range studies {
		number := current.dossier.Row
		entry := line{
			study: current, status: merged.statuses[number],
			first: merged.first[number], second: merged.second[number],
		}
		entry.verdict = decide(entry.first, entry.second, entry.status)
		entry.comparison = compareWithPartner(merged.parties, entry.verdict, current.partner)
		tally[entry.verdict.status]++
		tally[entry.comparison]++
		own = append(own, entry.verdict.area)
		partner = append(partner, current.partner)
		rows = append(rows, application.lineColumns(entry))
	}
	if err := writeCSV(dir.csvPath("categorizacao"), rows); err != nil {
		return err
	}
	if err := application.printf("%d studies\n", len(studies)); err != nil {
		return err
	}
	for _, key := range slices.Sorted(maps.Keys(tally)) {
		if err := application.printf("%s: %d\n", key, tally[key]); err != nil {
			return err
		}
	}
	agreement := swebok.Agree(partner, own)
	return application.printf("%s x %s: %d/%d same principal, kappa %.3f\n",
		merged.parties.own, merged.parties.partner,
		agreement.SamePrincipal, agreement.Compared, agreement.Kappa)
}

func (merged consolidation) header() []string {
	columns := append([]string{"row"}, articleColumns()...)
	columns = append(columns, "pdf_completo")
	for _, name := range merged.names {
		columns = append(columns, name+"_principal", name+"_secundaria")
	}
	own, partner := columnName(merged.parties.own), columnName(merged.parties.partner)
	return append(columns,
		own+"_decisao", own+"_ka_principal", own+"_ka_secundaria", own+"_motivo",
		partner+"_ka_principal", partner+"_ka_secundaria", partner+"_observacao",
		"comparacao_"+own+"_"+partner,
	)
}

func (application app) lineColumns(entry line) []string {
	row := []string{strconv.Itoa(entry.study.dossier.Row)}
	for _, column := range articleColumns() {
		row = append(row, entry.study.fields[column])
	}
	row = append(row, string(entry.status))
	for _, side := range []opinion{entry.first, entry.second} {
		row = append(row, application.label(side.area.Principal), application.label(side.area.Secondary))
	}
	return append(row,
		entry.verdict.status, application.label(entry.verdict.area.Principal),
		application.label(entry.verdict.area.Secondary), entry.verdict.reason,
		application.label(entry.study.partner.Principal),
		application.label(entry.study.partner.Secondary),
		entry.study.observation, entry.comparison,
	)
}
