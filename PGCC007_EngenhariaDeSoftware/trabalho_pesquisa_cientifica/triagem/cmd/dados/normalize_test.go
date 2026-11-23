package main

import (
	"bytes"
	"context"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/kit"
)

func TestNormalizeCommand(t *testing.T) {
	t.Parallel()

	empty := t.TempDir()
	testCases := []struct {
		name     string
		args     []string
		wantCode int
	}{
		{"no data directory", []string{"normalizar"}, 2},
		{"apply and dry run together", []string{"normalizar", "-dados", empty, "--apply", "--dry-run"}, 2},
		{"empty data directory", []string{"normalizar", "-dados", empty}, 1},
		{"empty data directory with apply", []string{"normalizar", "-dados", empty, "--apply"}, 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			var out bytes.Buffer
			if code := kit.Main(context.Background(), testCase.args, kit.Streams{Out: &out, Err: &out}, normalizeCommand()); code != testCase.wantCode {
				t.Fatalf("code = %d, want %d, output %q", code, testCase.wantCode, out.String())
			}
		})
	}
}
