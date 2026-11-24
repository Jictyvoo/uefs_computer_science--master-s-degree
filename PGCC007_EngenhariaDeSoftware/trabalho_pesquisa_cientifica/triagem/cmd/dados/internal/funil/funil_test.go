package funil

import (
	"encoding/csv"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/duplas"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/table"
)

type fixture struct {
	search      [][]string
	screened    [][]string
	accepted    [][]string
	categorized [][]string
}

func writeTable(t *testing.T, root, stage, name string, rows [][]string) {
	t.Helper()
	dir := filepath.Join(root, stage, "normalizado")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	file, err := os.Create(filepath.Join(dir, name))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	defer func() { _ = file.Close() }()
	if err = csv.NewWriter(file).WriteAll(rows); err != nil {
		t.Fatalf("write: %v", err)
	}
}

func (tables fixture) write(t *testing.T, root string) {
	t.Helper()
	writeTable(t, root, "00-busca", "busca.csv", tables.search)
	writeTable(t, root, "01-triagem", "triagem.csv", tables.screened)
	writeTable(t, root, "01-triagem", "aceitos.csv", tables.accepted)
	writeTable(t, root, "02-categorizacao-swebok", "categorizacao.csv", tables.categorized)
}

func validFixture() fixture {
	pairA, pairB := duplas.All()[0].Name, duplas.All()[1].Name
	return fixture{
		search: [][]string{
			{"base", "doi", "titulo"},
			{"acm", "10.1/A", "Alpha Study"},
			{"ieee", "https://doi.org/10.1/a", "Alpha study!"},
			{"scopus", "", "Beta"},
			{"scopus", "10.2/b", ""},
		},
		screened: [][]string{
			{"dupla", "status"},
			{pairA, "Accepted"},
			{pairA, "Rejected"},
			{pairB, "Accepted"},
		},
		accepted:    [][]string{{"dupla"}, {pairA}, {pairB}},
		categorized: [][]string{{"id", "ka_principal"}, {"1", "01 - Software Requirements"}, {"2", ""}, {"3", "Fora do escopo"}},
	}
}

func quantities(rows [][]string) map[string]string {
	found := map[string]string{}
	for _, row := range rows {
		found[row[0]+"|"+row[1]] = row[2]
	}
	return found
}

func TestAnalyze(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	validFixture().write(t, root)
	outputs, err := Analyze(root)
	if err != nil {
		t.Fatalf("Analyze() = %v", err)
	}
	if len(outputs) != 1 || filepath.Base(outputs[0].Path) != "funil.csv" {
		t.Fatalf("Analyze() = %+v, want one funil.csv", outputs)
	}
	got := quantities(outputs[0].Rows)
	testCases := []struct {
		name string
		key  string
		want string
	}{
		{"acm entries", "busca|Entradas em acm", "1"},
		{"scopus entries", "busca|Entradas em scopus", "2"},
		{"all entries", "busca|Entradas nas quatro bases", "4"},
		{"unique dois", "busca|DOIs \u00fanicos", "2"},
		{"unique titles", "busca|T\u00edtulos \u00fanicos", "2"},
		{"first pair rows", "triagem|Linhas triadas pela dupla " + duplas.All()[0].Name, "2"},
		{"empty pair rows", "triagem|Linhas triadas pela dupla " + duplas.All()[6].Name, "0"},
		{"all screened", "triagem|Linhas triadas pelas sete duplas", "3"},
		{"accepted in screening", "triagem|Aceitos na triagem", "2"},
		{"accepted in list", "triagem|Aceitos na lista consolidada", "2"},
		{"categorized", "categorizacao|Artigos categorizados", "3"},
		{"with area", "categorizacao|Com KA principal", "2"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got[testCase.key] != testCase.want {
				t.Fatalf("%s = %q, want %q", testCase.key, got[testCase.key], testCase.want)
			}
		})
	}
	if !slices.Equal(outputs[0].Rows[0], []string{"etapa", "descricao", "quantidade"}) {
		t.Fatalf("header = %q", outputs[0].Rows[0])
	}
}

func TestAnalyzeFailures(t *testing.T) {
	t.Parallel()

	withoutStatus := validFixture()
	withoutStatus.screened = [][]string{{"dupla"}, {duplas.All()[0].Name}}
	unknownPair := validFixture()
	unknownPair.screened = [][]string{{"dupla", "status"}, {"Nobody", "Accepted"}}
	testCases := []struct {
		name    string
		tables  fixture
		skip    string
		wantErr error
	}{
		{"missing search table", validFixture(), "00-busca", os.ErrNotExist},
		{"missing screening table", validFixture(), "01-triagem", os.ErrNotExist},
		{"missing categorization table", validFixture(), "02-categorizacao-swebok", os.ErrNotExist},
		{"screening without status", withoutStatus, "", table.ErrNoColumn},
		{"unknown pair", unknownPair, "", duplas.ErrUnknownPair},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			testCase.tables.write(t, root)
			if testCase.skip != "" {
				if err := os.RemoveAll(filepath.Join(root, testCase.skip)); err != nil {
					t.Fatalf("remove: %v", err)
				}
			}
			if _, err := Analyze(root); !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Analyze() err = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}
