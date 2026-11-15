package parsifal

import (
	"cmp"
	"context"
	"errors"
	"iter"
)

var (
	ErrNoMatch       = errors.New("no parsifal article matches the line")
	ErrAmbiguous     = errors.New("several parsifal articles match the line, add the doi or the article id")
	ErrTitleMismatch = errors.New("article id points to an article with another title")
	ErrDOIMismatch   = errors.New("parsifal article has another doi")
	ErrClaimed       = errors.New("an earlier line already decided this article")
)

type (
	Mode   string
	Result string
)

const (
	ModePreview Mode = "preview"
	ModeApply   Mode = "apply"
)

const (
	ResultUpdated   Result = "updated"
	ResultPending   Result = "would-update"
	ResultUnchanged Result = "unchanged"
	ResultNotFound  Result = "not-found"
	ResultAmbiguous Result = "ambiguous"
	ResultInvalid   Result = "invalid"
	ResultFailed    Result = "failed"
)

type Outcome struct {
	Line      int
	Title     string
	ArticleID ArticleID
	Result    Result
	Before    string
	After     string
	Err       error
}

type upload struct {
	client  *Client
	mode    Mode
	claimed map[ArticleID]bool
}

func (client *Client) Upload(ctx context.Context, targets []Target, mode Mode) iter.Seq[Outcome] {
	return func(yield func(Outcome) bool) {
		run := upload{client: client, mode: mode, claimed: map[ArticleID]bool{}}
		for _, target := range targets {
			if ctx.Err() != nil || !yield(run.settle(ctx, target)) {
				return
			}
		}
	}
}

func (run upload) settle(ctx context.Context, target Target) Outcome {
	decision := target.Decision
	outcome := Outcome{Line: decision.Line, Title: decision.Title, ArticleID: decision.ArticleID}
	if decision.Problem != nil {
		return outcome.fail(ResultInvalid, decision.Problem)
	}
	article, err := run.choose(ctx, target)
	if err != nil {
		return outcome.fail(classify(err), err)
	}
	outcome.ArticleID, outcome.Title = article.ID(), cmp.Or(outcome.Title, article.Title())
	if run.claimed[article.ID()] {
		return outcome.fail(ResultInvalid, ErrClaimed)
	}
	run.claimed[article.ID()] = true
	decided, err := article.Decide(decision)
	if err != nil {
		return outcome.fail(ResultInvalid, err)
	}
	outcome.Before, outcome.After = article.Summary(), decided.Summary()
	switch {
	case decided.IsSameDecision(article):
		outcome.Result = ResultUnchanged
	case run.mode == ModePreview:
		outcome.Result = ResultPending
	default:
		if err = run.client.Save(ctx, decided); err != nil {
			return outcome.fail(ResultFailed, err)
		}
		outcome.Result = ResultUpdated
	}
	return outcome
}

func (run upload) choose(ctx context.Context, target Target) (Article, error) {
	decision := target.Decision
	if len(target.Candidates) == 0 {
		return Article{}, ErrNoMatch
	}
	if len(target.Candidates) > 1 && decision.DOI == "" {
		return Article{}, ErrAmbiguous
	}
	matches, err := run.withDOI(ctx, target)
	if err != nil {
		return Article{}, err
	}
	switch {
	case len(matches) > 1:
		return Article{}, ErrAmbiguous
	case len(matches) == 0:
		return Article{}, ErrDOIMismatch
	case decision.ArticleID != "" && decision.Title != "" && fold(decision.Title) != fold(matches[0].Title()):
		return Article{}, ErrTitleMismatch
	}
	return matches[0], nil
}

func (run upload) withDOI(ctx context.Context, target Target) ([]Article, error) {
	var matches []Article
	for _, study := range target.Candidates {
		article, err := run.client.Article(ctx, study.ID)
		if err != nil {
			return nil, err
		}
		if target.Decision.DOI == "" || article.DOI() == "" || sameDOI(article.DOI(), target.Decision.DOI) {
			matches = append(matches, article)
		}
	}
	return matches, nil
}

func classify(err error) Result {
	switch {
	case errors.Is(err, ErrAmbiguous):
		return ResultAmbiguous
	case errors.Is(err, ErrNoMatch), errors.Is(err, ErrDOIMismatch), errors.Is(err, ErrTitleMismatch):
		return ResultNotFound
	default:
		return ResultFailed
	}
}

func (outcome Outcome) fail(result Result, err error) Outcome {
	outcome.Result, outcome.Err = result, err
	return outcome
}
