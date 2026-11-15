package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/parsifal"
)

func TestTally(t *testing.T) {
	t.Parallel()

	outcomes := []parsifal.Outcome{
		{Line: 2, ArticleID: "7", Title: "Kept", Result: parsifal.ResultUnchanged},
		{Line: 3, ArticleID: "8", Title: "Moved", Result: parsifal.ResultUpdated, Before: "Unclassified", After: "Accepted"},
		{Line: 4, Title: "Lost", Result: parsifal.ResultNotFound, Err: parsifal.ErrNoMatch},
	}
	testCases := []struct {
		name       string
		reportPath func(t *testing.T) string
		wantOutput string
		wantReport int
		wantErr    bool
	}{
		{
			"with report", func(t *testing.T) string { return filepath.Join(t.TempDir(), "report.csv") },
			"line 3\tupdated\t8\tUnclassified -> Accepted\tMoved \n" +
				"line 4\tnot-found\t\t -> \tLost " + parsifal.ErrNoMatch.Error() + "\n" +
				"not-found     1\nunchanged     1\nupdated       1\n",
			4, false,
		},
		{"without report", func(*testing.T) string { return "" }, "", 0, false},
		{
			"report directory missing",
			func(t *testing.T) string { return filepath.Join(t.TempDir(), "absent", "report.csv") },
			"", 0, true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			var output strings.Builder
			board := newTally()
			for _, outcome := range outcomes {
				if err := board.add(&output, outcome); err != nil {
					t.Fatalf("add() = %v", err)
				}
			}
			if err := board.summarize(&output); err != nil {
				t.Fatalf("summarize() = %v", err)
			}
			path := testCase.reportPath(t)
			err := board.writeReport(path)
			if (err != nil) != testCase.wantErr {
				t.Fatalf("writeReport() = %v, want error %v", err, testCase.wantErr)
			}
			if testCase.wantOutput != "" && output.String() != testCase.wantOutput {
				t.Fatalf("output = %q, want %q", output.String(), testCase.wantOutput)
			}
			if testCase.wantReport > 0 {
				assertReportLines(t, path, testCase.wantReport)
			}
		})
	}
}

func assertReportLines(t *testing.T, path string, want int) {
	t.Helper()
	report, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read report: %v", err)
	}
	if lines := strings.Count(string(report), "\n"); lines != want {
		t.Fatalf("report lines = %d, want %d", lines, want)
	}
}

func TestTallyWriteFailure(t *testing.T) {
	t.Parallel()

	failing := failingWriter{}
	testCases := []struct {
		name string
		act  func(board *tally) error
	}{
		{"add", func(board *tally) error {
			return board.add(failing, parsifal.Outcome{Result: parsifal.ResultUpdated})
		}},
		{"summarize", func(board *tally) error {
			board.counts[parsifal.ResultUpdated] = 1
			return board.summarize(failing)
		}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if err := testCase.act(newTally()); !errors.Is(err, errClosed) {
				t.Fatalf("%s() = %v, want %v", testCase.name, err, errClosed)
			}
		})
	}
}

var errClosed = errors.New("writer closed")

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errClosed }
