package generator

import (
	"math/rand/v2"
	"slices"
	"strconv"
	"testing"
)

func newGenerator(tb testing.TB, seed uint64) *Generator {
	tb.Helper()
	gen, err := New(rand.New(rand.NewPCG(seed, 0)))
	if err != nil {
		tb.Fatalf("New() = %v", err)
	}
	return gen
}

func TestHeader(t *testing.T) {
	t.Parallel()

	header := Header()
	traits := []string{
		"ID", "Age", "Gender", "Education", "Country", "Ethnicity",
		"Nscore", "Escore", "Oscore", "Ascore", "Cscore", "Impulsive", "SS",
	}
	if got := header[:len(traits)]; !slices.Equal(got, traits) {
		t.Fatalf("Header() traits = %v, want %v", got, traits)
	}
	if got := header[len(traits):]; !slices.Equal(got, drugs()) {
		t.Fatalf("Header() drugs = %v, want %v", got, drugs())
	}
}

func TestRow(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		id   int
		seed uint64
	}{
		{"first row", 1, 1},
		{"large id", 98765, 42},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			gen := newGenerator(t, testCase.seed)
			row := gen.Row(testCase.id)
			if len(row) != len(Header()) {
				t.Fatalf("Row() has %d columns, want %d", len(row), len(Header()))
			}
			if row[0] != strconv.Itoa(testCase.id) {
				t.Fatalf("Row() id = %q, want %d", row[0], testCase.id)
			}
			assertCategory(t, row[1], gen.profile.Age.Values)
			assertCategory(t, row[2], gen.profile.Gender)
			assertCategory(t, row[3], gen.profile.Education.Values)
			for _, level := range row[len(row)-len(drugs()):] {
				if !slices.Contains([]string{"CL0", "CL1", "CL2", "CL3", "CL4", "CL5", "CL6"}, level) {
					t.Fatalf("Row() level = %q, want CL0 to CL6", level)
				}
			}
			again := newGenerator(t, testCase.seed).Row(testCase.id)
			if !slices.Equal(row, again) {
				t.Fatalf("Row() with the same seed = %v, want %v", again, row)
			}
		})
	}
}

func assertCategory(tb testing.TB, cell string, values []float64) {
	tb.Helper()
	value, err := strconv.ParseFloat(cell, 64)
	if err != nil {
		tb.Fatalf("parse %q: %v", cell, err)
	}
	if !slices.Contains(values, value) {
		tb.Fatalf("value %v is not one of %v", value, values)
	}
}
