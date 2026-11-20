package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/reviewer"
)

const (
	debtForm     = "s\n7\n9\n1\ndivida\n"
	mutationForm = "s\n5\n\n2\nteste\n"
	cropForm     = "n\n3\nagronomia\n"
	repeatedForm = "s\n7\n7\n1\nx\n"
)

func reviewArgs(setup fixture) []string {
	return []string{"review", "-out", setup.out, "-name", "revisor-a"}
}

func TestReviewSession(t *testing.T) {
	t.Parallel()

	setup := newFixture(t)
	prepareFixture(t, setup)
	output, err := runWithInput(t, debtForm+mutationForm+cropForm, reviewArgs(setup)...)
	if err != nil {
		t.Fatalf("review = %v", err)
	}
	for _, fragment := range []string{
		"revisor-a: 3 forms pending", "[3/3] row 4", "Technical debt in open source projects",
	} {
		if !strings.Contains(output, fragment) {
			t.Fatalf("output lacks %q: %q", fragment, output)
		}
	}
	first, err := os.ReadFile(workspace(setup.out).answerPath("revisor-a", 2))
	if err != nil {
		t.Fatalf("read answer: %v", err)
	}
	if strings.TrimSpace(string(first)) != debtAnswer {
		t.Fatalf("answer = %q, want %q", first, debtAnswer)
	}

	output, err = runCommand(t, reviewArgs(setup)...)
	if err != nil || !strings.Contains(output, "revisor-a: 0 forms pending") {
		t.Fatalf("second review = %v, %q", err, output)
	}
}

func TestReviewAnswersCollectLikeRunAnswers(t *testing.T) {
	t.Parallel()

	setup := newFixture(t)
	prepareFixture(t, setup)
	if _, err := runWithInput(t, debtForm+mutationForm+cropForm, reviewArgs(setup)...); err != nil {
		t.Fatalf("review = %v", err)
	}
	_, err := runCommand(t, "run", "-out", setup.out, "-name", "revisor-b", "--", fakeReviewer(t))
	if !errors.Is(err, ErrReviewFailures) {
		t.Fatalf("run = %v, want %v", err, ErrReviewFailures)
	}
	const wantRow = "07 - Software Maintenance,09 - Software Engineering Management,,alta,divida"
	for _, name := range []string{"revisor-a", "revisor-b"} {
		collectArgs := []string{"collect", "-xlsx", setup.sheet, "-out", setup.out, "-name", name}
		if _, err = runCommand(t, collectArgs...); err != nil {
			t.Fatalf("collect %s = %v", name, err)
		}
		content, readErr := os.ReadFile(workspace(setup.out).csvPath(name))
		if readErr != nil {
			t.Fatalf("read csv: %v", readErr)
		}
		if !strings.Contains(string(content), wantRow) {
			t.Fatalf("%s csv = %q", name, content)
		}
	}
}

func TestReviewSessionStops(t *testing.T) {
	t.Parallel()

	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	testCases := []struct {
		name        string
		ctx         context.Context
		input       io.Reader
		wantErr     error
		wantPending int
		wantOutput  string
		wantFirst   string
	}{
		{
			name: "input ends", ctx: context.Background(),
			input:   strings.NewReader(debtForm + "s\n5\n"),
			wantErr: reviewer.ErrAborted, wantPending: 2, wantFirst: debtAnswer,
		},
		{
			name: "invalid answer is asked again", ctx: context.Background(),
			input:       strings.NewReader(repeatedForm + debtForm + mutationForm + cropForm),
			wantOutput:  "invalid answer: ",
			wantPending: 0, wantFirst: debtAnswer,
		},
		{
			name: "invalid answer is never written", ctx: context.Background(),
			input:   strings.NewReader(repeatedForm),
			wantErr: reviewer.ErrAborted, wantPending: 3, wantOutput: "asking row 2 again",
		},
		{
			name: "canceled", ctx: canceled, input: strings.NewReader(debtForm),
			wantErr: context.Canceled, wantPending: 3,
		},
		{
			name: "no terminal input", ctx: context.Background(),
			wantErr: reviewer.ErrNoTerminal, wantPending: 3,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			setup := newFixture(t)
			prepareFixture(t, setup)
			application := newApp(t)
			var output strings.Builder
			application.stdin, application.stdout = testCase.input, &output
			err := application.review(testCase.ctx, reviewArgs(setup)[1:])
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("review = %v, want %v", err, testCase.wantErr)
			}
			if !strings.Contains(output.String(), testCase.wantOutput) {
				t.Fatalf("output lacks %q: %q", testCase.wantOutput, output.String())
			}
			session := reviewSession{dir: workspace(setup.out), name: "revisor-a"}
			pending, pendingErr := application.pendingRows(session)
			if pendingErr != nil || len(pending) != testCase.wantPending {
				t.Fatalf("pending = %v, %v, want %d", pending, pendingErr, testCase.wantPending)
			}
			first, _ := os.ReadFile(session.dir.answerPath(session.name, 2))
			if strings.TrimSpace(string(first)) != testCase.wantFirst {
				t.Fatalf("first answer = %q, want %q", first, testCase.wantFirst)
			}
		})
	}
}

func TestReviewPrintFailures(t *testing.T) {
	t.Parallel()

	setup := newFixture(t)
	prepareFixture(t, setup)
	dir := workspace(setup.out)
	testCases := []struct {
		name    string
		run     func(application app) error
		wantErr error
	}{
		{
			name: "pending count",
			run: func(application app) error {
				_, err := application.openSession(reviewSession{dir: dir, name: "revisor-a"})
				return err
			},
			wantErr: errWriterClosed,
		},
		{
			name: "row header",
			run: func(application app) error {
				return application.reviewEach(
					context.Background(), reviewSession{dir: dir, name: "revisor-a"}, []int{2},
				)
			},
			wantErr: errWriterClosed,
		},
		{
			name: "row failure",
			run: func(application app) error {
				application.stdout = &failAfterWriter{allowed: 1}
				return application.reviewEach(
					context.Background(), reviewSession{dir: dir, name: "revisor-a"}, []int{99},
				)
			},
			wantErr: errWriterClosed,
		},
		{
			name: "invalid answer reason",
			run: func(application app) error {
				application.stdout = &failAfterWriter{allowed: 1}
				terminal := reviewer.NewTerminal(strings.NewReader(repeatedForm), io.Discard)
				session := reviewSession{dir: dir, name: "revisor-a", reviewer: terminal}
				return application.reviewEach(context.Background(), session, []int{2})
			},
			wantErr: errWriterClosed,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			application := newApp(t)
			application.stdout = closedWriter{}
			if err := testCase.run(application); !errors.Is(err, testCase.wantErr) {
				t.Fatalf("error = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}

func TestReviewFailures(t *testing.T) {
	t.Parallel()

	setup := newFixture(t)
	prepareFixture(t, setup)
	blocker := filepath.Join(setup.dir, "blocker")
	writeFile(t, blocker, "")

	testCases := []struct {
		name    string
		args    []string
		wantErr error
	}{
		{name: "bad flag", args: []string{"-nope"}},
		{name: "missing flags", args: []string{"-out", setup.out}, wantErr: ErrMissingFlags},
		{name: "answers under a file", args: []string{"-out", blocker, "-name", "x"}},
		{name: "no forms", args: []string{"-out", t.TempDir(), "-name", "x"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			_, err := runCommand(t, append([]string{"review"}, testCase.args...)...)
			if err == nil || (testCase.wantErr != nil && !errors.Is(err, testCase.wantErr)) {
				t.Fatalf("review = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}
