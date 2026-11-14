package main

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestPendingAndShow(t *testing.T) {
	t.Parallel()

	configPath := newFixture(t)
	rejectLanguage := func(row string) []string {
		return []string{
			"record", "-row", row, "-status", "rejected", "-criterion", "LANG", "-confidence", "low",
			"-rationale", "outro idioma",
		}
	}
	steps := []struct {
		name    string
		args    []string
		isWant  func(output string) bool
		wantErr error
	}{
		{"pending", []string{"pending"}, exactly("3\n4\n5\n"), nil},
		{"first form", []string{"show"}, containing("Mapping study", "(12 pages)", "- lang"), nil},
		{"form has no answer block", []string{"show"}, lacking("JSON", `"decisao"`), nil},
		{
			"record accepted",
			[]string{
				"record", "-row", "3", "-status", "accepted", "-confidence", "high", "-rationale", "mapeamento",
				"-reviewer", "revisor",
			},
			exactly("row 3: Accepted  [initial]\n"), nil,
		},
		{"next form", []string{"show"}, containing("Tool paper"), nil},
		{"record row 4", rejectLanguage("4"), containing("row 4: Rejected"), nil},
		{"record row 5", rejectLanguage("5"), containing("row 5: Rejected"), nil},
		{"show when done", []string{"show"}, exactly(""), ErrNothingPending},
		{"pending when done", []string{"pending"}, exactly(""), nil},
	}
	for _, step := range steps {
		output, err := runCommand(t, configPath, step.args...)
		if !errors.Is(err, step.wantErr) {
			t.Fatalf("%s: err = %v, want %v", step.name, err, step.wantErr)
		}
		if !step.isWant(output) {
			t.Fatalf("%s: unexpected output %q", step.name, output)
		}
	}
}

func exactly(want string) func(string) bool {
	return func(output string) bool { return output == want }
}

func containing(parts ...string) func(string) bool {
	return func(output string) bool {
		return !slices.ContainsFunc(parts, func(part string) bool { return !strings.Contains(output, part) })
	}
}

func lacking(parts ...string) func(string) bool {
	return func(output string) bool {
		return !slices.ContainsFunc(parts, func(part string) bool { return strings.Contains(output, part) })
	}
}
