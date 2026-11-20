package main

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestWorkspaceFormRows(t *testing.T) {
	t.Parallel()

	dir := workspace(t.TempDir())
	if got := filepath.Base(dir.formDir()); got != "fichas" {
		t.Fatalf("formDir() base = %q, want fichas", got)
	}
	writeFile(t, dir.formPath(12), "a")
	writeFile(t, dir.formPath(3), "b")
	writeFile(t, filepath.Join(dir.formDir(), "notes.md"), "c")
	if err := os.Mkdir(filepath.Join(dir.formDir(), "0099.md"), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	rows, err := dir.formRows()
	if err != nil {
		t.Fatalf("formRows() = %v", err)
	}
	if !slices.Equal(rows, []int{3, 12}) {
		t.Fatalf("formRows() = %v", rows)
	}

	if _, err = workspace(t.TempDir()).formRows(); err == nil {
		t.Fatal("formRows() without forms error = nil")
	}
}

func TestCSVRoundTrip(t *testing.T) {
	t.Parallel()

	blocker := filepath.Join(t.TempDir(), "file")
	writeFile(t, blocker, "")
	malformed := filepath.Join(t.TempDir(), "bad.csv")
	writeFile(t, malformed, "a,\"b\n")

	testCases := []struct {
		name     string
		write    string
		read     string
		rows     [][]string
		wantErr  bool
		wantRows int
	}{
		{name: "round trip", rows: [][]string{{"a", "b"}, {"1", "2"}}, wantRows: 2},
		{name: "write under a file", write: filepath.Join(blocker, "x", "out.csv"), wantErr: true},
		{name: "write into a directory", write: t.TempDir(), wantErr: true},
		{name: "read missing", read: filepath.Join(t.TempDir(), "absent.csv"), wantErr: true},
		{name: "read malformed", read: malformed, wantErr: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), "nested", "out.csv")
			var err error
			switch {
			case testCase.write != "":
				err = writeCSV(testCase.write, testCase.rows)
			case testCase.read != "":
				_, err = readCSV(testCase.read)
			default:
				if err = writeCSV(path, testCase.rows); err == nil {
					var rows [][]string
					rows, err = readCSV(path)
					if len(rows) != testCase.wantRows {
						t.Fatalf("readCSV() rows = %d", len(rows))
					}
				}
			}
			if (err != nil) != testCase.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, testCase.wantErr)
			}
		})
	}
}

func TestCheckName(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		input   string
		wantErr error
	}{
		{name: "plain", input: "revisor-a"},
		{name: "dots inside", input: "run.1"},
		{name: "slash", input: "a/b", wantErr: ErrInvalidName},
		{name: "backslash", input: `a\b`, wantErr: ErrInvalidName},
		{name: "parent", input: "..", wantErr: ErrInvalidName},
		{name: "parent prefix", input: "../x", wantErr: ErrInvalidName},
		{name: "absolute", input: "/tmp/x", wantErr: ErrInvalidName},
		{name: "current directory", input: ".", wantErr: ErrInvalidName},
		{name: "heuristic output", input: "heuristica", wantErr: ErrInvalidName},
		{name: "comparison output", input: "comparacao", wantErr: ErrInvalidName},
		{name: "agreement output", input: "concordancia", wantErr: ErrInvalidName},
		{name: "consolidation output", input: "categorizacao", wantErr: ErrInvalidName},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if err := checkName(testCase.input); !errors.Is(err, testCase.wantErr) {
				t.Fatalf("checkName(%q) = %v, want %v", testCase.input, err, testCase.wantErr)
			}
		})
	}
}

func TestCommandsRejectUnsafeNames(t *testing.T) {
	t.Parallel()

	setup := newFixture(t)
	prepareFixture(t, setup)
	testCases := []struct {
		name string
		args []string
	}{
		{"collect", []string{"collect", "-xlsx", setup.sheet, "-out", setup.out, "-name", "../x"}},
		{"run", []string{"run", "-out", setup.out, "-name", "a/b", "--", "true"}},
		{"review", []string{"review", "-out", setup.out, "-name", ".."}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if _, err := runCommand(t, testCase.args...); !errors.Is(err, ErrInvalidName) {
				t.Fatalf("%s = %v, want %v", testCase.name, err, ErrInvalidName)
			}
		})
	}
}
