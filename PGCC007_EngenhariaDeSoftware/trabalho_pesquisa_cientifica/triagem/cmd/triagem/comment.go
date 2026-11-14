package main

import (
	"flag"
	"strings"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening"
)

func (application app) comment(args []string) error {
	flags := flag.NewFlagSet("comment", flag.ContinueOnError)
	row := flags.Int("row", 0, "spreadsheet row with a recorded decision")
	text := flags.String("text", "", "note exported to the comments column; empty clears it")
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	if err := application.amend(*row, func(stored screening.Record) screening.Record {
		stored.Comment = strings.TrimSpace(*text)
		return stored
	}); err != nil {
		return err
	}
	return application.say("row %d: comment %q\n", *row, strings.TrimSpace(*text))
}

func (application app) amend(row int, change func(screening.Record) screening.Record) error {
	stored, err := application.store.Load(row)
	if err != nil {
		return err
	}
	return application.store.Save(change(stored))
}
