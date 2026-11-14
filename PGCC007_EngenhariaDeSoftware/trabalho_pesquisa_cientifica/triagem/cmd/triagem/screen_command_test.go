package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/reviewer"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening"
)

const acceptedHigh = "1\n1\nmapeamento\n"

type savedVerdict struct {
	row        string
	role       screening.Role
	status     screening.Status
	criterion  screening.CriterionCode
	confidence screening.Confidence
	rationale  string
	reviewer   string
}

func writeScript(tb testing.TB, body string) string {
	tb.Helper()
	path := filepath.Join(tb.TempDir(), "reviewer.sh")
	if err := os.WriteFile(path, []byte(body+"\n"), 0o600); err != nil {
		tb.Fatalf("write script: %v", err)
	}
	return path
}

func storedRows(tb testing.TB, configPath string) []string {
	tb.Helper()
	entries, err := os.ReadDir(filepath.Join(filepath.Dir(configPath), "dados"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		tb.Fatalf("list decisions: %v", err)
	}
	rows := make([]string, 0, len(entries))
	for _, entry := range entries {
		rows = append(rows, strings.TrimSuffix(entry.Name(), ".json"))
	}
	slices.Sort(rows)
	return rows
}

func savedOf(t *testing.T, configPath string, want savedVerdict) savedVerdict {
	t.Helper()
	verdict := readRecord(t, configPath, want.row).Verdict(want.role)
	if verdict.DecidedAt.IsZero() {
		t.Fatalf("row %s %s verdict has no decision time", want.row, want.role)
	}
	return savedVerdict{
		row: want.row, role: want.role, status: verdict.Status, criterion: verdict.Criterion,
		confidence: verdict.Confidence, rationale: verdict.Rationale, reviewer: verdict.Reviewer,
	}
}

type screenCase struct {
	name        string
	setup       [][]string
	input       string
	script      string
	args        []string
	wantErr     error
	wantMessage string
	wantAny     bool
	wantOutput  []string
	wantRows    []string
	wantSaved   []savedVerdict
}

func recordRow(row string) []string {
	return []string{"record", "-row", row, "-status", "accepted", "-confidence", "high", "-rationale", "a"}
}

func runScreenCases(t *testing.T, testCases []screenCase) {
	t.Helper()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			configPath := newFixture(t)
			for _, step := range testCase.setup {
				if _, err := runCommand(t, configPath, step...); err != nil {
					t.Fatalf("setup %v = %v", step, err)
				}
			}
			args := testCase.args
			if testCase.script != "" {
				args = append(slices.Clone(args), "--", "sh", writeScript(t, testCase.script))
			}
			output, err := runWithInput(t, configPath, testCase.input, args...)
			testCase.assertError(t, err)
			for _, fragment := range testCase.wantOutput {
				if !strings.Contains(output, fragment) {
					t.Fatalf("output misses %q:\n%s", fragment, output)
				}
			}
			if got := storedRows(t, configPath); !slices.Equal(got, testCase.wantRows) {
				t.Fatalf("stored rows = %v, want %v", got, testCase.wantRows)
			}
			for _, want := range testCase.wantSaved {
				if got := savedOf(t, configPath, want); got != want {
					t.Fatalf("saved verdict = %+v, want %+v", got, want)
				}
			}
		})
	}
}

func (testCase screenCase) assertError(tb testing.TB, err error) {
	tb.Helper()
	switch {
	case testCase.wantAny:
		if err == nil {
			tb.Fatal("screen = nil, want an error")
		}
	case testCase.wantMessage != "":
		if err == nil || !strings.Contains(err.Error(), testCase.wantMessage) {
			tb.Fatalf("screen = %v, want message %q", err, testCase.wantMessage)
		}
	case !errors.Is(err, testCase.wantErr):
		tb.Fatalf("screen = %v, want %v", err, testCase.wantErr)
	}
}

func TestScreen(t *testing.T) {
	t.Parallel()

	const (
		langMedium  = "2\n2\noutro idioma\n"
		acceptedLow = "1\n3\ndescricao curta\n"
	)
	testCases := []screenCase{
		{
			name: "every pending row", input: acceptedHigh + langMedium + acceptedLow,
			args:       []string{"screen", "-reviewer", "revisor-a"},
			wantOutput: []string{"Mapping study", "Decision", "screened 3 of 3 rows"},
			wantRows:   []string{"3", "4", "5"},
			wantSaved: []savedVerdict{
				{"3", screening.RoleInitial, screening.StatusAccepted, "", screening.ConfidenceHigh, "mapeamento", "revisor-a"},
				{"4", screening.RoleInitial, screening.StatusRejected, "lang", screening.ConfidenceMedium, "outro idioma", "revisor-a"},
				{"5", screening.RoleInitial, screening.StatusAccepted, "", screening.ConfidenceLow, "descricao curta", "revisor-a"},
			},
		},
		{
			name: "terminal never shows the answer block", input: acceptedHigh,
			args:       []string{"screen", "-reviewer", "revisor-a", "-row", "3"},
			wantOutput: []string{"- lang", "screened 1 of 1 rows"},
			wantRows:   []string{"3"},
		},
		{
			name: "invalid choice is asked again", input: "9\n" + acceptedHigh,
			args:       []string{"screen", "-reviewer", "revisor-a", "-row", "3"},
			wantOutput: []string{"choose a number from 1 to 3", "screened 1 of 1 rows"},
			wantRows:   []string{"3"},
			wantSaved: []savedVerdict{
				{"3", screening.RoleInitial, screening.StatusAccepted, "", screening.ConfidenceHigh, "mapeamento", "revisor-a"},
			},
		},
		{
			name: "end of input stops after the saved rows", input: acceptedHigh + "2\n",
			args:       []string{"screen", "-reviewer", "revisor-a"},
			wantOutput: []string{"\nscreened 1 of 3 rows"},
			wantRows:   []string{"3"},
			wantSaved: []savedVerdict{
				{"3", screening.RoleInitial, screening.StatusAccepted, "", screening.ConfidenceHigh, "mapeamento", "revisor-a"},
			},
		},
		{
			name:       "empty input saves nothing",
			args:       []string{"screen", "-reviewer", "revisor-a"},
			wantOutput: []string{"screened 0 of 3 rows"},
		},
		{
			name: "row screens only that row", input: langMedium,
			args:       []string{"screen", "-reviewer", "revisor-a", "-row", "4"},
			wantOutput: []string{"Tool paper", "screened 1 of 1 rows"},
			wantRows:   []string{"4"},
			wantSaved: []savedVerdict{
				{"4", screening.RoleInitial, screening.StatusRejected, "lang", screening.ConfidenceMedium, "outro idioma", "revisor-a"},
			},
		},
		{
			name: "revision keeps the initial verdict", setup: [][]string{recordRow("3")}, input: langMedium,
			args:     []string{"screen", "-reviewer", "revisor-b", "-role", "revision", "-row", "3"},
			wantRows: []string{"3"},
			wantSaved: []savedVerdict{
				{"3", screening.RoleInitial, screening.StatusAccepted, "", screening.ConfidenceHigh, "a", ""},
				{"3", screening.RoleRevision, screening.StatusRejected, "lang", screening.ConfidenceMedium, "outro idioma", "revisor-b"},
			},
		},
	}
	runScreenCases(t, testCases)
}

func TestScreenArguments(t *testing.T) {
	t.Parallel()

	testCases := []screenCase{
		{
			name: "row already decided", setup: [][]string{recordRow("3")},
			args:     []string{"screen", "-reviewer", "revisor-a", "-row", "3"},
			wantErr:  ErrAlreadyDecided,
			wantRows: []string{"3"},
		},
		{
			name: "row outside the range", args: []string{"screen", "-reviewer", "revisor-a", "-row", "9"},
			wantErr: ErrRowOutOfRange,
		},
		{name: "missing reviewer", args: []string{"screen"}, wantErr: ErrMissingReviewer},
		{name: "blank reviewer", args: []string{"screen", "-reviewer", "  \t"}, wantErr: ErrMissingReviewer},
		{
			name: "unknown role", args: []string{"screen", "-reviewer", "revisor-a", "-role", "boss"},
			wantErr: screening.ErrUnknownRole,
		},
		{
			name:    "unexpected positional argument",
			args:    []string{"screen", "-reviewer", "revisor-a", "extra"},
			wantErr: ErrUnexpectedArgument,
		},
		{name: "unknown flag", args: []string{"screen", "-color", "red"}, wantAny: true},
		{name: "invalid timeout", args: []string{"screen", "-reviewer", "revisor-a", "-timeout", "soon"}, wantAny: true},
		{
			name: "nothing pending", args: []string{"screen", "-reviewer", "revisor-a"},
			setup:    [][]string{recordRow("3"), recordRow("4"), recordRow("5")},
			wantErr:  ErrNothingPending,
			wantRows: []string{"3", "4", "5"},
		},
	}
	runScreenCases(t, testCases)
}

func TestScreenExternal(t *testing.T) {
	t.Parallel()

	failingScript := "cat >/dev/null; echo boom >&2; exit 3"
	testCases := []screenCase{
		{
			name: "every pending row", script: "cat >/dev/null; echo '" + acceptedAnswer + "'",
			args:       []string{"screen", "-reviewer", "revisor-c"},
			wantOutput: []string{"screened 3 of 3 rows"},
			wantRows:   []string{"3", "4", "5"},
			wantSaved: []savedVerdict{
				{"3", screening.RoleInitial, screening.StatusAccepted, "", screening.ConfidenceHigh, "externo", "revisor-c"},
				{"5", screening.RoleInitial, screening.StatusAccepted, "", screening.ConfidenceHigh, "externo", "revisor-c"},
			},
		},
		{
			name: "form with the answer block goes to stdin", script: `form=$(cat); echo "$form" | grep -q "Tool paper" && echo "$form" | grep -q "As one JSON object" && echo '` + acceptedAnswer + `'`,
			args:       []string{"screen", "-reviewer", "revisor-c", "-role", "proposal", "-row", "4"},
			wantOutput: []string{"row 4: Accepted  [proposal]"},
			wantRows:   []string{"4"},
			wantSaved: []savedVerdict{
				{"4", screening.RoleProposal, screening.StatusAccepted, "", screening.ConfidenceHigh, "externo", "revisor-c"},
			},
		},
		{
			name: "command fails", script: failingScript,
			args: []string{"screen", "-reviewer", "revisor-c", "-row", "3"}, wantMessage: "boom",
		},
		{
			name:        "command stops the session at the first failure",
			script:      `if grep -q "Mapping study"; then echo '` + acceptedAnswer + `'; else echo broken >&2; exit 1; fi`,
			args:        []string{"screen", "-reviewer", "revisor-c"},
			wantMessage: "broken",
			wantRows:    []string{"3"},
			wantSaved: []savedVerdict{
				{"3", screening.RoleInitial, screening.StatusAccepted, "", screening.ConfidenceHigh, "externo", "revisor-c"},
			},
		},
		{
			name: "command prints no json", script: "cat >/dev/null; echo nothing",
			args: []string{"screen", "-reviewer", "revisor-c", "-row", "3"}, wantErr: reviewer.ErrNoAnswer,
		},
		{
			name:    "answer with an unknown criterion",
			script:  `cat >/dev/null; echo '{"decisao":"short","confianca":"high","justificativa":"x"}'`,
			args:    []string{"screen", "-reviewer", "revisor-c", "-row", "3"},
			wantErr: screening.ErrUnknownCriterion,
		},
		{
			name: "command exceeds the timeout", script: "cat >/dev/null; sleep 30",
			args:    []string{"screen", "-reviewer", "revisor-c", "-row", "3", "-timeout", "50ms"},
			wantErr: context.DeadlineExceeded,
		},
		{
			name: "command missing after the separator",
			args: []string{"screen", "-reviewer", "revisor-c", "--"}, wantErr: reviewer.ErrNoCommand,
		},
		{
			name: "command not found",
			args: []string{"screen", "-reviewer", "revisor-c", "-row", "3", "--", "/nonexistent/reviewer"}, wantAny: true,
		},
	}
	runScreenCases(t, testCases)
}

type interruptingReader struct {
	remaining *strings.Reader
	cancel    context.CancelFunc
}

func (reader interruptingReader) Read(buffer []byte) (int, error) {
	count, err := reader.remaining.Read(buffer)
	if errors.Is(err, io.EOF) {
		reader.cancel()
	}
	return count, err
}

func TestScreenInterrupted(t *testing.T) {
	t.Parallel()

	configPath := newFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	stdin := interruptingReader{remaining: strings.NewReader(acceptedHigh), cancel: cancel}
	output, err := runContext(ctx, t, configPath, stdin, "screen", "-reviewer", "revisor-a")
	if !errors.Is(err, ErrInterrupted) {
		t.Fatalf("screen = %v, want %v", err, ErrInterrupted)
	}
	if !strings.Contains(output, "\nscreened 1 of 3 rows") {
		t.Fatalf("output = %q", output)
	}
	if got := storedRows(t, configPath); !slices.Equal(got, []string{"3"}) {
		t.Fatalf("stored rows = %v, want [3]", got)
	}
}

func TestScreenCancelledBeforeStart(t *testing.T) {
	t.Parallel()

	configPath := newFixture(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	output, err := runContext(ctx, t, configPath, strings.NewReader(acceptedHigh), "screen", "-reviewer", "revisor-a")
	if !errors.Is(err, ErrInterrupted) || !strings.Contains(output, "screened 0 of 3 rows") {
		t.Fatalf("screen = %q, %v; want %v with nothing saved", output, err, ErrInterrupted)
	}
	if got := storedRows(t, configPath); len(got) != 0 {
		t.Fatalf("stored rows = %v, want none", got)
	}
}
