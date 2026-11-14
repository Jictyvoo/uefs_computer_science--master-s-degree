package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/spreadsheet/spreadsheettest"
)

func recordAll(t *testing.T, configPath string) {
	t.Helper()
	steps := [][]string{
		{"record", "-row", "3", "-status", "accepted", "-confidence", "high", "-rationale", "a", "-comment", "SLR com survey"},
		{"record", "-row", "4", "-status", "rejected", "-criterion", "not-secondary", "-confidence", "low", "-rationale", "b"},
		{"record", "-row", "5", "-status", "rejected", "-criterion", "lang", "-confidence", "medium", "-rationale", "c"},
	}
	for _, step := range steps {
		if _, err := runCommand(t, configPath, step...); err != nil {
			t.Fatalf("%v = %v", step, err)
		}
	}
}

func TestReview(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name           string
		args           []string
		wantDoubts     int
		wantValidation int
		wantErr        error
	}{
		{"default sample", []string{"review"}, 1, 2, nil},
		{"one sample", []string{"review", "-sample", "1", "-seed", "9"}, 1, 1, nil},
		{"negative sample", []string{"review", "-sample", "-1"}, 0, 0, ErrNegativeSample},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			configPath := newFixture(t)
			recordAll(t, configPath)
			output, err := runCommand(t, configPath, testCase.args...)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("review = %v, want %v", err, testCase.wantErr)
			}
			if err != nil {
				return
			}
			var queue screening.ReviewQueue
			if err = json.Unmarshal([]byte(output), &queue); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if len(queue.Doubts) != testCase.wantDoubts || len(queue.Validation) != testCase.wantValidation {
				t.Fatalf("queue = %+v", queue)
			}
		})
	}
}

func TestExportFiles(t *testing.T) {
	t.Parallel()

	configPath := newFixture(t)
	recordAll(t, configPath)
	if _, err := runCommand(t, configPath, "export"); err != nil {
		t.Fatalf("export = %v", err)
	}
	columns, err := os.ReadFile(filepath.Join(filepath.Dir(configPath), "saida", "colunas_status_criterio.tsv"))
	if err != nil {
		t.Fatalf("read tsv: %v", err)
	}
	want := "Accepted\t\tSLR com survey\nRejected\tNao e um estudo secundario\t\nRejected\tNao esta em ingles\t\n"
	if string(columns) != want {
		t.Fatalf("tsv = %q, want %q", columns, want)
	}
	choices, err := os.ReadFile(filepath.Join(filepath.Dir(configPath), "saida", "escolhas.csv"))
	if err != nil {
		t.Fatalf("read choices: %v", err)
	}
	if !strings.Contains(string(choices), "\n3,,10.1/a,,Mapping study,,,,,,1--12,,,,,We map SE.,Accepted,,SLR com survey\n") {
		t.Fatalf("choices = %q", choices)
	}
}

func TestExportOutputBlocked(t *testing.T) {
	t.Parallel()

	configPath := newFixture(t)
	if err := os.WriteFile(filepath.Join(filepath.Dir(configPath), "saida"), nil, 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	if _, err := runCommand(t, configPath, "export"); err == nil {
		t.Fatal("export = nil, want output error")
	}
}

func TestCompare(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		args    func(dir string) []string
		want    string
		wantErr error
		wantAny bool
	}{
		{
			name: "partner sheet",
			args: func(dir string) []string { return []string{"compare", "-partner", filepath.Join(dir, "partner.xlsx")} },
			want: "paired 2, unmatched 1, status agreement 1",
		},
		{name: "no partner", args: func(string) []string { return []string{"compare"} }, wantErr: ErrMissingPartner},
		{
			name:    "partner missing",
			args:    func(dir string) []string { return []string{"compare", "-partner", filepath.Join(dir, "nope.xlsx")} },
			wantAny: true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			configPath := newFixture(t)
			dir := filepath.Dir(configPath)
			recordAll(t, configPath)
			spreadsheettest.WriteArticles(t, filepath.Join(dir, "partner.xlsx"), []spreadsheettest.Row{
				{DOI: "10.1/a", Status: "Rejected", Criterion: "Nao esta em ingles"},
				{DOI: "10.1/b", Status: "Rejected", Criterion: "Nao e um estudo secundario"},
				{DOI: "10.1/c", Status: "Unclassified"},
			})
			output, err := runCommand(t, configPath, testCase.args(dir)...)
			if testCase.wantAny {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("compare = %v, want %v", err, testCase.wantErr)
			}
			if !strings.Contains(output, testCase.want) {
				t.Fatalf("output = %q, want %q", output, testCase.want)
			}
			if testCase.want == "" {
				return
			}
			outputs := []struct{ file, want string }{
				{"divergencias.csv", "\n3,,10.1/a,Mapping study,Accepted,,Rejected,Nao esta em ingles,Accepted,\n"},
				{"comparacao.csv", "\n3,,10.1/a,Mapping study,Accepted,Rejected,Diverge,,Nao esta em ingles,-,Precisa consenso,,,\n"},
				{"comparacao.csv", "\n5,,10.1/c,Third,Rejected,,Pendente,Nao esta em ingles,,-,Aguardando,,,\n"},
			}
			for _, expected := range outputs {
				content, readErr := os.ReadFile(filepath.Join(dir, "saida", expected.file))
				if readErr != nil {
					t.Fatalf("read %s: %v", expected.file, readErr)
				}
				if !strings.Contains(string(content), expected.want) {
					t.Fatalf("%s = %q, want %q", expected.file, content, expected.want)
				}
			}
		})
	}
}
