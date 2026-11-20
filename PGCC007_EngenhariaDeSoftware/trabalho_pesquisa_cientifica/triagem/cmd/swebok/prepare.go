package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/fulltext"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/swebok"
)

var ErrMissingFlags = errors.New("missing required flags")

type pdfStatus string

const (
	pdfFound   pdfStatus = "sim"
	pdfMissing pdfStatus = "nao"
	pdfBroken  pdfStatus = "erro"
	pdfOther   pdfStatus = "divergente"
)

type preparation struct {
	library   fulltext.Library
	extractor fulltext.Extractor
	dir       workspace
	excerpt   int
	hints     int
}

func (application app) prepare(ctx context.Context, args []string) error {
	const (
		defaultExcerpt = 6000
		defaultHints   = 5
	)
	flags := flag.NewFlagSet("prepare", flag.ContinueOnError)
	sheet := flags.String("xlsx", "", "consensus spreadsheet")
	pdfs := flags.String("pdfs", "", "directory with downloaded pdfs")
	out := flags.String("out", "", "output workspace")
	command := flags.String("pdftotext", "pdftotext", "pdf to text command")
	excerpt := flags.Int("excerpt", defaultExcerpt, "characters of full text copied into the form")
	hints := flags.Int("hints", defaultHints, "knowledge areas listed as keyword hints")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}
	if *sheet == "" || *pdfs == "" || *out == "" {
		return fmt.Errorf("prepare needs -xlsx, -pdfs and -out: %w", ErrMissingFlags)
	}
	studies, err := application.readStudies(*sheet)
	if err != nil {
		return err
	}
	library, err := fulltext.Index(*pdfs)
	if err != nil {
		return err
	}
	absOut, err := filepath.Abs(*out)
	if err != nil {
		return fmt.Errorf("resolve output: %w", err)
	}
	dir := workspace(absOut)
	for _, sub := range []string{filepath.Dir(dir.textPath(0)), dir.formDir()} {
		if err = os.MkdirAll(sub, 0o750); err != nil {
			return fmt.Errorf("create workspace: %w", err)
		}
	}
	plan := preparation{library, fulltext.NewExtractor(*command), dir, *excerpt, *hints}
	return application.prepareAll(ctx, plan, studies)
}

func (application app) prepareAll(ctx context.Context, plan preparation, studies []study) error {
	const heuristicColumns = 3
	rows := [][]string{{
		"row", "title", "doi", "pdf", "heuristica_1", "pontos_1", "heuristica_2", "pontos_2",
		"heuristica_3", "pontos_3",
	}}
	counts := map[pdfStatus]int{}
	for _, current := range studies {
		dossier, status, err := application.prepareStudy(ctx, plan, current.dossier)
		if err != nil {
			return err
		}
		counts[status]++
		row := []string{strconv.Itoa(dossier.Row), dossier.Title, dossier.DOI, string(status)}
		for position := range heuristicColumns {
			label, points := "", ""
			if position < len(dossier.Hints) {
				label = dossier.Hints[position].Area.Label()
				points = fmt.Sprintf("%.1f", dossier.Hints[position].Points)
			}
			row = append(row, label, points)
		}
		rows = append(rows, row)
	}
	if err := writeCSV(plan.dir.csvPath("heuristica"), rows); err != nil {
		return err
	}
	return application.printf("%d studies: %d with pdf text, %d without pdf, %d unreadable pdf, %d pdf of another study\n",
		len(studies), counts[pdfFound], counts[pdfMissing], counts[pdfBroken], counts[pdfOther])
}

func (application app) prepareStudy(
	ctx context.Context, plan preparation, dossier swebok.Dossier,
) (swebok.Dossier, pdfStatus, error) {
	status, body := pdfMissing, ""
	if path, isFound := plan.library.Find(dossier.DOI, dossier.Title); isFound {
		text, err := plan.extractor.Text(ctx, path, plan.dir.textPath(dossier.Row))
		status = pdfBroken
		if err == nil && !fulltext.MentionsTitle(text, dossier.Title) {
			status = pdfOther
		}
		if status != pdfOther && err == nil {
			status, body = pdfFound, fulltext.WithoutReferences(text)
			dossier.Excerpt = fulltext.Excerpt(body, plan.excerpt)
			dossier.FullTextPath = plan.dir.textPath(dossier.Row)
		}
	}
	scores := application.catalog.Score(swebok.Document{
		Title: dossier.Title, Keywords: dossier.Keywords, Abstract: dossier.Abstract, Body: body,
	})
	dossier.Hints = scores[:min(plan.hints, len(scores))]
	var form bytes.Buffer
	if err := application.catalog.RenderForm(&form, dossier); err != nil {
		return swebok.Dossier{}, "", err
	}
	if err := os.WriteFile(plan.dir.formPath(dossier.Row), form.Bytes(), 0o600); err != nil {
		return swebok.Dossier{}, "", fmt.Errorf("write form: %w", err)
	}
	return dossier, status, nil
}
