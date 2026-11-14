package main

import (
	"errors"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/decisionstore"
)

func TestComment(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		args    []string
		wantErr error
	}{
		{"undecided row", []string{"comment", "-row", "4", "-text", "x"}, decisionstore.ErrNotFound},
		{"unexpected argument", []string{"comment", "-row", "4", "x"}, ErrUnexpectedArgument},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if _, err := runCommand(t, newFixture(t), testCase.args...); !errors.Is(err, testCase.wantErr) {
				t.Fatalf("comment = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}
