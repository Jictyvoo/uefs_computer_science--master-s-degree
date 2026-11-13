package screening

import (
	"errors"
	"testing"
)

func TestRecordWith(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name           string
		role           Role
		wantIndividual Status
		wantFinal      Status
		wantErr        error
	}{
		{"initial only", RoleInitial, StatusAccepted, StatusAccepted, nil},
		{"revision overrides initial", RoleRevision, StatusRejected, StatusRejected, nil},
		{"rule overrides initial", RoleRule, StatusRejected, StatusRejected, nil},
		{"proposal stays aside", RoleProposal, StatusAccepted, StatusAccepted, nil},
		{"validation overrides initial", RoleValidation, StatusRejected, StatusRejected, nil},
		{"consensus overrides final only", RoleConsensus, StatusAccepted, StatusRejected, nil},
		{"unknown role", "auditor", "", "", ErrUnknownRole},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			base := Record{Row: 7, Initial: accepted(ConfidenceHigh)}
			got, err := base.With(testCase.role, rejected("lang"))
			if testCase.role == RoleInitial {
				got, err = base.With(testCase.role, accepted(ConfidenceHigh))
			}
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("With() err = %v, want %v", err, testCase.wantErr)
			}
			if got.Individual().Status != testCase.wantIndividual || got.Final().Status != testCase.wantFinal {
				t.Fatalf("individual %q final %q; want %q %q", got.Individual().Status, got.Final().Status,
					testCase.wantIndividual, testCase.wantFinal)
			}
		})
	}
}

func TestRecordPreliminary(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		record Record
		want   Status
	}{
		{"initial only", Record{Initial: accepted(ConfidenceHigh)}, StatusAccepted},
		{"revision over initial", Record{Initial: accepted(ConfidenceHigh), Revision: rejected("lang")}, StatusRejected},
		{"rule over revision", Record{Revision: rejected("lang"), Rule: accepted(ConfidenceHigh)}, StatusAccepted},
		{"empty", Record{}, ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := testCase.record.Preliminary().Status; got != testCase.want {
				t.Fatalf("Preliminary() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestRecordVerdict(t *testing.T) {
	t.Parallel()

	record := Record{
		Initial: accepted(ConfidenceHigh), Revision: rejected("lang"), Rule: accepted(ConfidenceLow),
		Proposal: rejected("not-secondary"), Validation: accepted(ConfidenceMedium), Consensus: rejected("lang"),
	}
	testCases := []struct {
		name string
		role Role
		want Verdict
	}{
		{"initial", RoleInitial, record.Initial},
		{"revision", RoleRevision, record.Revision},
		{"rule", RoleRule, record.Rule},
		{"proposal", RoleProposal, record.Proposal},
		{"validation", RoleValidation, record.Validation},
		{"consensus", RoleConsensus, record.Consensus},
		{"unknown role", "auditor", Verdict{}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := record.Verdict(testCase.role); got != testCase.want {
				t.Fatalf("Verdict(%q) = %+v, want %+v", testCase.role, got, testCase.want)
			}
		})
	}
}
