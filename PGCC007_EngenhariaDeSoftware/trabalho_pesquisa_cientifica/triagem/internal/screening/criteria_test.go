package screening

import (
	"errors"
	"testing"
)

func TestCriteriaValidate(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		criteria Criteria
		wantErr  error
	}{
		{"complete", testCriteria(), nil},
		{"no inclusion", Criteria{Exclusion: testCriteria().Exclusion}, ErrNoCriteria},
		{"no exclusion", Criteria{Inclusion: testCriteria().Inclusion}, ErrNoCriteria},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if err := testCase.criteria.Validate(); !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Validate() = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}

func TestCriteriaExclusionByCode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		code    CriterionCode
		want    string
		wantErr error
	}{
		{"exact", "lang", "Nao esta em ingles", nil},
		{"case insensitive", "NOT-SECONDARY", "Nao e um estudo secundario", nil},
		{"unknown", "short", "", ErrUnknownCriterion},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := testCriteria().ExclusionByCode(testCase.code)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("err = %v, want %v", err, testCase.wantErr)
			}
			if got.Label != testCase.want {
				t.Fatalf("label = %q, want %q", got.Label, testCase.want)
			}
		})
	}
}

func TestCriteriaExclusionByLabel(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		label   string
		want    CriterionCode
		wantErr error
	}{
		{"exact", "Nao esta em ingles", "lang", nil},
		{"padded and cased", "  nao e um estudo SECUNDARIO ", "not-secondary", nil},
		{"alias without accents", "Nao e  uma estudo SECUND\u00c1RIO", "not-secondary", nil},
		{"alias", " N\u00e3o \u00e9 uma estudo secund\u00e1rio", "not-secondary", nil},
		{"unknown", "Duplicado", "", ErrUnknownCriterion},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := testCriteria().ExclusionByLabel(testCase.label)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("err = %v, want %v", err, testCase.wantErr)
			}
			if got.Code != testCase.want {
				t.Fatalf("code = %q, want %q", got.Code, testCase.want)
			}
		})
	}
}
