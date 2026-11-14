package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/decisionstore"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/reviewer"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening"
)

var (
	ErrAlreadyDecided = errors.New("row already has a verdict for this role")
	ErrInterrupted    = errors.New("screening interrupted before every row was decided")
)

type Reviewer interface {
	Review(ctx context.Context, form reviewer.Form) ([]byte, error)
}

var (
	_ Reviewer = (*reviewer.Terminal)(nil)
	_ Reviewer = reviewer.External{}
)

type session struct {
	application app
	decider     Reviewer
	role        screening.Role
	name        string
	isExternal  bool
}

func (run session) screenRows(ctx context.Context, rows []int) (int, error) {
	screened := 0
	for _, pending := range rows {
		if ctx.Err() != nil {
			return screened, ErrInterrupted
		}
		err := run.screenRow(ctx, pending)
		switch {
		case err == nil:
			screened++
		case isSkippable(err):
			if sayErr := run.application.say("row %d: skipped: %v\n", pending, err); sayErr != nil {
				return screened, sayErr
			}
		case ctx.Err() != nil:
			return screened, ErrInterrupted
		default:
			return screened, err
		}
	}
	return screened, nil
}

func isSkippable(err error) bool {
	return errors.Is(err, ErrAlreadyDecided) || errors.Is(err, decisionstore.ErrLocked)
}

func (run session) screenRow(ctx context.Context, row int) error {
	release, err := run.application.store.Lock(row)
	if err != nil {
		return fmt.Errorf("claim row: %w", err)
	}
	return errors.Join(run.screenClaimed(ctx, row), release())
}

func (run session) screenClaimed(ctx context.Context, row int) error {
	if err := run.requirePending(row); err != nil {
		return err
	}
	article, err := run.application.article(row)
	if err != nil {
		return fmt.Errorf("load article: %w", err)
	}
	form, err := screening.NewForm(screening.FormInput{
		Article: article, Criteria: run.application.config.Criteria, IsExternal: run.isExternal,
	})
	if err != nil {
		return err
	}
	answer, err := run.decider.Review(ctx, form)
	if err != nil {
		return fmt.Errorf("review row: %w", err)
	}
	verdict, err := screening.ParseAnswer(string(answer), run.application.config.Criteria)
	if err != nil {
		return fmt.Errorf("parse answer: %w", err)
	}
	verdict.Reviewer, verdict.DecidedAt = run.name, time.Now().UTC()
	if err = run.requirePending(row); err != nil {
		return err
	}
	return run.application.storeVerdict(article, run.role, verdict)
}

func (run session) requirePending(row int) error {
	stored, err := run.application.store.Load(row)
	if errors.Is(err, decisionstore.ErrNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("reload decision: %w", err)
	}
	if !stored.Verdict(run.role).IsEmpty() {
		return ErrAlreadyDecided
	}
	return nil
}
