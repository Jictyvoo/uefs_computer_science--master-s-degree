package main

import (
	"context"
	"errors"
	"flag"
	"slices"
	"strings"
	"time"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/reviewer"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening"
)

var ErrMissingReviewer = errors.New("screen needs -reviewer")

type screenOptions struct {
	name       string
	role       screening.Role
	row        int
	command    []string
	isExternal bool
	timeout    time.Duration
}

func parseScreenOptions(args []string) (screenOptions, error) {
	const defaultTimeout = 15 * time.Minute
	flagArgs, command, isExternal := splitCommand(args)
	flags := flag.NewFlagSet("screen", flag.ContinueOnError)
	name := flags.String("reviewer", "", "reviewer who decides, recorded with every verdict")
	roleName := flags.String("role", string(screening.RoleInitial), "role of the verdicts recorded: "+roleChoices)
	row := flags.Int("row", 0, "screen only this spreadsheet row")
	timeout := flags.Duration("timeout", defaultTimeout, "longest an external command may take per row; 0 disables")
	if err := parseFlags(flags, flagArgs); err != nil {
		return screenOptions{}, err
	}
	reviewerName := strings.TrimSpace(*name)
	if reviewerName == "" {
		return screenOptions{}, ErrMissingReviewer
	}
	role, err := screening.ParseRole(*roleName)
	if err != nil {
		return screenOptions{}, err
	}
	return screenOptions{
		name: reviewerName, role: role, row: *row, command: command, isExternal: isExternal, timeout: *timeout,
	}, nil
}

func splitCommand(args []string) (flagArgs, command []string, isExternal bool) {
	idx := slices.Index(args, "--")
	if idx < 0 {
		return args, nil, false
	}
	return args[:idx], args[idx+1:], true
}

func (options screenOptions) decider(application app) Reviewer {
	if options.isExternal {
		return reviewer.External{Command: options.command, Timeout: options.timeout}
	}
	return reviewer.NewTerminal(application.stdin, application.stdout)
}

func (application app) screen(ctx context.Context, args []string) error {
	options, err := parseScreenOptions(args)
	if err != nil {
		return err
	}
	rows, err := application.rowsToScreen(options.role, options.row)
	if err != nil {
		return err
	}
	run := session{
		application: application, decider: options.decider(application), role: options.role,
		name: options.name, isExternal: options.isExternal,
	}
	screened, stopErr := run.screenRows(ctx, rows)
	if stopErr != nil && !errors.Is(stopErr, reviewer.ErrAborted) && !errors.Is(stopErr, ErrInterrupted) {
		return stopErr
	}
	return application.summarize(screened, len(rows), stopErr)
}

func (application app) summarize(screened, total int, stopErr error) error {
	lead := ""
	if stopErr != nil {
		lead = "\n"
	}
	if err := application.say("%sscreened %d of %d rows\n", lead, screened, total); err != nil {
		return err
	}
	if errors.Is(stopErr, ErrInterrupted) {
		return ErrInterrupted
	}
	return nil
}

func (application app) rowsToScreen(role screening.Role, row int) ([]int, error) {
	rows, err := application.rowsWhere(func(record screening.Record) bool {
		return !record.Verdict(role).IsEmpty()
	})
	if err != nil {
		return nil, err
	}
	if row == 0 {
		if len(rows) == 0 {
			return nil, ErrNothingPending
		}
		return rows, nil
	}
	if !application.config.Rows.Contains(row) {
		return nil, ErrRowOutOfRange
	}
	if !slices.Contains(rows, row) {
		return nil, ErrAlreadyDecided
	}
	return []int{row}, nil
}
