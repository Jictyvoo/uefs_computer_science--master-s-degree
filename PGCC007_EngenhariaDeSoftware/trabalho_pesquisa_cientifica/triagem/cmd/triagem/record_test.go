package main

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening"
)

func TestRecordValidation(t *testing.T) {
	t.Parallel()

	base := []string{"record", "-row", "3", "-rationale", "motivo"}
	testCases := []struct {
		name    string
		args    []string
		wantErr error
		wantAny bool
	}{
		{"accepted", append(base, "-status", "accepted", "-confidence", "high"), nil, false},
		{"validation without confidence", append(base, "-status", "accepted", "-role", "validation"), nil, false},
		{"unknown flag", append(base, "-color", "red"), nil, true},
		{"bad role", append(base, "-status", "accepted", "-role", "boss"), screening.ErrUnknownRole, false},
		{"bad status", append(base, "-status", "maybe", "-confidence", "high"), screening.ErrUnknownStatus, false},
		{"bad confidence", append(base, "-status", "accepted", "-confidence", "sure"), screening.ErrUnknownConfidence, false},
		{"initial needs confidence", append(base, "-status", "accepted"), ErrMissingConfidence, false},
		{"revision needs confidence", append(base, "-status", "accepted", "-role", "revision"), ErrMissingConfidence, false},
		{"rejected needs criterion", append(base, "-status", "rejected", "-confidence", "high"), screening.ErrMissingCriterion, false},
		{"unknown criterion", append(base, "-status", "rejected", "-criterion", "short", "-confidence", "high"), screening.ErrUnknownCriterion, false},
		{"row out of range", []string{"record", "-row", "9", "-rationale", "m", "-status", "accepted", "-confidence", "high"}, ErrRowOutOfRange, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			_, err := runCommand(t, newFixture(t), testCase.args...)
			if testCase.wantAny {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("record = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}

func TestRecordKeepsEarlierVerdicts(t *testing.T) {
	t.Parallel()

	configPath := newFixture(t)
	steps := [][]string{
		{"record", "-row", "4", "-status", "rejected", "-criterion", "not-secondary", "-confidence", "low", "-rationale", "a"},
		{"record", "-row", "4", "-status", "accepted", "-role", "validation", "-rationale", "b"},
		{"record", "-row", "4", "-status", "rejected", "-criterion", "lang", "-role", "consensus", "-rationale", "c"},
	}
	for _, step := range steps {
		if _, err := runCommand(t, configPath, step...); err != nil {
			t.Fatalf("%v = %v", step, err)
		}
	}
	output, err := runCommand(t, configPath, "export")
	if err != nil {
		t.Fatalf("export = %v", err)
	}
	if !strings.Contains(output, "decided 1 of 3 rows") || !strings.Contains(output, "Rejected lang") {
		t.Fatalf("export summary = %q", output)
	}
}

func TestRecordCommentAndResolves(t *testing.T) {
	t.Parallel()

	configPath := newFixture(t)
	steps := [][]string{
		{
			"record", "-row", "3", "-status", "accepted", "-confidence", "high", "-rationale", "a",
			"-comment", " Mapeamento sistematico ", "-resolves", "missed-short, accepted-protocol,",
		},
		{"record", "-row", "3", "-status", "accepted", "-role", "proposal", "-confidence", "low", "-rationale", "b", "-resolves", "missed-short"},
		{"comment", "-row", "3", "-text", "Revisao terciaria"},
	}
	for _, step := range steps {
		if _, err := runCommand(t, configPath, step...); err != nil {
			t.Fatalf("%v = %v", step, err)
		}
	}
	record := readRecord(t, configPath, "3")
	if record.Comment != "Revisao terciaria" || !slices.Equal(record.Resolved, []string{"missed-short", "accepted-protocol"}) {
		t.Fatalf("record = %+v", record)
	}
	if record.Proposal.Confidence != screening.ConfidenceLow || record.Final().Rationale != "a" {
		t.Fatalf("proposal leaked into final: %+v", record)
	}
}
