package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/swebok"
)

var ErrUnknownCommand = errors.New(
	"unknown command, use prepare, run, review, collect, compare or consolidate",
)

type app struct {
	catalog swebok.Catalog
	stdin   io.Reader
	stdout  io.Writer
}

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))
	ctx, stop := signal.NotifyContext(context.Background(), shutdownSignals(signal.Ignored)...)
	err := run(ctx, os.Args[1:], os.Stdin, os.Stdout)
	stop()
	if err != nil {
		slog.Error("swebok failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func shutdownSignals(ignored func(os.Signal) bool) []os.Signal {
	watched := []os.Signal{os.Interrupt, syscall.SIGTERM}
	if !ignored(syscall.SIGHUP) {
		watched = append(watched, syscall.SIGHUP)
	}
	return watched
}

func run(ctx context.Context, args []string, stdin io.Reader, stdout io.Writer) error {
	catalog, err := swebok.Load()
	if err != nil {
		return err
	}
	application := app{catalog: catalog, stdin: stdin, stdout: stdout}
	handlers := map[string]func(context.Context, []string) error{
		"prepare":     application.prepare,
		"run":         application.runReviews,
		"review":      application.review,
		"collect":     application.collect,
		"compare":     application.compare,
		"consolidate": application.consolidate,
	}
	if len(args) == 0 {
		return fmt.Errorf("dispatch: %w", ErrUnknownCommand)
	}
	handler, isKnown := handlers[args[0]]
	if !isKnown {
		return fmt.Errorf("dispatch: %w", ErrUnknownCommand)
	}
	return handler(ctx, args[1:])
}

func oneLine(err error) string {
	return strings.ReplaceAll(err.Error(), "\n", "; ")
}

func (application app) printf(format string, values ...any) error {
	if _, err := fmt.Fprintf(application.stdout, format, values...); err != nil {
		return fmt.Errorf("write output: %w", err)
	}
	return nil
}
