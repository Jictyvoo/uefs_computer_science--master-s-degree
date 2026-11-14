package main

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/decisionstore"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/reviewer"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening"
)

const acceptedAnswer = `{"decisao":"accepted","confianca":"high","justificativa":"externo"}`

var errReviewFailed = errors.New("review failed")

type reviewerFake struct {
	answer string
	err    error
	during func(call int)
	forms  []string
}

func (fake *reviewerFake) Review(_ context.Context, form reviewer.Form) ([]byte, error) {
	fake.forms = append(fake.forms, form.Text)
	if fake.during != nil {
		fake.during(len(fake.forms))
	}
	return []byte(fake.answer), fake.err
}

func newTestApp(t *testing.T, output *strings.Builder) app {
	t.Helper()
	loaded, err := loadConfig(newFixture(t))
	if err != nil {
		t.Fatalf("loadConfig() = %v", err)
	}
	store, err := decisionstore.New(loaded.DecisionsDir)
	if err != nil {
		t.Fatalf("decisionstore.New() = %v", err)
	}
	return app{config: loaded, store: store, stdout: output}
}

func saveCompeting(tb testing.TB, application app, row int) {
	tb.Helper()
	competing := screening.Verdict{
		Status: screening.StatusAccepted, Confidence: screening.ConfidenceHigh, Rationale: "outro",
		Reviewer: "revisor-b", DecidedAt: time.Now().UTC(),
	}
	if err := application.saveVerdict(row, screening.RoleInitial, competing); err != nil {
		tb.Fatalf("competing save = %v", err)
	}
}

func storedReviewer(tb testing.TB, application app, row int) string {
	tb.Helper()
	stored, err := application.store.Load(row)
	if errors.Is(err, decisionstore.ErrNotFound) {
		return ""
	}
	if err != nil {
		tb.Fatalf("Load(%d) = %v", row, err)
	}
	return stored.Initial.Reviewer
}

type rowCase struct {
	name        string
	configure   func(application *app)
	prepare     func(tb testing.TB, application app)
	during      func(tb testing.TB, application app)
	answer      string
	reviewErr   error
	isExternal  bool
	row         int
	wantErr     error
	wantMessage string
	wantReviews int
	wantStored  string
	wantForm    string
	wantNoForm  string
}

func lockRow(row int) func(tb testing.TB, application app) {
	return func(tb testing.TB, application app) {
		tb.Helper()
		if _, err := application.store.Lock(row); err != nil {
			tb.Fatalf("Lock() = %v", err)
		}
	}
}

func runRowCases(t *testing.T, testCases []rowCase) {
	t.Helper()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			var output strings.Builder
			application := newTestApp(t, &output)
			if testCase.configure != nil {
				testCase.configure(&application)
			}
			if testCase.prepare != nil {
				testCase.prepare(t, application)
			}
			fake := &reviewerFake{answer: testCase.answer, err: testCase.reviewErr}
			if testCase.during != nil {
				fake.during = func(int) { testCase.during(t, application) }
			}
			run := session{
				application: application, decider: fake, role: screening.RoleInitial, name: "revisor-a",
				isExternal: testCase.isExternal,
			}
			err := run.screenRow(context.Background(), testCase.row)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("screenRow() = %v, want %v", err, testCase.wantErr)
			}
			if testCase.wantMessage != "" && (err == nil || !strings.Contains(err.Error(), testCase.wantMessage)) {
				t.Fatalf("screenRow() = %v, want message %q", err, testCase.wantMessage)
			}
			if len(fake.forms) != testCase.wantReviews {
				t.Fatalf("reviews = %d, want %d", len(fake.forms), testCase.wantReviews)
			}
			if got := storedReviewer(t, application, 3); got != testCase.wantStored {
				t.Fatalf("stored reviewer = %q, want %q", got, testCase.wantStored)
			}
			assertForm(t, fake.forms, testCase.wantForm, testCase.wantNoForm)
			assertLockReleased(t, application, testCase.row, testCase.wantErr)
		})
	}
}

func TestScreenRow(t *testing.T) {
	t.Parallel()

	testCases := []rowCase{
		{
			name: "free row is saved", answer: acceptedAnswer, row: 3,
			wantReviews: 1, wantStored: "revisor-a",
		},
		{
			name: "row decided before the review starts", answer: acceptedAnswer, row: 3,
			prepare: func(tb testing.TB, application app) { saveCompeting(tb, application, 3) },
			wantErr: ErrAlreadyDecided, wantReviews: 0, wantStored: "revisor-b",
		},
		{
			name: "row decided while the review runs", answer: acceptedAnswer, row: 3,
			during:  func(tb testing.TB, application app) { saveCompeting(tb, application, 3) },
			wantErr: ErrAlreadyDecided, wantReviews: 1, wantStored: "revisor-b",
		},
		{
			name: "row locked by another session", answer: acceptedAnswer, row: 3,
			prepare: lockRow(3), wantErr: decisionstore.ErrLocked, wantReviews: 0,
		},
		{
			name: "spreadsheet is not reopened to save", answer: acceptedAnswer, row: 3,
			during: func(tb testing.TB, application app) {
				if err := os.Remove(application.config.Spreadsheet); err != nil {
					tb.Fatalf("remove: %v", err)
				}
			},
			wantReviews: 1, wantStored: "revisor-a",
		},
		{
			name: "terminal form has no answer block", answer: acceptedAnswer, row: 3,
			wantReviews: 1, wantStored: "revisor-a", wantNoForm: "As one JSON object",
		},
		{
			name: "external form carries the answer block", answer: acceptedAnswer, row: 3, isExternal: true,
			wantReviews: 1, wantStored: "revisor-a", wantForm: "As one JSON object",
		},
	}
	runRowCases(t, testCases)
}

func TestScreenRowFailures(t *testing.T) {
	t.Parallel()

	testCases := []rowCase{
		{
			name: "reviewer fails and releases the row", reviewErr: errReviewFailed, row: 3,
			wantErr: errReviewFailed, wantReviews: 1,
		},
		{
			name: "answer without an object", answer: "nothing", row: 3,
			wantErr: reviewer.ErrNoAnswer, wantMessage: "parse answer", wantReviews: 1,
		},
		{
			name: "article missing from the spreadsheet", answer: acceptedAnswer, row: 8,
			configure:   func(application *app) { application.config.Rows.Last = 9 },
			wantErr:     ErrArticleNotFound,
			wantMessage: "load article",
		},
		{
			name: "form cannot be built", answer: acceptedAnswer, row: 3,
			configure: func(application *app) { application.config.Criteria = screening.Criteria{} },
			wantErr:   screening.ErrNoCriteria,
		},
		{
			name: "decisions directory vanishes during the review", answer: acceptedAnswer, row: 3,
			during: func(tb testing.TB, application app) {
				if err := os.RemoveAll(application.config.DecisionsDir); err != nil {
					tb.Fatalf("remove: %v", err)
				}
			},
			wantErr: fs.ErrNotExist, wantReviews: 1,
		},
	}
	runRowCases(t, testCases)
}

func assertForm(tb testing.TB, forms []string, want, wantNone string) {
	tb.Helper()
	for _, form := range forms {
		if want != "" && !strings.Contains(form, want) {
			tb.Fatalf("form misses %q:\n%s", want, form)
		}
		if wantNone != "" && strings.Contains(form, wantNone) {
			tb.Fatalf("form unexpectedly contains %q:\n%s", wantNone, form)
		}
	}
}

func assertLockReleased(tb testing.TB, application app, row int, screenErr error) {
	tb.Helper()
	if errors.Is(screenErr, decisionstore.ErrLocked) || errors.Is(screenErr, fs.ErrNotExist) {
		return
	}
	entries, err := os.ReadDir(application.config.DecisionsDir)
	if err != nil {
		tb.Fatalf("list decisions: %v", err)
	}
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) == ".lock" {
			tb.Fatalf("row %d: lock file %s left behind", row, entry.Name())
		}
	}
}

func TestScreenRows(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		prepare      func(tb testing.TB, application app)
		during       func(tb testing.TB, application app, call int)
		cancelled    bool
		reviewErr    error
		wantErr      error
		wantScreened int
		wantReviews  int
		wantOutput   string
		wantStored   map[int]string
	}{
		{
			name:         "every row is saved",
			wantScreened: 3, wantReviews: 3,
			wantStored: map[int]string{3: "revisor-a", 4: "revisor-a", 5: "revisor-a"},
		},
		{
			name: "row decided meanwhile is skipped",
			during: func(tb testing.TB, application app, call int) {
				if call == 1 {
					saveCompeting(tb, application, 4)
				}
			},
			wantScreened: 2, wantReviews: 2, wantOutput: "row 4: skipped: row already has a verdict for this role",
			wantStored: map[int]string{3: "revisor-a", 4: "revisor-b", 5: "revisor-a"},
		},
		{
			name:         "row locked by another session is skipped",
			prepare:      lockRow(4),
			wantScreened: 2, wantReviews: 2, wantOutput: "row 4: skipped: claim row: row is locked by another session",
			wantStored: map[int]string{3: "revisor-a", 4: "", 5: "revisor-a"},
		},
		{
			name: "aborted review stops the session", reviewErr: reviewer.ErrAborted,
			wantErr: reviewer.ErrAborted, wantScreened: 0, wantReviews: 1,
		},
		{
			name: "review failure stops the session", reviewErr: errReviewFailed,
			wantErr: errReviewFailed, wantScreened: 0, wantReviews: 1,
		},
		{
			name: "cancelled context stops before locking", cancelled: true,
			wantErr: ErrInterrupted, wantScreened: 0, wantReviews: 0,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			var output strings.Builder
			application := newTestApp(t, &output)
			if testCase.prepare != nil {
				testCase.prepare(t, application)
			}
			fake := &reviewerFake{answer: acceptedAnswer, err: testCase.reviewErr}
			if testCase.during != nil {
				fake.during = func(call int) { testCase.during(t, application, call) }
			}
			run := session{application: application, decider: fake, role: screening.RoleInitial, name: "revisor-a"}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if testCase.cancelled {
				cancel()
			}
			screened, err := run.screenRows(ctx, []int{3, 4, 5})
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("screenRows() err = %v, want %v", err, testCase.wantErr)
			}
			if screened != testCase.wantScreened || len(fake.forms) != testCase.wantReviews {
				t.Fatalf("screened = %d, reviews = %d; want %d and %d",
					screened, len(fake.forms), testCase.wantScreened, testCase.wantReviews)
			}
			if !strings.Contains(output.String(), testCase.wantOutput) {
				t.Fatalf("output = %q, want %q", output.String(), testCase.wantOutput)
			}
			for row, want := range testCase.wantStored {
				if got := storedReviewer(t, application, row); got != want {
					t.Fatalf("row %d stored reviewer = %q, want %q", row, got, want)
				}
			}
		})
	}
}
