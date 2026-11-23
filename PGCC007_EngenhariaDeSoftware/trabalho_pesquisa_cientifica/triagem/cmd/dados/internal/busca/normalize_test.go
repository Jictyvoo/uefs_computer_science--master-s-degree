package busca

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func writeSources(t *testing.T, sources map[string]string) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, Stage, "fontes")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	for name, content := range sources {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	return root
}

func TestNormalize(t *testing.T) {
	t.Parallel()

	const acm = "@article{acm_a,\n  title = {Verification \\& {BIM}\n   study},\n  year = {2019},\n" +
		"  doi = {https://doi.org/10.1/ABC},\n  journal = {Info \\& Soft},\n  publisher = {ACM}\n}\n"
	const scopus = "@inproceedings{scopus_b,\n  title = {Second},\n  year = 2021,\n  booktitle = {Proc X}\n}\n"

	testCases := []struct {
		name    string
		sources map[string]string
		want    [][]string
		wantErr error
	}{
		{
			name:    "two bases in file name order",
			sources: map[string]string{"scopus.bib": scopus, "acm.bib": acm},
			want: [][]string{
				{"base", "chave", "tipo", "titulo", "doi", "ano", "veiculo", "editora"},
				{"acm", "acm_a", "article", "Verification & BIM study", "10.1/abc", "2019", "Info & Soft", "ACM"},
				{"scopus", "scopus_b", "inproceedings", "Second", "", "2021", "Proc X", ""},
			},
		},
		{name: "no sources", sources: map[string]string{}, wantErr: ErrNoSources},
		{
			name:    "bad year",
			sources: map[string]string{"x.bib": "@article{k, title = {T}, year = {20x9}}"},
			wantErr: ErrBadYear,
		},
		{
			name:    "malformed source",
			sources: map[string]string{"x.bib": "@article{k, title = {T"},
			wantErr: ErrBibTeX,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			root := writeSources(t, testCase.sources)
			outputs, err := Normalize(root)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Normalize() err = %v, want %v", err, testCase.wantErr)
			}
			if testCase.wantErr != nil {
				return
			}
			if len(outputs) != 1 || !slices.EqualFunc(outputs[0].Rows, testCase.want, slices.Equal) {
				t.Fatalf("Normalize() rows = %q, want %q", outputs[0].Rows, testCase.want)
			}
		})
	}
}
