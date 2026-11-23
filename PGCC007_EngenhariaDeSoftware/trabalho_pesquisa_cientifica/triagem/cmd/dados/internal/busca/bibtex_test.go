package busca

import (
	"errors"
	"strings"
	"testing"
)

func TestParseBibTeX(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		input      string
		wantKeys   []string
		wantTypes  []string
		wantFields map[string]string
		wantErr    error
	}{
		{
			name: "braced multi line nested and bare values",
			input: "@article{acm_a1,\n  title = {A {BIM} study:\n  second line},\n  year = 2019,\n" +
				"  journal = \"Info, Soft\",\n  keywords = {x; y}\n}\n\n@inproceedings{acm_b2,\n  title = {B},\n}\n",
			wantKeys:  []string{"acm_a1", "acm_b2"},
			wantTypes: []string{"article", "inproceedings"},
			wantFields: map[string]string{
				"title": "A {BIM} study:\n  second line", "year": "2019", "journal": "Info, Soft", "keywords": "x; y",
			},
		},
		{
			name:       "escaped quote does not end the value",
			input:      "@article{k, title = \"a \\\" b\", year = 2020}",
			wantKeys:   []string{"k"},
			wantTypes:  []string{"article"},
			wantFields: map[string]string{"title": "a \\\" b", "year": "2020"},
		},
		{
			name:       "comment and string blocks are skipped",
			input:      "@comment{ignored {nested} text}\n@string{pub = \"X\"}\n@book{k1, title = {T}}",
			wantKeys:   []string{"k1"},
			wantTypes:  []string{"book"},
			wantFields: map[string]string{"title": "T"},
		},
		{name: "no entries", input: "just text, no at sign", wantKeys: nil},
		{name: "unbalanced braces", input: "@article{k, title = {open", wantErr: ErrBibTeX},
		{name: "unterminated quote", input: "@article{k, title = \"open", wantErr: ErrBibTeX},
		{name: "entry without body", input: "@article", wantErr: ErrBibTeX},
		{name: "entry without key", input: "@article{onlykey", wantErr: ErrBibTeX},
		{name: "field without equals", input: "@article{k, title", wantErr: ErrBibTeX},
		{name: "missing value", input: "@article{k, title =", wantErr: ErrBibTeX},
		{name: "unterminated entry", input: "@article{k, title = {T},", wantErr: ErrBibTeX},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := ParseBibTeX(strings.NewReader(testCase.input))
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("ParseBibTeX() err = %v, want %v", err, testCase.wantErr)
			}
			if len(got) != len(testCase.wantKeys) {
				t.Fatalf("entries = %d, want %d", len(got), len(testCase.wantKeys))
			}
			for position, entry := range got {
				if entry.Key != testCase.wantKeys[position] || entry.Type != testCase.wantTypes[position] {
					t.Fatalf("entry %d = %s/%s, want %s/%s",
						position, entry.Type, entry.Key, testCase.wantTypes[position], testCase.wantKeys[position])
				}
			}
			if len(got) > 0 {
				for name, want := range testCase.wantFields {
					if got[0].Fields[name] != want {
						t.Fatalf("field %q = %q, want %q", name, got[0].Fields[name], want)
					}
				}
			}
		})
	}
}
