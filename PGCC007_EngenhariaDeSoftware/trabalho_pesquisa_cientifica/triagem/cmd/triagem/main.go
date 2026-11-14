package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"iter"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/decisionstore"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/spreadsheet"
)

var (
	ErrUnknownCommand  = errors.New("unknown command")
	ErrRowOutOfRange   = errors.New("row outside the configured range")
	ErrArticleNotFound = errors.New("article not found in spreadsheet")
)

type app struct {
	config config
	store  decisionstore.Store
	stdin  io.Reader
	stdout io.Writer
}

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))
	ctx, stop := interruptContext(context.Background())
	err := run(ctx, os.Args[1:], os.Stdin, os.Stdout)
	stop()
	if err != nil {
		slog.Error("triagem failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func interruptContext(parent context.Context) (context.Context, context.CancelFunc) {
	return signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
}

func run(ctx context.Context, args []string, stdin io.Reader, stdout io.Writer) error {
	global := flag.NewFlagSet("triagem", flag.ContinueOnError)
	configPath := global.String("config", "config.json", "path to config.json")
	if err := global.Parse(args); err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}
	absConfig, err := filepath.Abs(*configPath)
	if err != nil {
		return fmt.Errorf("resolve config path: %w", err)
	}
	loaded, err := loadConfig(absConfig)
	if err != nil {
		return err
	}
	store, err := decisionstore.New(loaded.DecisionsDir)
	if err != nil {
		return err
	}
	application := app{config: loaded, store: store, stdin: stdin, stdout: stdout}

	handlers := map[string]func([]string) error{
		"pending": application.pending,
		"show":    application.show,
		"screen":  func(rest []string) error { return application.screen(ctx, rest) },
		"record":  application.record,
		"review":  application.review,
		"export":  application.export,
		"compare": application.compare,
		"audit":   application.audit,
		"comment": application.comment,
	}
	handler, isKnown := handlers[global.Arg(0)]
	if !isKnown {
		return fmt.Errorf("dispatch: %w", ErrUnknownCommand)
	}
	return handler(global.Args()[1:])
}

func (application app) article(row int) (article screening.Article, err error) {
	if !application.config.Rows.Contains(row) {
		return screening.Article{}, ErrRowOutOfRange
	}
	var workbook *spreadsheet.Workbook
	if workbook, err = spreadsheet.Open(application.config.Spreadsheet); err != nil {
		return screening.Article{}, err
	}
	defer func() { err = errors.Join(err, workbook.Close()) }()

	next, stop := iter.Pull2(workbook.Articles(screening.RowRange{First: row, Last: row}))
	defer stop()
	found, readErr, isPresent := next()
	if !isPresent {
		return screening.Article{}, ErrArticleNotFound
	}
	return found, readErr
}
