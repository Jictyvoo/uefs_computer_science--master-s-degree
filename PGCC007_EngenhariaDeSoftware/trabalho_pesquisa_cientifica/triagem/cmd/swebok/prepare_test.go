package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrepare(t *testing.T) {
	t.Parallel()

	setup := newFixture(t)
	output, err := runCommand(t, "prepare", "-xlsx", setup.sheet, "-pdfs", setup.pdfs, "-out", setup.out,
		"-pdftotext", fakeConverter(t), "-excerpt", "80")
	if err != nil {
		t.Fatalf("prepare = %v", err)
	}
	if !strings.Contains(output, "3 studies: 1 with pdf text, 2 without pdf, 0 unreadable pdf, 0 pdf of another study") {
		t.Fatalf("output = %q", output)
	}
	dir := workspace(setup.out)
	form, err := os.ReadFile(dir.formPath(2))
	if err != nil {
		t.Fatalf("read form: %v", err)
	}
	for _, fragment := range []string{debtTitle, "Body about technical", dir.textPath(2)} {
		if !strings.Contains(string(form), fragment) {
			t.Fatalf("form lacks %q", fragment)
		}
	}
	rows, err := readCSV(dir.csvPath(sourceHeuristic))
	if err != nil {
		t.Fatalf("read heuristic: %v", err)
	}
	if len(rows) != 4 || rows[1][3] != string(pdfFound) || rows[1][4] != "07 - Software Maintenance" ||
		rows[3][4] != "" {
		t.Fatalf("heuristic rows = %v", rows)
	}
}

func TestPrepareUnusablePDF(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		script string
		want   string
	}{
		{"unreadable", "exit 1", "0 with pdf text, 2 without pdf, 1 unreadable pdf, 0 pdf of another study"},
		{"another study", `printf 'Crop rotation in farms' > "$4"`, "0 with pdf text, 2 without pdf, 0 unreadable pdf, 1 pdf of another study"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			setup := newFixture(t)
			output, err := runCommand(t, "prepare", "-xlsx", setup.sheet, "-pdfs", setup.pdfs, "-out", setup.out,
				"-pdftotext", writeScript(t, "pdftotext", testCase.script))
			if err != nil {
				t.Fatalf("prepare = %v", err)
			}
			if !strings.Contains(output, testCase.want) {
				t.Fatalf("output = %q", output)
			}
			form, err := os.ReadFile(workspace(setup.out).formPath(2))
			if err != nil || strings.Contains(string(form), "Full-text excerpt") {
				t.Fatalf("form keeps excerpt: %v", err)
			}
		})
	}
}

func TestPrepareFailures(t *testing.T) {
	t.Parallel()

	setup := newFixture(t)
	blocker := filepath.Join(setup.dir, "blocker")
	writeFile(t, blocker, "")
	blockedOut := filepath.Join(setup.dir, "blocked")
	if err := os.MkdirAll(workspace(blockedOut).formPath(2), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	testCases := []struct {
		name    string
		args    []string
		wantErr error
	}{
		{name: "bad flag", args: []string{"-nope"}},
		{name: "missing flags", args: []string{"-xlsx", setup.sheet}, wantErr: ErrMissingFlags},
		{name: "missing sheet", args: []string{"-xlsx", blocker + ".xlsx", "-pdfs", setup.pdfs, "-out", setup.out}},
		{name: "missing pdfs", args: []string{"-xlsx", setup.sheet, "-pdfs", blocker + "dir", "-out", setup.out}},
		{name: "output under a file", args: []string{"-xlsx", setup.sheet, "-pdfs", setup.pdfs, "-out", blocker}},
		{
			name: "form not writable",
			args: []string{"-xlsx", setup.sheet, "-pdfs", setup.pdfs, "-out", blockedOut},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			_, err := runCommand(t, append([]string{"prepare"}, testCase.args...)...)
			if err == nil || (testCase.wantErr != nil && !errors.Is(err, testCase.wantErr)) {
				t.Fatalf("prepare = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}
