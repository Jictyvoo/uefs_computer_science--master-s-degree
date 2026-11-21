package main

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/swebok"
)

func TestCompare(t *testing.T) {
	t.Parallel()

	setup := newFixture(t)
	prepareFixture(t, setup)
	dir := workspace(setup.out)
	writeFile(t, dir.answerPath("fake", 2), debtAnswer)
	writeFile(t, dir.answerPath("fake", 4), cropAnswer)
	if _, err := runCommand(t, "collect", "-xlsx", setup.sheet, "-out", setup.out, "-name", "fake"); err != nil {
		t.Fatalf("collect = %v", err)
	}

	output, err := runCommand(t, "compare", "-xlsx", setup.sheet, "-out", setup.out, "-runs", "fake, ,")
	if err != nil {
		t.Fatalf("compare = %v", err)
	}
	for _, fragment := range []string{"planilha x heuristica", "planilha x fake: 1/1 same principal", "heuristica x fake"} {
		if !strings.Contains(output, fragment) {
			t.Fatalf("output lacks %q: %q", fragment, output)
		}
	}
	table, err := readCSV(dir.csvPath("comparacao"))
	if err != nil {
		t.Fatalf("read comparison: %v", err)
	}
	if len(table) != 4 || len(table[0]) != 10 || table[1][7] != "07 - Software Maintenance" {
		t.Fatalf("comparison = %v", table)
	}
	agreements, err := readCSV(dir.csvPath("concordancia"))
	if err != nil || len(agreements) != 4 {
		t.Fatalf("agreements = %v, %v", agreements, err)
	}
}

func TestCompareFailures(t *testing.T) {
	t.Parallel()

	setup := newFixture(t)
	prepareFixture(t, setup)
	dir := workspace(setup.out)
	writeFile(t, dir.csvPath("nocolumn"), "row,title\n2,x\n")
	writeFile(t, dir.csvPath("empty"), "")
	writeFile(t, dir.csvPath("badrow"), "row,ka_principal,ka_secundaria\nx,,\n")
	writeFile(t, dir.csvPath("badka"), "row,ka_principal,ka_secundaria\n2,Gardening,\n")
	noHeuristic := t.TempDir()

	testCases := []struct {
		name    string
		args    []string
		wantErr error
	}{
		{name: "bad flag", args: []string{"-nope"}},
		{name: "missing flags", args: []string{"-out", setup.out}, wantErr: ErrMissingFlags},
		{name: "missing sheet", args: []string{"-xlsx", filepath.Join(noHeuristic, "x.xlsx"), "-out", setup.out}},
		{name: "missing heuristic", args: []string{"-xlsx", setup.sheet, "-out", noHeuristic}},
		{name: "missing run", args: []string{"-xlsx", setup.sheet, "-out", setup.out, "-runs", "absent"}},
		{name: "missing column", args: []string{"-xlsx", setup.sheet, "-out", setup.out, "-runs", "nocolumn"}, wantErr: ErrMissingColumn},
		{name: "empty csv", args: []string{"-xlsx", setup.sheet, "-out", setup.out, "-runs", "empty"}, wantErr: ErrMissingColumn},
		{name: "bad row", args: []string{"-xlsx", setup.sheet, "-out", setup.out, "-runs", "badrow"}},
		{name: "bad area", args: []string{"-xlsx", setup.sheet, "-out", setup.out, "-runs", "badka"}, wantErr: swebok.ErrUnknownKA},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			_, err := runCommand(t, append([]string{"compare"}, testCase.args...)...)
			if err == nil || (testCase.wantErr != nil && !errors.Is(err, testCase.wantErr)) {
				t.Fatalf("compare = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}

func TestAppComparisonRows(t *testing.T) {
	t.Parallel()

	application := newApp(t)
	studies := []study{{dossier: swebok.Dossier{Row: 2, Title: "A"}}, {dossier: swebok.Dossier{Row: 3, Title: "B"}}}
	sources := []source{
		{name: "one", aligned: []swebok.Categorization{{Principal: 7, Secondary: 9}, {Principal: 5}}},
		{name: "two", aligned: []swebok.Categorization{{Principal: 7}, {Principal: 4}}},
	}
	rows := application.comparisonRows(studies, sources)

	testCases := []struct {
		name   string
		row    int
		column int
		want   string
	}{
		{"header", 0, 3, "one_principal"},
		{"label", 1, 4, "09 - Software Engineering Management"},
		{"empty label", 1, 6, ""},
		{"unanimous", 1, 7, "true"},
		{"divergent", 2, 7, "false"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := rows[testCase.row][testCase.column]; got != testCase.want {
				t.Fatalf("rows[%d][%d] = %q, want %q", testCase.row, testCase.column, got, testCase.want)
			}
		})
	}
}

func TestAppWriteAgreementsFailures(t *testing.T) {
	t.Parallel()

	sources := []source{{name: "one"}, {name: "two"}}
	application := newApp(t)
	application.stdout = closedWriter{}
	if err := application.writeAgreements(workspace(t.TempDir()), sources); !errors.Is(err, errWriterClosed) {
		t.Fatalf("writeAgreements() = %v, want %v", err, errWriterClosed)
	}
}
