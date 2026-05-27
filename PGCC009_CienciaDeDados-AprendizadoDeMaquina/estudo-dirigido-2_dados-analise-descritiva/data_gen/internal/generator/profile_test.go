package generator

import (
	"encoding/json"
	"errors"
	"testing"
)

func TestParseProfile(t *testing.T) {
	t.Parallel()

	base, err := parseProfile(profileJSON)
	if err != nil {
		t.Fatalf("parseProfile() = %v", err)
	}
	encode := func(tb testing.TB, edit func(*profile)) string {
		tb.Helper()
		changed := base
		edit(&changed)
		raw, err := json.Marshal(changed)
		if err != nil {
			tb.Fatalf("marshal profile: %v", err)
		}
		return string(raw)
	}

	testCases := []struct {
		name    string
		edit    func(*profile)
		raw     string
		wantErr error
	}{
		{name: "embedded profile", raw: string(profileJSON)},
		{name: "round trip", edit: func(*profile) {}},
		{name: "malformed json", raw: `{`, wantErr: ErrProfile},
		{name: "unknown field", raw: `{"extra": 1}`, wantErr: ErrProfile},
		{name: "empty bedroom weights", edit: func(spec *profile) { spec.BedroomWeights = nil }, wantErr: ErrProfile},
		{name: "empty parking weights", edit: func(spec *profile) { spec.ParkingWeights = nil }, wantErr: ErrProfile},
		{name: "negative max suites", edit: func(spec *profile) { spec.MaxSuites = -1 }, wantErr: ErrProfile},
		{
			name:    "suite weights shorter than max suites",
			edit:    func(spec *profile) { spec.SuiteWeights = spec.SuiteWeights[:spec.MaxSuites] },
			wantErr: ErrProfile,
		},
		{name: "zero district span", edit: func(spec *profile) { spec.DistrictSamples.Span = 0 }, wantErr: ErrProfile},
		{name: "inverted income", edit: func(spec *profile) { spec.Income.Min = spec.Income.Max }, wantErr: ErrProfile},
		{name: "inverted area", edit: func(spec *profile) { spec.Area.Max = spec.Area.Min }, wantErr: ErrProfile},
		{name: "inverted hdi", edit: func(spec *profile) { spec.HDI.Min = spec.HDI.Max }, wantErr: ErrProfile},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			raw := testCase.raw
			if testCase.edit != nil {
				raw = encode(t, testCase.edit)
			}
			if _, err := parseProfile([]byte(raw)); !errors.Is(err, testCase.wantErr) {
				t.Fatalf("parseProfile() = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}
