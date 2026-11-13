package spreadsheet

import (
	"strings"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/spreadsheet/spreadsheettest"
)

func TestToArticle(t *testing.T) {
	t.Parallel()

	headerRow := decodedRow{number: 1, values: map[string]string{}}
	for index, header := range strings.Split(spreadsheettest.Header, ",") {
		headerRow.values[string(rune('A'+index%26))+strings.Repeat("A", index/26)] = header
	}
	headers := normalizeHeaders(headerRow)
	row := decodedRow{number: 3251, values: map[string]string{
		"B": " Title ", "G": "1--4", "K": "10.1/x", "Y": "Rejected", "Z": "Nao e secundario",
	}}
	article := toArticle(row, headers)

	testCases := []struct {
		name string
		got  string
		want string
	}{
		{"title trimmed", article.Title, "Title"},
		{"pages", article.Pages, "1--4"},
		{"doi", article.DOI, "10.1/x"},
		{"status", article.Status, "Rejected"},
		{"accented header", article.ExclusionCriterion, "Nao e secundario"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if testCase.got != testCase.want {
				t.Fatalf("got %q, want %q", testCase.got, testCase.want)
			}
		})
	}
	if article.Row != 3251 {
		t.Fatalf("row = %d, want 3251", article.Row)
	}
}
