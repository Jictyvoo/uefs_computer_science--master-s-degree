package main

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/parsifal"
)

type invocation struct {
	args      []string
	lookupEnv func(string) (string, bool)
	stdout    io.Writer
	transport http.RoundTripper
}

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := run(ctx, invocation{
		args:      os.Args[1:],
		lookupEnv: os.LookupEnv,
		stdout:    os.Stdout,
		transport: &http.Transport{
			Proxy:           http.ProxyFromEnvironment,
			TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
		},
	})
	stop()
	if err != nil {
		slog.Error("parsifal upload failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func run(ctx context.Context, call invocation) error {
	loaded, err := loadConfig(call.args, call.lookupEnv)
	if err != nil {
		return err
	}
	decisions, err := readDecisions(loaded)
	if err != nil {
		return err
	}
	client, studies, err := connect(ctx, call.transport, loaded)
	if err != nil {
		return err
	}
	if _, err = fmt.Fprintf(call.stdout, "%d csv lines, %d review articles, mode %s\n",
		len(decisions), len(studies), loaded.Mode); err != nil {
		return fmt.Errorf("write output: %w", err)
	}
	tally := newTally()
	for outcome := range client.Upload(ctx, parsifal.Match(decisions, studies), loaded.Mode) {
		if err = tally.add(call.stdout, outcome); err != nil {
			return err
		}
	}
	if err = ctx.Err(); err != nil {
		return fmt.Errorf("upload interrupted: %w", err)
	}
	return errors.Join(tally.summarize(call.stdout), tally.writeReport(loaded.ReportPath))
}

func connect(ctx context.Context, transport http.RoundTripper, loaded config) (*parsifal.Client, []parsifal.Study, error) {
	client, err := parsifal.New(loaded.ReviewURL, transport, loaded.Timeout)
	if err != nil {
		return nil, nil, err
	}
	if err = client.Login(ctx, loaded.Credentials); err != nil {
		return nil, nil, err
	}
	studies, err := client.Studies(ctx)
	if err != nil {
		return nil, nil, err
	}
	return client, studies, nil
}

func readDecisions(loaded config) ([]parsifal.Decision, error) {
	file, err := os.Open(loaded.CSVPath)
	if err != nil {
		return nil, fmt.Errorf("open csv: %w", err)
	}
	defer func() { _ = file.Close() }()
	return parsifal.ReadDecisions(file, loaded.Format)
}
