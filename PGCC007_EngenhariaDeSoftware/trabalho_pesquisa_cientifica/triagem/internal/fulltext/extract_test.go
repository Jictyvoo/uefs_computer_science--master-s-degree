package fulltext

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeScript(tb testing.TB, body string) string {
	tb.Helper()
	path := filepath.Join(tb.TempDir(), "pdftotext")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o700); err != nil {
		tb.Fatalf("write script: %v", err)
	}
	return path
}

func TestExtractorText(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		script  string
		cached  string
		isDir   bool
		want    string
		wantErr bool
	}{
		{name: "converts pdf", script: `printf 'from %s' "$3" > "$4"`, want: "from in.pdf"},
		{name: "reuses cache", script: "exit 9", cached: "cached text", want: "cached text"},
		{name: "converter fails", script: "exit 3", wantErr: true},
		{name: "converter writes nothing", script: "exit 0", wantErr: true},
		{name: "cache unreadable", script: "exit 0", isDir: true, wantErr: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			cachePath := filepath.Join(t.TempDir(), "out.txt")
			if testCase.cached != "" {
				if err := os.WriteFile(cachePath, []byte(testCase.cached), 0o600); err != nil {
					t.Fatalf("write cache: %v", err)
				}
			}
			if testCase.isDir {
				if err := os.Mkdir(cachePath, 0o750); err != nil {
					t.Fatalf("mkdir: %v", err)
				}
			}
			extractor := NewExtractor(writeScript(t, testCase.script))
			got, err := extractor.Text(context.Background(), "in.pdf", cachePath)
			if (err != nil) != testCase.wantErr {
				t.Fatalf("Text() error = %v, wantErr %v", err, testCase.wantErr)
			}
			if got != testCase.want {
				t.Fatalf("Text() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestExcerpt(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		text  string
		limit int
		want  string
	}{
		{"collapses whitespace", "a\n\n  b\tc", 10, "a b c"},
		{"cuts by rune", "\u00e1\u00e9\u00ed\u00f3\u00fa", 3, "\u00e1\u00e9\u00ed"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := Excerpt(testCase.text, testCase.limit); got != testCase.want {
				t.Fatalf("Excerpt() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestWithoutReferences(t *testing.T) {
	t.Parallel()

	body := strings.Repeat("body ", 20)
	testCases := []struct {
		name string
		text string
		want string
	}{
		{"cuts trailing references", body + "\nReferences\n[1] x", body},
		{"cuts bibliography", body + "\nBibliography\n[1] x", body},
		{"keeps early heading", "\nREFERENCES early\n" + body, "\nREFERENCES early\n" + body},
		{"no heading", body, body},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := WithoutReferences(testCase.text); got != testCase.want {
				t.Fatalf("WithoutReferences() = %q, want %q", got, testCase.want)
			}
		})
	}
}
