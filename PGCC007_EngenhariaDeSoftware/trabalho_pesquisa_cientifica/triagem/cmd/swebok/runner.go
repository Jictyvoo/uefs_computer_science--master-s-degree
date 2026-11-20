package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/reviewer"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/swebok"
)

var (
	ErrMissingCommand = errors.New("reviewer command missing after --")
	ErrReviewFailures = errors.New("reviews failed, rerun to retry them")
)

type Reviewer interface {
	Review(ctx context.Context, form reviewer.Form) ([]byte, error)
}

var _ Reviewer = reviewer.External{}

type reviewSession struct {
	dir          workspace
	name         string
	reviewer     Reviewer
	answerFormat string
}

type reviewOutcome struct {
	row     int
	err     error
	elapsed time.Duration
}

func (application app) runReviews(ctx context.Context, args []string) error {
	const (
		defaultParallel = 3
		defaultTimeout  = 15 * time.Minute
	)
	flags := flag.NewFlagSet("run", flag.ContinueOnError)
	out := flags.String("out", "", "workspace created by prepare")
	name := flags.String("name", "", "reviewer name used for the answers directory")
	parallel := flags.Int("parallel", defaultParallel, "concurrent reviews")
	timeout := flags.Duration("timeout", defaultTimeout, "timeout of each review")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}
	if *out == "" || *name == "" || *parallel < 1 {
		return fmt.Errorf("run needs -out, -name and a positive -parallel: %w", ErrMissingFlags)
	}
	if err := checkName(*name); err != nil {
		return err
	}
	if flags.NArg() == 0 {
		return ErrMissingCommand
	}
	session := reviewSession{
		dir:          workspace(*out),
		name:         *name,
		reviewer:     reviewer.External{Command: flags.Args(), Dir: *out, Timeout: *timeout},
		answerFormat: swebok.AnswerFormat(),
	}
	pending, err := application.openSession(session)
	if err != nil {
		return err
	}
	return application.reviewAll(ctx, session, pending, *parallel)
}

func (application app) openSession(session reviewSession) ([]int, error) {
	answersDir := filepath.Dir(session.dir.answerPath(session.name, 0))
	if err := os.MkdirAll(answersDir, 0o750); err != nil {
		return nil, fmt.Errorf("create answers directory: %w", err)
	}
	pending, err := application.pendingRows(session)
	if err != nil {
		return nil, err
	}
	if err = application.printf("%s: %d forms pending\n", session.name, len(pending)); err != nil {
		return nil, err
	}
	return pending, nil
}

func (application app) pendingRows(session reviewSession) ([]int, error) {
	rows, err := session.dir.formRows()
	if err != nil {
		return nil, err
	}
	var pending []int
	for _, row := range rows {
		answer, readErr := os.ReadFile(session.dir.answerPath(session.name, row))
		if readErr != nil {
			pending = append(pending, row)
			continue
		}
		if _, parseErr := application.catalog.ParseVerdict(string(answer)); parseErr != nil {
			pending = append(pending, row)
		}
	}
	return pending, nil
}

func (application app) reviewAll(
	ctx context.Context, session reviewSession, pending []int, parallel int,
) error {
	outcomes := make(chan reviewOutcome, len(pending))
	slots := make(chan struct{}, parallel)
	var workers sync.WaitGroup
	for _, row := range pending {
		workers.Go(func() {
			select {
			case slots <- struct{}{}:
			case <-ctx.Done():
				outcomes <- reviewOutcome{row: row, err: ctx.Err()}
				return
			}
			defer func() { <-slots }()
			started := time.Now()
			err := application.reviewRow(ctx, session, row)
			outcomes <- reviewOutcome{row: row, err: err, elapsed: time.Since(started)}
		})
	}
	failures := 0
	var writeErr error
	for done := range len(pending) {
		outcome := <-outcomes
		status := "ok"
		if outcome.err != nil {
			status = oneLine(outcome.err)
			failures++
		}
		writeErr = errors.Join(writeErr, application.printf("[%d/%d] row %d %s (%s)\n",
			done+1, len(pending), outcome.row, status, outcome.elapsed.Round(time.Second)))
	}
	workers.Wait()
	if failures > 0 {
		return errors.Join(writeErr, fmt.Errorf("%w: %d", ErrReviewFailures, failures))
	}
	return writeErr
}

func (application app) form(session reviewSession, row int) (reviewer.Form, error) {
	text, err := session.dir.readForm(row)
	if err != nil {
		return reviewer.Form{}, err
	}
	return application.catalog.Form(text + session.answerFormat), nil
}

func (application app) reviewRow(ctx context.Context, session reviewSession, row int) error {
	form, err := application.form(session, row)
	if err != nil {
		return err
	}
	answer, reviewErr := session.reviewer.Review(ctx, form)
	if reviewErr == nil || len(answer) > 0 {
		if err = session.dir.writeAnswer(session.name, row, answer); err != nil {
			return err
		}
	}
	if reviewErr != nil {
		return fmt.Errorf("review form: %w", reviewErr)
	}
	if _, err = application.catalog.ParseVerdict(string(answer)); err != nil {
		return fmt.Errorf("validate answer: %w", err)
	}
	return nil
}
