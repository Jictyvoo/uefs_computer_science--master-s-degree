package main

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/reviewer"
)

func TestRunReviews(t *testing.T) {
	t.Parallel()

	setup := newFixture(t)
	prepareFixture(t, setup)
	command := fakeReviewer(t)
	args := []string{"run", "-out", setup.out, "-name", "fake", "-parallel", "2", "--", command}

	output, err := runCommand(t, args...)
	if !errors.Is(err, ErrReviewFailures) {
		t.Fatalf("first run = %v, want %v", err, ErrReviewFailures)
	}
	if !strings.Contains(output, "fake: 3 forms pending") ||
		!strings.Contains(output, "row 3 review form: run reviewer") {
		t.Fatalf("first output = %q", output)
	}
	answer, err := os.ReadFile(workspace(setup.out).answerPath("fake", 2))
	if err != nil || !strings.Contains(string(answer), "divida") {
		t.Fatalf("answer = %q, %v", answer, err)
	}

	output, err = runCommand(t, args...)
	if !errors.Is(err, ErrReviewFailures) || !strings.Contains(output, "fake: 1 forms pending") {
		t.Fatalf("second run = %v, %q", err, output)
	}
}

func TestRunReviewsInvalidAnswer(t *testing.T) {
	t.Parallel()

	setup := newFixture(t)
	prepareFixture(t, setup)
	_, err := runCommand(t, "run", "-out", setup.out, "-name", "fake", "--",
		writeScript(t, "reviewer", "cat > /dev/null; echo 'no json here'"))
	if !errors.Is(err, ErrReviewFailures) {
		t.Fatalf("run = %v, want %v", err, ErrReviewFailures)
	}
}

func TestRunReviewsCanceled(t *testing.T) {
	t.Parallel()

	setup := newFixture(t)
	prepareFixture(t, setup)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var output strings.Builder
	args := []string{
		"run", "-out", setup.out, "-name", "fake", "-parallel", "1", "--", fakeReviewer(t),
	}
	err := run(ctx, args, nil, &output)
	if !errors.Is(err, ErrReviewFailures) {
		t.Fatalf("run = %v, want %v", err, ErrReviewFailures)
	}
}

func TestRunReviewsFailures(t *testing.T) {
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
		{
			name:    "bad parallel",
			args:    []string{"-out", setup.out, "-name", "x", "-parallel", "0"},
			wantErr: ErrMissingFlags,
		},
		{
			name:    "no command",
			args:    []string{"-out", setup.out, "-name", "x"},
			wantErr: ErrMissingCommand,
		},
		{name: "answers under a file", args: []string{"-out", blocker, "-name", "x", "--", "true"}},
		{name: "no forms", args: []string{"-out", t.TempDir(), "-name", "x", "--", "true"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			_, err := runCommand(t, append([]string{"run"}, testCase.args...)...)
			if err == nil || (testCase.wantErr != nil && !errors.Is(err, testCase.wantErr)) {
				t.Fatalf("run = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}

type stubReviewer struct {
	answer []byte
	err    error
}

func (stub stubReviewer) Review(context.Context, reviewer.Form) ([]byte, error) {
	return stub.answer, stub.err
}

var errStubFailed = errors.New("stub failed")

func TestAppReviewRow(t *testing.T) {
	t.Parallel()

	setup := newFixture(t)
	prepareFixture(t, setup)
	application := newApp(t)
	dir := workspace(setup.out)
	for _, name := range []string{"valid", "invalid", "partial", "aborted"} {
		if err := os.MkdirAll(filepath.Dir(dir.answerPath(name, 0)), 0o750); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
	}
	if err := os.MkdirAll(dir.answerPath("blocked", 2), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	testCases := []struct {
		name       string
		session    reviewSession
		row        int
		wantErr    error
		wantAnswer string
		wantFile   bool
	}{
		{
			name:    "missing form",
			session: reviewSession{dir: dir, name: "stub", reviewer: stubReviewer{}},
			row:     99,
			wantErr: fs.ErrNotExist,
		},
		{
			name: "answer not writable",
			session: reviewSession{
				dir:      dir,
				name:     "blocked",
				reviewer: stubReviewer{answer: []byte(debtAnswer)},
			},
			row:     2,
			wantErr: syscall.EISDIR,
		},
		{
			name: "valid answer",
			session: reviewSession{
				dir:      dir,
				name:     "valid",
				reviewer: stubReviewer{answer: []byte(debtAnswer)},
			},
			row:        2,
			wantAnswer: debtAnswer,
			wantFile:   true,
		},
		{
			name: "invalid answer is kept",
			session: reviewSession{
				dir:      dir,
				name:     "invalid",
				reviewer: stubReviewer{answer: []byte("no json")},
			},
			row:        2,
			wantErr:    reviewer.ErrNoAnswer,
			wantAnswer: "no json",
			wantFile:   true,
		},
		{
			name: "partial answer is kept on failure",
			session: reviewSession{
				dir:      dir,
				name:     "partial",
				reviewer: stubReviewer{answer: []byte("half"), err: errStubFailed},
			},
			row:        2,
			wantErr:    errStubFailed,
			wantAnswer: "half",
			wantFile:   true,
		},
		{
			name: "no answer writes no file",
			session: reviewSession{
				dir:      dir,
				name:     "aborted",
				reviewer: stubReviewer{err: reviewer.ErrAborted},
			},
			row:     2,
			wantErr: reviewer.ErrAborted,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			err := application.reviewRow(context.Background(), testCase.session, testCase.row)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("reviewRow() = %v, want %v", err, testCase.wantErr)
			}
			content, readErr := os.ReadFile(dir.answerPath(testCase.session.name, testCase.row))
			if testCase.wantFile != (readErr == nil) || string(content) != testCase.wantAnswer {
				t.Fatalf("answer file = %q, %v", content, readErr)
			}
		})
	}
}

func TestRunReviewsSendsAnswerFormat(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		marker string
	}{
		{name: "answer heading", marker: "## Answer"},
		{name: "answer keys", marker: `"justificativa"`},
		{name: "no file changes", marker: "must not modify any file"},
		{name: "empty areas outside software engineering", marker: "are empty strings"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			setup := newFixture(t)
			prepareFixture(t, setup)
			command := writeScript(t, "reviewer", `case "$(cat)" in
  *'`+testCase.marker+`'*) echo '`+cropAnswer+`' ;;
  *) echo 'format missing' >&2; exit 5 ;;
esac`)
			output, err := runCommand(t, "run", "-out", setup.out, "-name", "fake", "--", command)
			if err != nil {
				t.Fatalf("run = %v, %q", err, output)
			}
		})
	}
}

func TestRunReviewsProgressLines(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want string
	}{
		{
			name: "failure with stderr",
			body: "cat >/dev/null; echo boom >&2; exit 4",
			want: "exit status 4; boom",
		},
		{name: "failure without stderr", body: "cat >/dev/null; exit 7", want: "exit status 7 ("},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			setup := newFixture(t)
			prepareFixture(t, setup)
			output, err := runCommand(t, "run", "-out", setup.out, "-name", "fake", "--",
				writeScript(t, "reviewer", testCase.body))
			if !errors.Is(err, ErrReviewFailures) {
				t.Fatalf("run = %v, want %v", err, ErrReviewFailures)
			}
			for line := range strings.SplitSeq(strings.TrimSpace(output), "\n") {
				isProgress := strings.HasPrefix(line, "[") ||
					strings.HasSuffix(line, "forms pending")
				if !isProgress {
					t.Fatalf("line %q is not a progress line: %q", line, output)
				}
			}
			if !strings.Contains(output, testCase.want) {
				t.Fatalf("output lacks %q: %q", testCase.want, output)
			}
		})
	}
}
