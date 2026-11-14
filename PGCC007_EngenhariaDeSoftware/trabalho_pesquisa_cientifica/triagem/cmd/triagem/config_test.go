package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening"
)

func TestLoadConfig(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		content string
		wantErr error
		wantAny bool
	}{
		{"valid", testConfig, nil, false},
		{"broken json", "{", nil, true},
		{"missing paths", strings.Replace(testConfig, `"output_dir": "saida",`, "", 1), ErrIncompleteConfig, false},
		{
			"missing reviewers", strings.Replace(testConfig, `"partner": "Daniel"`, `"partner": ""`, 1),
			ErrIncompleteConfig, false,
		},
		{"bad range", strings.Replace(testConfig, `"first": 3`, `"first": 1`, 1), screening.ErrInvalidRange, false},
		{"no exclusion", strings.Replace(testConfig, `"exclusion": [`, `"ignored": [`, 1), screening.ErrNoCriteria, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), "config.json")
			if err := os.WriteFile(path, []byte(testCase.content), 0o600); err != nil {
				t.Fatalf("write: %v", err)
			}
			loaded, err := loadConfig(path)
			if testCase.wantAny {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("loadConfig() = %v, want %v", err, testCase.wantErr)
			}
			if err == nil && loaded.Spreadsheet != filepath.Join(filepath.Dir(path), "articles.xlsx") {
				t.Fatalf("spreadsheet = %q, want resolved path", loaded.Spreadsheet)
			}
		})
	}
}

func TestResolve(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		path string
		want string
	}{
		{"relative", "dados", "/base/dados"},
		{"absolute", "/tmp/x", "/tmp/x"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := resolve("/base", testCase.path); got != testCase.want {
				t.Fatalf("resolve() = %q, want %q", got, testCase.want)
			}
		})
	}
}
