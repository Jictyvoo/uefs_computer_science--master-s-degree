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
	steps := []struct {
		name    string
		args    []string
		isWant  func(output string) bool
		wantErr error
	}{
		{"pending", []string{"pending"}, exactly("3\n4\n5\n"), nil},
		{"first form", []string{"show"}, containing("Mapping study", "(12 pages)", "- lang"), nil},
		{"form has no answer block", []string{"show"}, lacking("JSON", `"decisao"`), nil},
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
