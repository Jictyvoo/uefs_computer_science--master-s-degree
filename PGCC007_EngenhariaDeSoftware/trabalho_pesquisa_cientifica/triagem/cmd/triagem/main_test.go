package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/spreadsheet/spreadsheettest"
)

const testConfig = `{
  "spreadsheet": "articles.xlsx",
  "rows": {"first": 3, "last": 5},
  "decisions_dir": "dados",
  "output_dir": "saida",
  "reviewers": {"own": "jictyvoo", "partner": "Daniel"},
  "criteria": {
    "inclusion": [{"code": "secondary-se", "label": "Estudo secundario em ES", "guidance": "g"}],
    "exclusion": [
      {"code": "lang", "label": "Nao esta em ingles", "guidance": "g"},
      {"code": "not-secondary", "label": "Nao e um estudo secundario", "guidance": "g"}
    ]
  }
}`

func newFixture(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	spreadsheettest.WriteArticles(t, filepath.Join(dir, "articles.xlsx"), []spreadsheettest.Row{
		{Title: "Outside", DOI: "10.1/out"},
		{Title: "Mapping study", DOI: "10.1/a", Pages: "1--12", Abstract: "We map SE."},
		{Title: "Tool paper", DOI: "10.1/b"},
		{Title: "Third", DOI: "10.1/c"},
	})
	configPath := filepath.Join(dir, "config.json")
	if err := os.WriteFile(configPath, []byte(testConfig), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return configPath
}

func runCommand(t *testing.T, configPath string, args ...string) (string, error) {
	t.Helper()
	return runWithInput(t, configPath, "", args...)
}

func runWithInput(t *testing.T, configPath, input string, args ...string) (string, error) {
	t.Helper()
	return runContext(context.Background(), t, configPath, strings.NewReader(input), args...)
}

func runContext(
	ctx context.Context, t *testing.T, configPath string, stdin io.Reader, args ...string,
) (string, error) {
	t.Helper()
	var output strings.Builder
	err := run(ctx, append([]string{"-config", configPath}, args...), stdin, &output)
	return output.String(), err
}

func TestRunDispatch(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		args    []string
		wantErr error
		wantAny bool
	}{
		{"unknown command", []string{"publish"}, ErrUnknownCommand, false},
		{"no command", nil, ErrUnknownCommand, false},
		{"bad global flag", []string{"-nope"}, nil, true},
		{"positional garbage", []string{"pending", "extra"}, ErrUnexpectedArgument, false},
		{"pending works", []string{"pending"}, nil, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			_, err := runCommand(t, newFixture(t), testCase.args...)
			if testCase.wantAny {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("run() = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}

func TestRunMissingConfig(t *testing.T) {
	t.Parallel()

	var output strings.Builder
	err := run(context.Background(), []string{"-config", filepath.Join(t.TempDir(), "absent.json"), "pending"}, strings.NewReader(""), &output)
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("run() = %v, want not exist", err)
	}
}

func TestRunUnwritableDecisions(t *testing.T) {
	t.Parallel()

	configPath := newFixture(t)
	if err := os.WriteFile(filepath.Join(filepath.Dir(configPath), "dados"), nil, 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	if _, err := runCommand(t, configPath, "pending"); err == nil {
		t.Fatal("run() = nil, want decisions dir error")
	}
}

func TestAppArticle(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		args    []string
		wantErr error
	}{
		{"out of range", []string{"show", "-row", "2"}, ErrRowOutOfRange},
		{"inside range", []string{"show", "-row", "4"}, nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if _, err := runCommand(t, newFixture(t), testCase.args...); !errors.Is(err, testCase.wantErr) {
				t.Fatalf("run() = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}

func TestAppArticleMissing(t *testing.T) {
	t.Parallel()

	configPath := newFixture(t)
	content := strings.Replace(testConfig, `"last": 5`, `"last": 9`, 1)
	if err := os.WriteFile(configPath, []byte(content), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	if _, err := runCommand(t, configPath, "show", "-row", "8"); !errors.Is(err, ErrArticleNotFound) {
		t.Fatalf("run() = %v, want ErrArticleNotFound", err)
	}
	if err := os.Remove(filepath.Join(filepath.Dir(configPath), "articles.xlsx")); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if _, err := runCommand(t, configPath, "show", "-row", "3"); err == nil {
		t.Fatal("run() = nil, want open error")
	}
}
