package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strconv"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/swebok"
)

const (
	observationOutsideSE = "N\u00e3o \u00e9 da Engenharia de software"
	observationNoAnswer  = "Sem resposta v\u00e1lida do revisor"
)

func answerHeader() []string {
	return []string{"row", "title", "doi", "ka_principal", "ka_secundaria", "observacao", "confianca", "justificativa"}
}

func (application app) collect(_ context.Context, args []string) error {
	flags := flag.NewFlagSet("collect", flag.ContinueOnError)
	sheet := flags.String("xlsx", "", "consensus spreadsheet")
	out := flags.String("out", "", "workspace created by prepare")
	name := flags.String("name", "", "reviewer name used by run or review")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}
	if *sheet == "" || *out == "" || *name == "" {
		return fmt.Errorf("collect needs -xlsx, -out and -name: %w", ErrMissingFlags)
	}
	if err := checkName(*name); err != nil {
		return err
	}
	studies, err := application.readStudies(*sheet)
	if err != nil {
		return err
	}
	dir := workspace(*out)
	rows := [][]string{answerHeader()}
	invalid := 0
	for _, current := range studies {
		row := []string{strconv.Itoa(current.dossier.Row), current.dossier.Title, current.dossier.DOI}
		verdict, isValid := application.answer(dir.answerPath(*name, current.dossier.Row))
		if !isValid {
			invalid++
			rows = append(rows, append(row, "", "", observationNoAnswer, "", ""))
			continue
		}
		rows = append(rows, append(row, verdictColumns(verdict)...))
	}
	if err = writeCSV(dir.csvPath(*name), rows); err != nil {
		return err
	}
	return application.printf("%s: %d answers, %d missing or invalid\n", *name, len(studies)-invalid, invalid)
}

func (application app) answer(path string) (swebok.Verdict, bool) {
	content, err := os.ReadFile(path)
	if err != nil {
		return swebok.Verdict{}, false
	}
	verdict, err := application.catalog.ParseVerdict(string(content))
	return verdict, err == nil
}

func verdictColumns(verdict swebok.Verdict) []string {
	observation, principal, secondary := "", "", ""
	if !verdict.IsSoftwareEngineering {
		observation = observationOutsideSE
	}
	if verdict.Principal.Number != 0 {
		principal = verdict.Principal.Label()
	}
	if verdict.Secondary.Number != 0 {
		secondary = verdict.Secondary.Label()
	}
	return []string{principal, secondary, observation, string(verdict.Confidence), verdict.Justification}
}
