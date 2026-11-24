package busca

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/table"
)

func writeSearch(t *testing.T, content string) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, Stage, "normalizado")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "busca.csv"), []byte(content), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	return root
}

func rowsOf(outputs []table.Output, name string) [][]string {
	for _, output := range outputs {
		if filepath.Base(output.Path) == name {
			return output.Rows
		}
	}
	return nil
}

func TestAnalyze(t *testing.T) {
	t.Parallel()

	const searchTable = "base,chave,tipo,titulo,doi,ano,veiculo,editora\n" +
		"acm,a1,article,Alpha Study,10.1/a,2019,J,P\n" +
		"ieee,i1,inproceedings,Alpha study!,10.1/a,2019,,\n" +
		"ieee,i2,article,Beta,,2020,,\n" +
		"scopus,s1,article,Gamma,10.1/g,,,\n" +
		"scopus,s2,article,Gamma,10.1/g,2020,,\n"
	outputs, err := Analyze(writeSearch(t, searchTable))
	if err != nil {
		t.Fatalf("Analyze() = %v", err)
	}
	testCases := []struct {
		name string
		file string
		want [][]string
	}{
		{"per base", "por_base.csv", [][]string{
			{"base", "entradas", "com_doi", "sem_doi", "doi_unicos", "titulos_unicos"},
			{"acm", "1", "1", "0", "1", "1"},
			{"ieee", "2", "1", "1", "1", "2"},
			{"scopus", "2", "2", "0", "1", "1"},
			{"Total", "5", "4", "1", "2", "3"},
		}},
		{"per year", "por_ano.csv", [][]string{
			{"ano", "acm", "ieee", "scopus", "total"},
			{"2019", "1", "1", "0", "2"},
			{"2020", "0", "1", "1", "2"},
			{"sem ano", "0", "0", "1", "1"},
		}},
		{"per kind", "tipos_documento.csv", [][]string{
			{"tipo", "acm", "ieee", "scopus", "total"},
			{"article", "1", "1", "2", "4"},
			{"inproceedings", "0", "1", "0", "1"},
		}},
		{"shared dois", "doi_em_varias_bases.csv", [][]string{
			{"doi", "bases", "lista_bases", "entradas"},
			{"10.1/a", "2", "acm;ieee", "2"},
		}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := rowsOf(outputs, testCase.file); !slices.EqualFunc(got, testCase.want, slices.Equal) {
				t.Fatalf("%s = %q, want %q", testCase.file, got, testCase.want)
			}
		})
	}
}

func TestAnalyzeFailures(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		content string
		missing bool
		wantErr error
	}{
		{name: "missing column", content: "base,chave\nacm,a1\n", wantErr: table.ErrNoColumn},
		{name: "empty file", content: "", wantErr: table.ErrNoHeader},
		{name: "missing file", missing: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			root := t.TempDir()
			if !testCase.missing {
				root = writeSearch(t, testCase.content)
			}
			_, err := Analyze(root)
			if err == nil {
				t.Fatal("Analyze() = nil error, want failure")
			}
			if testCase.wantErr != nil && !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Analyze() err = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}
