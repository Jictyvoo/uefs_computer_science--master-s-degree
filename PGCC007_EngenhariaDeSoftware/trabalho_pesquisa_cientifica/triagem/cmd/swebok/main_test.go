package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/spreadsheet/spreadsheettest"
)

const (
	principalHeader = "Categoria SWEBOK v4 (KA principal)"
	secondaryHeader = "Categoria SWEBOK v4 (KA secund\u00e1ria)"
	debtTitle       = "Technical debt in open source projects: a systematic mapping study"
	mutationTitle   = "Mutation testing: a mapping study"
	cropTitle       = "Crop yields"
	debtAnswer      = `{"engenharia_de_software":true,"principal":"07 - Software Maintenance",` +
		`"secundaria":"09 - Software Engineering Management","confianca":"alta","justificativa":"divida"}`
	cropAnswer = `{"engenharia_de_software":false,"principal":"","secundaria":"","confianca":"alta",` +
		`"justificativa":"agronomia"}`
)

var errWriterClosed = errors.New("writer closed")

type closedWriter struct{}

func (closedWriter) Write([]byte) (int, error) {
	return 0, errWriterClosed
}

type failAfterWriter struct{ allowed int }

func (writer *failAfterWriter) Write(chunk []byte) (int, error) {
	if writer.allowed == 0 {
		return 0, errWriterClosed
	}
	writer.allowed--
	return len(chunk), nil
}

type fixture struct {
	dir   string
	sheet string
	pdfs  string
	out   string
}

func newFixture(tb testing.TB) fixture {
	tb.Helper()
	dir := tb.TempDir()
	setup := fixture{
		dir:   dir,
		sheet: filepath.Join(dir, "consenso.xlsx"),
		pdfs:  filepath.Join(dir, "pdfs"),
		out:   filepath.Join(dir, "out"),
	}
	spreadsheettest.WriteTable(tb, setup.sheet, [][]string{
		{"title", "doi", "year", "abstract", principalHeader, secondaryHeader, "Observa\u00e7\u00e3o"},
		{debtTitle, "10.1/a", "2024", "We map technical debt.", "07 - Software Maintenance", "09 - Software Engineering Management"},
		{mutationTitle, "10.1/b", "2023", "Mutation testing and test generation.", "05 - Software Testing"},
		{cropTitle, "", "2020", "Farming.", "", "", "N\u00e3o \u00e9 da Engenharia de software"},
	})
	if err := os.Mkdir(setup.pdfs, 0o750); err != nil {
		tb.Fatalf("mkdir pdfs: %v", err)
	}
	writeFile(tb, filepath.Join(setup.pdfs, "Technical_debt_in_open_source_projects_10.1_a.pdf"), "")
	return setup
}

func writeFile(tb testing.TB, path, content string) {
	tb.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		tb.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		tb.Fatalf("write file: %v", err)
	}
}

func writeScript(tb testing.TB, name, body string) string {
	tb.Helper()
	path := filepath.Join(tb.TempDir(), name)
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o700); err != nil {
		tb.Fatalf("write script: %v", err)
	}
	return path
}

func fakeConverter(tb testing.TB) string {
	tb.Helper()
	return writeScript(tb, "pdftotext", `printf 'Technical debt in open source projects\nBody about technical debt and refactoring.\nReferences\n' > "$4"`)
}

func fakeReviewer(tb testing.TB) string {
	tb.Helper()
	return writeScript(tb, "reviewer", `input=$(cat)
case "$input" in
  *"Title: Technical debt"*) echo 'thinking {"x":1}'; echo '`+debtAnswer+`' ;;
  *"Title: Crop"*) echo '`+cropAnswer+`' ;;
  *) echo 'boom' >&2; exit 4 ;;
esac`)
}

func runCommand(tb testing.TB, args ...string) (string, error) {
	tb.Helper()
	return runWithInput(tb, "", args...)
}

func runWithInput(tb testing.TB, input string, args ...string) (string, error) {
	tb.Helper()
	var output strings.Builder
	err := run(context.Background(), args, strings.NewReader(input), &output)
	return output.String(), err
}

func prepareFixture(tb testing.TB, setup fixture) {
	tb.Helper()
	if _, err := runCommand(tb, "prepare", "-xlsx", setup.sheet, "-pdfs", setup.pdfs, "-out", setup.out,
		"-pdftotext", fakeConverter(tb)); err != nil {
		tb.Fatalf("prepare = %v", err)
	}
}

func TestRun(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		args    []string
		wantErr error
	}{
		{"no command", nil, ErrUnknownCommand},
		{"unknown command", []string{"publish"}, ErrUnknownCommand},
		{"known command with missing flags", []string{"collect"}, ErrMissingFlags},
		{"review with missing flags", []string{"review"}, ErrMissingFlags},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if _, err := runCommand(t, testCase.args...); !errors.Is(err, testCase.wantErr) {
				t.Fatalf("run() = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}

func TestAppPrintf(t *testing.T) {
	t.Parallel()

	application := app{stdout: closedWriter{}}
	if err := application.printf("x"); !errors.Is(err, errWriterClosed) {
		t.Fatalf("printf() = %v, want %v", err, errWriterClosed)
	}
}

func TestShutdownSignals(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		ignored map[os.Signal]bool
		want    []os.Signal
	}{
		{
			name: "hangup watched by default",
			want: []os.Signal{os.Interrupt, syscall.SIGTERM, syscall.SIGHUP},
		},
		{
			name:    "hangup left alone when ignored",
			ignored: map[os.Signal]bool{syscall.SIGHUP: true},
			want:    []os.Signal{os.Interrupt, syscall.SIGTERM},
		},
		{
			name:    "other ignored signals do not matter",
			ignored: map[os.Signal]bool{syscall.SIGPIPE: true},
			want:    []os.Signal{os.Interrupt, syscall.SIGTERM, syscall.SIGHUP},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			isIgnored := func(signalValue os.Signal) bool { return testCase.ignored[signalValue] }
			got := shutdownSignals(isIgnored)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("shutdownSignals() = %v, want %v", got, testCase.want)
			}
		})
	}
}
