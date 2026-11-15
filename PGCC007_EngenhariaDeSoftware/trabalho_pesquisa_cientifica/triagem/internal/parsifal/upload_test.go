package parsifal

import (
	"context"
	"errors"
	"slices"
	"testing"
)

func uploadDecisions() []Decision {
	return []Decision{
		{Line: 2, Title: "Mapping Study of Tests", Status: StatusAccepted, Comment: "fits"},
		{Line: 3, Title: "Copied Review", Status: StatusRejected, Comment: "old"},
		{Line: 4, Title: "Twin Title", Status: StatusAccepted},
		{Line: 5, Title: "Twin Title", DOI: "https://doi.org/10.1/C", Status: StatusRejected, Criterion: "20"},
		{Line: 6, Title: "Nowhere", Status: StatusAccepted},
		{Line: 7, ArticleID: "2", Title: "Mapping Study of Tests", Status: StatusAccepted},
		{Line: 8, Title: "Twin Title", DOI: "10.9/z", Status: StatusAccepted},
		{Line: 9, ArticleID: "1", Status: StatusRejected},
		{Line: 10, Title: "Copied Review", Problem: ErrUnknownStatus},
		{Line: 11, ArticleID: "2", Status: StatusRejected, Criterion: "off topic"},
	}
}

func TestClientUpload(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		mode      Mode
		isReject  bool
		want      []Result
		wantSaves int
	}{
		{
			"preview", ModePreview, false,
			[]Result{
				ResultPending, ResultUnchanged, ResultAmbiguous, ResultPending, ResultNotFound, ResultNotFound,
				ResultNotFound, ResultInvalid, ResultInvalid, ResultInvalid,
			},
			0,
		},
		{
			"apply", ModeApply, false,
			[]Result{
				ResultUpdated, ResultUnchanged, ResultAmbiguous, ResultUpdated, ResultNotFound, ResultNotFound,
				ResultNotFound, ResultInvalid, ResultInvalid, ResultInvalid,
			},
			2,
		},
		{
			"save rejected", ModeApply, true,
			[]Result{
				ResultFailed, ResultUnchanged, ResultAmbiguous, ResultFailed, ResultNotFound, ResultNotFound,
				ResultNotFound, ResultInvalid, ResultInvalid, ResultInvalid,
			},
			0,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			server, client := loggedIn(t)
			if testCase.isReject {
				server.RejectSaves()
			}
			studies, err := client.Studies(t.Context())
			if err != nil {
				t.Fatalf("Studies() = %v", err)
			}
			var got []Result
			for outcome := range client.Upload(t.Context(), Match(uploadDecisions(), studies), testCase.mode) {
				got = append(got, outcome.Result)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("results = %v, want %v", got, testCase.want)
			}
			if server.Saves() != testCase.wantSaves {
				t.Fatalf("saves = %d, want %d", server.Saves(), testCase.wantSaves)
			}
		})
	}
}

func TestClientUploadOutcome(t *testing.T) {
	t.Parallel()

	server, client := loggedIn(t)
	studies, err := client.Studies(t.Context())
	if err != nil {
		t.Fatalf("Studies() = %v", err)
	}
	var outcomes []Outcome
	for outcome := range client.Upload(t.Context(), Match(uploadDecisions(), studies), ModeApply) {
		outcomes = append(outcomes, outcome)
	}
	testCases := []struct {
		name    string
		index   int
		want    Outcome
		wantErr error
	}{
		{
			"updated", 3,
			Outcome{
				Line: 5, Title: "Twin Title", ArticleID: "3", Result: ResultUpdated,
				Before: "Unclassified", After: "Rejected / N\u00e3o est\u00e1 em ingl\u00eas",
			},
			nil,
		},
		{"ambiguous", 2, Outcome{Line: 4, Title: "Twin Title", Result: ResultAmbiguous}, ErrAmbiguous},
		{"no match", 4, Outcome{Line: 6, Title: "Nowhere", Result: ResultNotFound}, ErrNoMatch},
		{
			"title mismatch", 5,
			Outcome{Line: 7, Title: "Mapping Study of Tests", ArticleID: "2", Result: ResultNotFound},
			ErrTitleMismatch,
		},
		{"doi mismatch", 6, Outcome{Line: 8, Title: "Twin Title", Result: ResultNotFound}, ErrDOIMismatch},
		{
			"claimed", 7,
			Outcome{Line: 9, Title: "Mapping Study of Tests", ArticleID: "1", Result: ResultInvalid},
			ErrClaimed,
		},
		{"bad line", 8, Outcome{Line: 10, Title: "Copied Review", Result: ResultInvalid}, ErrUnknownStatus},
		{
			"unknown criterion", 9,
			Outcome{Line: 11, Title: "Twin Title", ArticleID: "2", Result: ResultInvalid},
			ErrUnknownCriterion,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := outcomes[testCase.index]
			if !errors.Is(got.Err, testCase.wantErr) {
				t.Fatalf("outcome error = %v, want %v", got.Err, testCase.wantErr)
			}
			got.Err = nil
			if got != testCase.want {
				t.Fatalf("outcome = %+v, want %+v", got, testCase.want)
			}
		})
	}
	if saved := server.Article("3"); saved.Status != "R" || saved.CriterionID != "20" {
		t.Fatalf("server article = %+v", saved)
	}
}

func TestClientUploadStops(t *testing.T) {
	t.Parallel()

	_, client := loggedIn(t)
	studies, err := client.Studies(t.Context())
	if err != nil {
		t.Fatalf("Studies() = %v", err)
	}
	targets := Match(uploadDecisions(), studies)
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	testCases := []struct {
		name    string
		ctx     context.Context
		isBreak bool
		want    int
	}{
		{"cancelled context", cancelled, false, 0},
		{"caller breaks", t.Context(), true, 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			count := 0
			for range client.Upload(testCase.ctx, targets, ModePreview) {
				count++
				if testCase.isBreak {
					break
				}
			}
			if count != testCase.want {
				t.Fatalf("outcomes = %d, want %d", count, testCase.want)
			}
		})
	}
}

func TestClientUploadArticleError(t *testing.T) {
	t.Parallel()

	_, client := loggedIn(t)
	targets := []Target{{
		Decision:   Decision{Line: 2, Title: "Gone", Status: StatusAccepted},
		Candidates: []Study{{ID: "404", Title: "Gone"}},
	}}
	for outcome := range client.Upload(t.Context(), targets, ModePreview) {
		if outcome.Result != ResultFailed || !errors.Is(outcome.Err, ErrPageNotFound) {
			t.Fatalf("outcome = %+v, want failed with %v", outcome, ErrPageNotFound)
		}
	}
}
