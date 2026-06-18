package generator

import (
	"errors"
	"strings"
	"testing"
)

func TestParseProfile(t *testing.T) {
	t.Parallel()

	drugLevels := func(skip string) string {
		entries := make([]string, 0, len(drugs()))
		for _, drug := range drugs() {
			if drug != skip {
				entries = append(entries, `"`+drug+`": [1]`)
			}
		}
		return `{` + strings.Join(entries, ", ") + `}`
	}
	category := `{"values": [1], "weights": [1]}`
	build := func(gender, age, levels string) string {
		return `{"age": ` + age + `, "gender": ` + gender + `, "education": ` + category +
			`, "country": ` + category + `, "ethnicity": ` + category + `, "drug_levels": ` + levels + `}`
	}

	testCases := []struct {
		name    string
		raw     string
		wantErr error
	}{
		{"embedded profile", string(profileJSON), nil},
		{"minimal profile", build(`[0.5]`, category, drugLevels("")), nil},
		{"malformed json", `{`, ErrProfile},
		{"unknown field", `{"extra": 1}`, ErrProfile},
		{"empty gender", build(`[]`, category, drugLevels("")), ErrProfile},
		{"mismatched category", build(`[0.5]`, `{"values": [1, 2], "weights": [1]}`, drugLevels("")), ErrProfile},
		{"empty category", build(`[0.5]`, `{"values": [], "weights": []}`, drugLevels("")), ErrProfile},
		{"missing drug", build(`[0.5]`, category, drugLevels("LSD")), ErrProfile},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			_, err := parseProfile([]byte(testCase.raw))
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("parseProfile() = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}
