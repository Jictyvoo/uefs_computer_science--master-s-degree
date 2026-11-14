package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening/concordance"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/spreadsheet"
)

var (
	ErrNegativeSample = errors.New("sample size cannot be negative")
	ErrMissingPartner = errors.New("compare needs -partner")
)

func (application app) review(args []string) error {
	flags := flag.NewFlagSet("review", flag.ContinueOnError)
	const defaultSampleSize = 8
	size := flags.Int("sample", defaultSampleSize, "verdicts to sample for validation")
	seed := flags.Uint64("seed", 1, "sampling seed, keeps the sample reproducible")
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	if *size < 0 {
		return ErrNegativeSample
	}
	records, err := application.store.All()
	if err != nil {
		return err
	}
	queue := screening.BuildReviewQueue(records, screening.SampleSpec{Size: *size, Seed: *seed})
	encoder := json.NewEncoder(application.stdout)
	encoder.SetIndent("", "  ")
	if err = encoder.Encode(queue); err != nil {
		return fmt.Errorf("encode review queue: %w", err)
	}
	return nil
}

func (application app) export(args []string) error {
	if err := parseFlags(flag.NewFlagSet("export", flag.ContinueOnError), args); err != nil {
		return err
	}
	records, err := application.store.All()
	if err != nil {
		return err
	}
	articles, err := readArticles(application.config.Spreadsheet, application.config.Rows)
	if err != nil {
		return err
	}
	ledger := screening.Ledger{Records: records, Criteria: application.config.Criteria}
	err = errors.Join(
		application.writeOutput("triagem.csv", ledger.WriteReport),
		application.writeOutput("escolhas.csv", func(writer io.Writer) error {
			return ledger.WriteChoices(writer, articles)
		}),
		application.writeOutput("colunas_status_criterio.tsv", func(writer io.Writer) error {
			return ledger.WriteSheetColumns(writer, application.config.Rows)
		}),
	)
	if err != nil {
		return err
	}
	counts := make(map[string]int)
	for _, record := range records {
		final := record.Final()
		counts[string(final.Status)+" "+string(final.Criterion)]++
	}
	total := application.config.Rows.Last - application.config.Rows.First + 1
	summary := fmt.Sprintf("decided %d of %d rows\n", len(records), total)
	for _, key := range slices.Sorted(maps.Keys(counts)) {
		summary += fmt.Sprintf("  %-24s %d\n", key, counts[key])
	}
	return application.say("%s", summary)
}

func (application app) compare(args []string) error {
	flags := flag.NewFlagSet("compare", flag.ContinueOnError)
	partnerPath := flags.String("partner", "", "partner spreadsheet with status and exclusion columns")
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	if *partnerPath == "" {
		return ErrMissingPartner
	}
	partner, err := readArticles(*partnerPath, screening.RowRange{First: 2, Last: math.MaxInt})
	if err != nil {
		return err
	}
	records, err := application.store.All()
	if err != nil {
		return err
	}
	comparison := concordance.Comparison{
		Agreement: concordance.Compare(records, partner, application.config.Criteria),
		Criteria:  application.config.Criteria,
		Reviewers: application.config.Reviewers,
	}
	err = errors.Join(
		application.writeOutput("comparacao.csv", comparison.WriteTable),
		application.writeOutput("divergencias.csv", comparison.WriteDivergences),
	)
	if err != nil {
		return err
	}
	agreement := comparison.Agreement
	return application.say("paired %d, unmatched %d, status agreement %d, kappa %.3f\n",
		len(agreement.Pairings), len(agreement.Unmatched), agreement.StatusAgreements(), agreement.Kappa)
}

func readArticles(path string, rows screening.RowRange) (articles []screening.Article, err error) {
	var workbook *spreadsheet.Workbook
	if workbook, err = spreadsheet.Open(path); err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, workbook.Close()) }()
	for article, readErr := range workbook.Articles(rows) {
		if readErr != nil {
			return nil, readErr
		}
		articles = append(articles, article)
	}
	return articles, nil
}

func (application app) writeOutput(name string, write func(io.Writer) error) (err error) {
	if err = os.MkdirAll(application.config.OutputDir, 0o755); err != nil {
		return fmt.Errorf("create output dir: %w", err)
	}
	var file *os.File
	if file, err = os.Create(filepath.Join(application.config.OutputDir, name)); err != nil {
		return fmt.Errorf("create output: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	return write(file)
}

func (application app) say(format string, args ...any) error {
	if _, err := fmt.Fprintf(application.stdout, format, args...); err != nil {
		return fmt.Errorf("write output: %w", err)
	}
	return nil
}
