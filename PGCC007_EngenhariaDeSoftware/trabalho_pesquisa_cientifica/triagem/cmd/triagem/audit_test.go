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

func newAuditFixture(t *testing.T) string {
	t.Helper()
	const auditConfig = `{
	  "spreadsheet": "articles.xlsx",
	  "rows": {"first": 2, "last": 4},
	  "decisions_dir": "dados",
	  "output_dir": "saida",
	  "reviewers": {"own": "jictyvoo", "partner": "Daniel"},
	  "criteria": {
	    "inclusion": [{"code": "secondary-se", "label": "Estudo secundario em ES", "guidance": "g"}],
	    "exclusion": [
	      {"code": "lang", "label": "Nao esta em ingles", "guidance": "g"},
	      {"code": "short", "label": "Artigo resumido", "guidance": "g"},
	      {"code": "not-secondary", "label": "Nao e um estudo secundario", "guidance": "g"}
	    ]
	  }
	}`
	dir := t.TempDir()
	spreadsheettest.WriteArticles(t, filepath.Join(dir, "articles.xlsx"), []spreadsheettest.Row{
		{Title: "Software testing: a systematic mapping", Pages: "1--3", Abstract: "We selected 40 studies."},
		{Title: "Code review survey", Pages: "1--3", Abstract: "Software developers review code."},
		{Title: "Agile practices", Pages: "1--20", Abstract: "We interviewed 20 developers about software."},
	})
	configPath := filepath.Join(dir, "config.json")
	if err := os.WriteFile(configPath, []byte(auditConfig), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	steps := [][]string{
		{"record", "-row", "2", "-status", "accepted", "-confidence", "high", "-rationale", "a"},
		{"record", "-row", "3", "-status", "accepted", "-role", "validation", "-rationale", "b"},
		{"record", "-row", "4", "-status", "accepted", "-confidence", "high", "-rationale", "c"},
	}
	for _, step := range steps {
		if _, err := runCommand(t, configPath, step...); err != nil {
			t.Fatalf("%v = %v", step, err)
		}
	}
	return configPath
}

func readRecord(t *testing.T, configPath string, row string) screening.Record {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(filepath.Dir(configPath), "dados", row+".json"))
	if err != nil {
		t.Fatalf("read record: %v", err)
	}
	var record screening.Record
	if err = json.Unmarshal(content, &record); err != nil {
		t.Fatalf("decode record: %v", err)
	}
	return record
}

func TestAudit(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		args        []string
		wantOutput  []string
		wantRuleRow screening.CriterionCode
		wantErr     error
	}{
		{"report only", []string{"audit"}, []string{"missed-short", "4\taccepted-without-review-marker,accepted-with-empirical-part\n"}, "", nil},
		{"apply rules", []string{"audit", "-apply"}, []string{"row 2: Rejected short [rule]"}, "short", nil},
		{"unexpected argument", []string{"audit", "now"}, nil, "", ErrUnexpectedArgument},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			configPath := newAuditFixture(t)
			output, err := runCommand(t, configPath, testCase.args...)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("audit = %v, want %v", err, testCase.wantErr)
			}
			for _, want := range testCase.wantOutput {
				if !strings.Contains(output, want) {
					t.Fatalf("output misses %q:\n%s", want, output)
				}
			}
			if strings.Contains(output, "3\t") {
				t.Fatalf("settled row is queued:\n%s", output)
			}
			if got := readRecord(t, configPath, "2").Rule.Criterion; got != testCase.wantRuleRow {
				t.Fatalf("rule criterion = %q, want %q", got, testCase.wantRuleRow)
			}
			if !readRecord(t, configPath, "3").Rule.IsEmpty() {
				t.Fatal("rule applied over a validation verdict")
			}
		})
	}
}

func TestAuditMissingSpreadsheet(t *testing.T) {
	t.Parallel()

	configPath := newAuditFixture(t)
	if err := os.Remove(filepath.Join(filepath.Dir(configPath), "articles.xlsx")); err != nil {
		t.Fatalf("remove spreadsheet: %v", err)
	}
	if _, err := runCommand(t, configPath, "audit"); err == nil {
		t.Fatal("audit = nil, want open error")
	}
}
