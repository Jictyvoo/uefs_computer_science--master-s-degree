package main

import (
	"errors"
	"flag"
	"fmt"
	"strconv"
	"strings"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/decisionstore"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening"
)

const roleChoices = "initial | revision | rule | proposal | validation | consensus"

var (
	ErrNothingPending     = errors.New("every row in range already has a decision")
	ErrMissingConfidence  = errors.New("initial, revision, rule and proposal verdicts need a confidence")
	ErrUnexpectedArgument = errors.New("unexpected positional argument")
)

func parseFlags(flags *flag.FlagSet, args []string) error {
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("parse %s flags: %w", flags.Name(), err)
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("parse %s flags: %w", flags.Name(), ErrUnexpectedArgument)
	}
	return nil
}

func (application app) pendingRows() ([]int, error) {
	return application.rowsWhere(func(record screening.Record) bool { return !record.Individual().IsEmpty() })
}

func (application app) rowsWhere(isDecided func(screening.Record) bool) ([]int, error) {
	records, err := application.store.All()
	if err != nil {
		return nil, err
	}
	decided := make(map[int]bool, len(records))
	for _, record := range records {
		decided[record.Row] = isDecided(record)
	}
	var rows []int
	for row := application.config.Rows.First; row <= application.config.Rows.Last; row++ {
		if !decided[row] {
			rows = append(rows, row)
		}
	}
	return rows, nil
}

func (application app) pending(args []string) error {
	if err := parseFlags(flag.NewFlagSet("pending", flag.ContinueOnError), args); err != nil {
		return err
	}
	rows, err := application.pendingRows()
	if err != nil {
		return err
	}
	var output strings.Builder
	for _, row := range rows {
		output.WriteString(strconv.Itoa(row) + "\n")
	}
	return application.say("%s", output.String())
}

func (application app) show(args []string) error {
	flags := flag.NewFlagSet("show", flag.ContinueOnError)
	row := flags.Int("row", 0, "spreadsheet row; defaults to the next pending one")
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	if *row == 0 {
		rows, err := application.pendingRows()
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return ErrNothingPending
		}
		*row = rows[0]
	}
	article, err := application.article(*row)
	if err != nil {
		return err
	}
	return screening.RenderForm(application.stdout, screening.FormInput{
		Article:  article,
		Criteria: application.config.Criteria,
	})
}

func (application app) saveVerdict(row int, role screening.Role, verdict screening.Verdict) error {
	article, err := application.article(row)
	if err != nil {
		return err
	}
	return application.storeVerdict(article, role, verdict)
}

func (application app) storeVerdict(article screening.Article, role screening.Role, verdict screening.Verdict) error {
	stored, err := application.store.Load(article.Row)
	if err != nil && !errors.Is(err, decisionstore.ErrNotFound) {
		return err
	}
	stored.Row, stored.DOI, stored.Title = article.Row, article.DOI, article.Title
	if stored, err = stored.With(role, verdict); err != nil {
		return err
	}
	if err = application.store.Save(stored); err != nil {
		return err
	}
	return application.say("row %d: %s %s [%s]\n", article.Row, verdict.Status, verdict.Criterion, role)
}
