package categorizacao

import (
	"encoding/csv"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/table"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/swebok"
)

func writeCategorization(t *testing.T, records [][]string) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, Stage, "normalizado")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	file, err := os.Create(filepath.Join(dir, "categorizacao.csv"))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	defer func() { _ = file.Close() }()
	rows := append([][]string{normalizedHeader()}, records...)
	if err = csv.NewWriter(file).WriteAll(rows); err != nil {
		t.Fatalf("write: %v", err)
	}
	return root
}

type fixtureArticle struct {
	id          string
	pair        string
	pairName    string
	year        string
	docType     string
	area        string
	secondary   string
	status      string
	secondPair  string
	secondMatch string
}

func (fixture fixtureArticle) row() []string {
	return []string{
		fixture.id, fixture.pair, fixture.pairName, "Title " + fixture.id, fixture.year, fixture.docType, "", "",
		fixture.area, fixture.secondary, fixture.status, "", fixture.secondPair, "", fixture.secondMatch,
	}
}

func fixtureArticles() []fixtureArticle {
	const (
		elienaide = "Elienaide e Diones"
		aide      = "Aid\u00ea, Matheus e Thiago"
		giovanna  = "Giovanna e Michelle"
	)
	return []fixtureArticle{
		{
			id: "1", pair: "1", pairName: elienaide, year: "2018", docType: "Article", area: "01 - Software Requirements",
			secondary: "16 - Computing Foundations", status: "Consenso da dupla",
		},
		{
			id: "2", pair: "1", pairName: elienaide, year: "2018", docType: "Conference paper",
			area: "01 - Software Requirements", status: "Concord\u00e2ncia direta", secondPair: "Jaime e Lucas",
			secondMatch: "Sim",
		},
		{
			id: "3", pair: "2", pairName: aide, year: "2019", docType: "Review", area: "05 - Software Testing",
			status: "Consenso da dupla", secondPair: "Jaime e Lucas", secondMatch: "N\u00e3o",
		},
		{id: "4", pair: "2", pairName: aide, year: "2019", area: OutOfScope, status: "Classificado pela dupla"},
		{id: "5", pair: "3", pairName: giovanna, year: "2019", docType: "Chapter", status: "PENDENTE - sem consenso"},
		{id: "6", year: "2020", docType: "Erratum", status: "Sem dados na planilha da dupla"},
		{
			id: "7", pair: "3", pairName: giovanna, docType: "Article", area: "05 - Software Testing",
			secondary: "01 - Software Requirements", status: "Situa\u00e7\u00e3o nova", secondPair: aide, secondMatch: "Sim",
		},
	}
}

func fixtureRows(fixtures []fixtureArticle) [][]string {
	rows := make([][]string, 0, len(fixtures))
	for _, fixture := range fixtures {
		rows = append(rows, fixture.row())
	}
	return rows
}

func loadFixture(t *testing.T, fixtures []fixtureArticle) []article {
	t.Helper()
	articles, err := loadArticles(writeCategorization(t, fixtureRows(fixtures)))
	if err != nil {
		t.Fatalf("loadArticles() = %v", err)
	}
	return articles
}

func fixtureAreas(t *testing.T) []string {
	t.Helper()
	catalog, err := swebok.Load()
	if err != nil {
		t.Fatalf("swebok.Load() = %v", err)
	}
	var areas []string
	for _, area := range catalog.Areas() {
		areas = append(areas, area.Label())
	}
	return areas
}

func TestLoadArticles(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		records [][]string
		want    []article
		wantErr error
	}{
		{
			name:    "values are parsed",
			records: fixtureRows([]fixtureArticle{{id: "7", pair: "3", pairName: "Giovanna e Michelle", year: "2019", docType: "Article", area: "05 - Software Testing", status: "x"}}),
			want: []article{{
				id: 7, pair: 3, year: 2019, docType: "Article", area: "05 - Software Testing", status: "x",
			}},
		},
		{
			name:    "empty pair and year become zero",
			records: fixtureRows([]fixtureArticle{{id: "8", status: "x"}}),
			want:    []article{{id: 8, status: "x"}},
		},
		{
			name:    "id is not a number",
			records: fixtureRows([]fixtureArticle{{id: "x"}}),
			wantErr: ErrBadNumber,
		},
		{
			name:    "pair is not a number",
			records: fixtureRows([]fixtureArticle{{id: "1", pair: "y"}}),
			wantErr: ErrBadNumber,
		},
		{
			name:    "year is not a number",
			records: fixtureRows([]fixtureArticle{{id: "1", year: "20x"}}),
			wantErr: ErrBadNumber,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := loadArticles(writeCategorization(t, testCase.records))
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("loadArticles() err = %v, want %v", err, testCase.wantErr)
			}
			if len(got) != len(testCase.want) {
				t.Fatalf("loadArticles() = %d articles, want %d", len(got), len(testCase.want))
			}
			for position, entry := range got {
				if entry != testCase.want[position] {
					t.Fatalf("article %d = %+v, want %+v", position, entry, testCase.want[position])
				}
			}
		})
	}
}

func TestLoadArticlesFailures(t *testing.T) {
	t.Parallel()

	missingColumn := t.TempDir()
	dir := filepath.Join(missingColumn, Stage, "normalizado")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "categorizacao.csv"), []byte("id\n1\n"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	testCases := []struct {
		name    string
		root    string
		wantErr error
	}{
		{"missing file", t.TempDir(), os.ErrNotExist},
		{"missing column", missingColumn, table.ErrNoColumn},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if _, err := loadArticles(testCase.root); !errors.Is(err, testCase.wantErr) {
				t.Fatalf("loadArticles() err = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}
