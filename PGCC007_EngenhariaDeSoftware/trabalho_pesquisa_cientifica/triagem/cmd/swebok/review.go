package main

import (
	"context"
	"errors"
	"flag"
	"fmt"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/reviewer"
)

func (application app) review(ctx context.Context, args []string) error {
	flags := flag.NewFlagSet("review", flag.ContinueOnError)
	out := flags.String("out", "", "workspace created by prepare")
	name := flags.String("name", "", "reviewer name used for the answers directory")
	if err := flags.Parse(args); err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}
	if *out == "" || *name == "" {
		return fmt.Errorf("review needs -out and -name: %w", ErrMissingFlags)
	}
	if err := checkName(*name); err != nil {
		return err
	}
	session := reviewSession{
		dir:      workspace(*out),
		name:     *name,
		reviewer: reviewer.NewTerminal(application.stdin, application.stdout),
	}
	pending, err := application.openSession(session)
	if err != nil {
		return err
	}
	return application.reviewEach(ctx, session, pending)
}

func (application app) reviewEach(
	ctx context.Context, session reviewSession, pending []int,
) error {
	failures := 0
	for position, row := range pending {
		err := application.printf("\n[%d/%d] row %d\n", position+1, len(pending), row)
		if err != nil {
			return err
		}
		err = application.reviewInteractive(ctx, session, row)
		if isSessionOver(err) {
			return err
		}
		if err != nil {
			failures++
			if writeErr := application.printf("row %d %s\n", row, oneLine(err)); writeErr != nil {
				return writeErr
			}
		}
	}
	if failures > 0 {
		return fmt.Errorf("%w: %d", ErrReviewFailures, failures)
	}
	return nil
}

func (application app) reviewInteractive(
	ctx context.Context, session reviewSession, row int,
) error {
	form, err := application.form(session, row)
	if err != nil {
		return err
	}
	for {
		answer, reviewErr := session.reviewer.Review(ctx, form)
		if reviewErr != nil {
			return fmt.Errorf("review form: %w", reviewErr)
		}
		_, parseErr := application.catalog.ParseVerdict(string(answer))
		if parseErr == nil {
			return session.dir.writeAnswer(session.name, row, answer)
		}
		if err = application.printf("invalid answer: %s\nasking row %d again\n",
			oneLine(parseErr), row); err != nil {
			return err
		}
	}
}

func isSessionOver(err error) bool {
	return errors.Is(err, reviewer.ErrAborted) || errors.Is(err, reviewer.ErrNoTerminal) ||
		errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}
