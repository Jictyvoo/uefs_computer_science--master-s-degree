package main

import (
	"errors"
	"flag"
	"fmt"
	"time"
	"unicode/utf8"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/parsifal"
)

var (
	ErrMissingFlag      = errors.New("parsifal needs -review and -csv")
	ErrInvalidDelimiter = errors.New("delimiter must be a single character")
)

type config struct {
	ReviewURL   string
	CSVPath     string
	ReportPath  string
	Mode        parsifal.Mode
	Timeout     time.Duration
	Format      parsifal.Format
	Credentials parsifal.Credentials
}

func loadConfig(args []string, lookupEnv func(string) (string, bool)) (config, error) {
	flags := flag.NewFlagSet("parsifal", flag.ContinueOnError)
	loaded := config{Mode: parsifal.ModePreview}
	flags.StringVar(&loaded.ReviewURL, "review", "", "review url, e.g. https://parsif.al/<owner>/<review>/")
	flags.StringVar(&loaded.CSVPath, "csv", "", "csv with one decision per line")
	flags.StringVar(&loaded.ReportPath, "report", "", "optional csv with the outcome of each line")
	isApply := flags.Bool("apply", false, "save the changes; without it the run only previews them")
	flags.DurationVar(&loaded.Timeout, "timeout", time.Minute, "timeout of each request")
	delimiter := flags.String("delimiter", ",", "csv field delimiter")
	flags.StringVar(&loaded.Format.ArticleID, "id-column", "parsifal_id", "column with the parsifal article id")
	flags.StringVar(&loaded.Format.Title, "title-column", "title", "column with the article title")
	flags.StringVar(&loaded.Format.DOI, "doi-column", "doi", "column with the doi")
	flags.StringVar(&loaded.Format.Status, "status-column", "status", "column with the status")
	flags.StringVar(&loaded.Format.Criterion, "criterion-column", "exclusion_criterion", "column with the criterion")
	flags.StringVar(&loaded.Format.Comment, "comment-column", "justification", "column with the comment")
	if err := flags.Parse(args); err != nil {
		return config{}, fmt.Errorf("parse flags: %w", err)
	}
	if loaded.ReviewURL == "" || loaded.CSVPath == "" {
		return config{}, ErrMissingFlag
	}
	if utf8.RuneCountInString(*delimiter) != 1 {
		return config{}, ErrInvalidDelimiter
	}
	loaded.Format.Delimiter, _ = utf8.DecodeRuneInString(*delimiter)
	if *isApply {
		loaded.Mode = parsifal.ModeApply
	}
	env := func(key string) string {
		value, _ := lookupEnv(key)
		return value
	}
	loaded.Credentials = parsifal.Credentials{
		Username:  env("PARSIFAL_USERNAME"),
		Password:  env("PARSIFAL_PASSWORD"),
		SessionID: env("PARSIFAL_SESSIONID"),
	}
	return loaded, nil
}
