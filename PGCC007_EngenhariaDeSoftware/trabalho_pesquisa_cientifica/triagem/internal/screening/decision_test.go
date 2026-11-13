package screening

import (
	"errors"
	"testing"
)

func TestParseStatus(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		raw     string
		want    Status
		wantErr error
	}{
		{"accepted lower", "accepted", StatusAccepted, nil},
		{"rejected padded", " Rejected ", StatusRejected, nil},
		{"unclassified", "Unclassified", "", ErrUnknownStatus},
		{"empty", "", "", ErrUnknownStatus},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := ParseStatus(testCase.raw)
			if !errors.Is(err, testCase.wantErr) || got != testCase.want {
				t.Fatalf("ParseStatus() = %q, %v; want %q, %v", got, err, testCase.want, testCase.wantErr)
			}
		})
	}
}

func TestParseConfidence(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		raw     string
		want    Confidence
		wantErr error
	}{
		{"high", "HIGH", ConfidenceHigh, nil},
		{"medium", "medium", ConfidenceMedium, nil},
		{"low", "low", ConfidenceLow, nil},
		{"unknown", "sure", "", ErrUnknownConfidence},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := ParseConfidence(testCase.raw)
			if !errors.Is(err, testCase.wantErr) || got != testCase.want {
				t.Fatalf("ParseConfidence() = %q, %v; want %q, %v", got, err, testCase.want, testCase.wantErr)
			}
		})
	}
}

func TestParseRole(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		raw     string
		want    Role
		wantErr error
	}{
		{"initial", "initial", RoleInitial, nil},
		{"revision", "revision", RoleRevision, nil},
		{"rule", "RULE", RoleRule, nil},
		{"proposal", "proposal", RoleProposal, nil},
		{"validation", "Validation", RoleValidation, nil},
		{"consensus", "consensus", RoleConsensus, nil},
		{"unknown", "auditor", "", ErrUnknownRole},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := ParseRole(testCase.raw)
			if !errors.Is(err, testCase.wantErr) || got != testCase.want {
				t.Fatalf("ParseRole() = %q, %v; want %q, %v", got, err, testCase.want, testCase.wantErr)
			}
		})
	}
}

func TestVerdictValidate(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		verdict Verdict
		wantErr error
	}{
		{"accepted", accepted(ConfidenceHigh), nil},
		{"rejected", rejected("lang"), nil},
		{"missing rationale", Verdict{Status: StatusAccepted}, ErrMissingRationale},
		{"accepted with criterion", Verdict{Status: StatusAccepted, Criterion: "lang", Rationale: "x"}, ErrUnexpectedCriterion},
		{"rejected without criterion", Verdict{Status: StatusRejected, Rationale: "x"}, ErrMissingCriterion},
		{"rejected unknown criterion", rejected("short"), ErrUnknownCriterion},
		{"unknown status", Verdict{Status: "Duplicated", Rationale: "x"}, ErrUnknownStatus},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if err := testCase.verdict.Validate(testCriteria()); !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Validate() = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}

func TestRoleRequiresConfidence(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		role Role
		want bool
	}{
		{RoleInitial, true},
		{RoleRevision, true},
		{RoleRule, true},
		{RoleProposal, true},
		{RoleValidation, false},
		{RoleConsensus, false},
	}
	for _, testCase := range testCases {
		t.Run(string(testCase.role), func(t *testing.T) {
			t.Parallel()
			if got := testCase.role.RequiresConfidence(); got != testCase.want {
				t.Fatalf("RequiresConfidence() = %v, want %v", got, testCase.want)
			}
		})
	}
}
