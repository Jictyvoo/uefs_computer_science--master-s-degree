package main

import (
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCollect(t *testing.T) {
	t.Parallel()

	setup := newFixture(t)
	dir := workspace(setup.out)
	writeFile(t, dir.answerPath("fake", 2), debtAnswer)
	writeFile(t, dir.answerPath("fake", 3), "garbage")
	writeFile(t, dir.answerPath("fake", 4), cropAnswer)

	output, err := runCommand(t, "collect", "-xlsx", setup.sheet, "-out", setup.out, "-name", "fake")
	if err != nil {
		t.Fatalf("collect = %v", err)
	}
	if !strings.Contains(output, "fake: 2 answers, 1 missing or invalid") {
		t.Fatalf("output = %q", output)
	}
	rows, err := readCSV(dir.csvPath("fake"))
	if err != nil {
		t.Fatalf("read csv: %v", err)
	}
	want := [][]string{
		answerHeader(),
		{"2", debtTitle, "10.1/a", "07 - Software Maintenance", "09 - Software Engineering Management", "", "alta", "divida"},
		{"3", mutationTitle, "10.1/b", "", "", "Sem resposta v\u00e1lida do revisor", "", ""},
		{"4", cropTitle, "", "", "", observationOutsideSE, "alta", "agronomia"},
	}
	if !slices.EqualFunc(rows, want, slices.Equal[[]string]) {
		t.Fatalf("rows = %v", rows)
	}
}

func TestCollectFailures(t *testing.T) {
	t.Parallel()

	setup := newFixture(t)
	blocker := filepath.Join(setup.dir, "blocker")
	writeFile(t, blocker, "")

	testCases := []struct {
		name    string
		args    []string
		wantErr error
	}{
		{name: "bad flag", args: []string{"-nope"}},
		{name: "missing flags", args: []string{"-out", setup.out}, wantErr: ErrMissingFlags},
		{name: "missing sheet", args: []string{"-xlsx", blocker + ".xlsx", "-out", setup.out, "-name", "x"}},
		{name: "output under a file", args: []string{"-xlsx", setup.sheet, "-out", blocker, "-name", "x"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			_, err := runCommand(t, append([]string{"collect"}, testCase.args...)...)
			if err == nil || (testCase.wantErr != nil && !errors.Is(err, testCase.wantErr)) {
				t.Fatalf("collect = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}
