package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/swebok"
)

func consolidateFixture(tb testing.TB) fixture {
	tb.Helper()
	setup := newFixture(tb)
	prepareFixture(tb, setup)
	dir := workspace(setup.out)
	header := "row,ka_principal,ka_secundaria,observacao\n"
	outside := "4,,," + observationOutsideSE + "\n"
	writeFile(tb, dir.csvPath("first"), header+
		"2,07 - Software Maintenance,09 - Software Engineering Management,\n"+
		"3,05 - Software Testing,,\n"+outside)
	writeFile(tb, dir.csvPath("second"), header+
		"2,07 - Software Maintenance,,\n3,05 - Software Testing,,\n"+outside)
	return setup
}

func consolidateArgs(setup fixture, tail ...string) []string {
	args := []string{"consolidate", "-xlsx", setup.sheet, "-out", setup.out}
	return append(append(args, "-runs", "first,second"), tail...)
}

func TestConsolidate(t *testing.T) {
	t.Parallel()

	setup := consolidateFixture(t)
	args := consolidateArgs(setup, "-own", "Jo\u00e3o", "-partner", "Daniel")
	output, err := runCommand(t, args...)
	if err != nil {
		t.Fatalf("consolidate = %v", err)
	}
	for _, fragment := range []string{
		"3 studies", "aprovado: 1", "pendente: 1", "ambos rejeitam: 1",
		"Jo\u00e3o x Daniel: 1/1 same principal",
	} {
		if !strings.Contains(output, fragment) {
			t.Fatalf("output lacks %q: %q", fragment, output)
		}
	}
	table, err := readCSV(workspace(setup.out).csvPath("categorizacao"))
	if err != nil {
		t.Fatalf("read consolidation: %v", err)
	}
	const (
		decisionColumn   = 32
		comparisonColumn = 39
	)
	want := [][]string{
		{"2", debtTitle, "sim", decisionApproved, "07 - Software Maintenance", "", "mesma KA principal"},
		{"3", mutationTitle, "nao", decisionPending, "", "", "Jo\u00e3o pendente"},
		{"4", cropTitle, "nao", decisionRejected, "", "", "ambos rejeitam"},
	}
	wantHeader := []string{
		"joao_decisao", "joao_ka_principal", "joao_ka_secundaria", "joao_motivo",
		"daniel_ka_principal", "daniel_ka_secundaria", "daniel_observacao",
		"comparacao_joao_daniel",
	}
	if len(table) != len(want)+1 || !slices.Equal(table[0][decisionColumn:], wantHeader) {
		t.Fatalf("consolidation = %v", table)
	}
	for index, expected := range want {
		row := table[index+1]
		got := []string{
			row[0], row[2], row[decisionColumn-5], row[decisionColumn],
			row[decisionColumn+1], row[decisionColumn+2], row[comparisonColumn],
		}
		if strings.Join(got, "|") != strings.Join(expected, "|") {
			t.Fatalf("row %d = %v, want %v", index, got, expected)
		}
	}
}

func TestColumnName(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		input string
		want  string
	}{
		{"plain", "Daniel", "daniel"},
		{"tilde", "Jo\u00e3o", "joao"},
		{"upper accent", "\u00c9RICA", "erica"},
		{"cedilla", "Concei\u00e7\u00e3o", "conceicao"},
		{
			"every accent",
			"\u00e1\u00e0\u00e2\u00e3\u00e9\u00ea\u00ed\u00f3\u00f4\u00f5\u00fa\u00e7",
			"aaaaeeiooouc",
		},
		{"ascii kept", "ana_2", "ana_2"},
		{"space and umlaut", "Ana M\u00fcller", "ana_muller"},
		{"comma", "ACME,Ltd", "acme_ltd"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := columnName(testCase.input); got != testCase.want {
				t.Fatalf("columnName(%q) = %q, want %q", testCase.input, got, testCase.want)
			}
		})
	}
}

func TestConsolidateNames(t *testing.T) {
	t.Parallel()

	setup := consolidateFixture(t)
	output, err := runCommand(t, consolidateArgs(setup, "-own", "Ana", "-partner", "Bruno")...)
	if err != nil || !strings.Contains(output, "Ana x Bruno: 1/1 same principal") {
		t.Fatalf("consolidate = %v, %q", err, output)
	}
	table, err := readCSV(workspace(setup.out).csvPath("categorizacao"))
	if err != nil {
		t.Fatalf("read consolidation: %v", err)
	}
	for _, column := range []string{"ana_decisao", "comparacao_ana_bruno", "bruno_observacao"} {
		if !slices.Contains(table[0], column) {
			t.Fatalf("header lacks %q: %v", column, table[0])
		}
	}
	if table[2][39] != "Ana pendente" {
		t.Fatalf("comparison = %q", table[2][39])
	}
}

func TestConsolidateFailures(t *testing.T) {
	t.Parallel()

	setup := consolidateFixture(t)
	dir := workspace(setup.out)
	writeFile(t, dir.csvPath("badka"), "row,ka_principal,ka_secundaria,observacao\n2,Gardening,,\n")
	writeFile(t, dir.csvPath("nocolumn"), "row,ka_principal\n2,\n")
	noStatus := t.TempDir()
	writeFile(t, workspace(noStatus).csvPath(sourceHeuristic), "row,title\n2,x\n")
	blocked := consolidateFixture(t)
	if err := os.MkdirAll(workspace(blocked.out).csvPath("categorizacao"), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	args := func(tail ...string) []string {
		return append([]string{"-xlsx", setup.sheet, "-out", setup.out}, tail...)
	}
	testCases := []struct {
		name      string
		args      []string
		skipNames bool
		wantErr   error
	}{
		{name: "bad flag", args: []string{"-nope"}},
		{name: "missing flags", args: args(), wantErr: ErrMissingFlags},
		{
			name: "missing names", skipNames: true, wantErr: ErrMissingFlags,
			args: args("-runs", "first,second"),
		},
		{
			name: "missing partner", skipNames: true, wantErr: ErrMissingFlags,
			args: args("-runs", "first,second", "-own", "Jo\u00e3o"),
		},
		{
			name: "same name once accents are dropped", skipNames: true, wantErr: ErrSameReviewer,
			args: args("-runs", "first,second", "-own", "Jo\u00e3o", "-partner", "JOAO"),
		},
		{name: "one run", args: args("-runs", "first"), wantErr: ErrRunCount},
		{name: "unsafe run name", args: args("-runs", "first,../second"), wantErr: ErrInvalidName},
		{
			name: "missing sheet", wantErr: os.ErrNotExist,
			args: []string{
				"-xlsx", filepath.Join(noStatus, "x.xlsx"), "-out", setup.out,
				"-runs", "first,second",
			},
		},
		{
			name: "missing heuristic",
			args: []string{"-xlsx", setup.sheet, "-out", t.TempDir(), "-runs", "first,second"},
		},
		{
			name: "heuristic without pdf", wantErr: ErrMissingColumn,
			args: []string{"-xlsx", setup.sheet, "-out", noStatus, "-runs", "first,second"},
		},
		{name: "missing first run", args: args("-runs", "absent,second")},
		{name: "missing second run", args: args("-runs", "first,absent")},
		{
			name: "run without column", wantErr: ErrMissingColumn,
			args: args("-runs", "first,nocolumn"),
		},
		{name: "bad area", args: args("-runs", "first,badka"), wantErr: swebok.ErrUnknownKA},
		{
			name: "output not writable",
			args: []string{"-xlsx", blocked.sheet, "-out", blocked.out, "-runs", "first,second"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			args := append([]string{"consolidate"}, testCase.args...)
			if !testCase.skipNames {
				args = append(args, "-own", "Jo\u00e3o", "-partner", "Daniel")
			}
			_, err := runCommand(t, args...)
			if err == nil || (testCase.wantErr != nil && !errors.Is(err, testCase.wantErr)) {
				t.Fatalf("consolidate = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}

func TestConsolidateClosedOutput(t *testing.T) {
	t.Parallel()

	setup := consolidateFixture(t)
	application := newApp(t)
	application.stdout = closedWriter{}
	args := consolidateArgs(setup, "-own", "Jo\u00e3o", "-partner", "Daniel")[1:]
	err := application.consolidate(context.Background(), args)
	if !errors.Is(err, errWriterClosed) {
		t.Fatalf("consolidate = %v, want %v", err, errWriterClosed)
	}
}
