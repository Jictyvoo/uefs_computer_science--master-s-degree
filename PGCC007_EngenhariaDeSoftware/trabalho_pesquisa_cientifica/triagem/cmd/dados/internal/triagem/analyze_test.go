package triagem

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/duplas"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/table"
)

const (
	screenedHead = "dupla,linha,parsifal_id,doi,titulo,status,criterio,justificativa,status_original,criterio_original\n"
	listedHead   = "doi,titulo,dupla\n"
)

func writeNormalized(t *testing.T, screened, listed string) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, Stage, "normalizado")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	for name, content := range map[string]string{"triagem.csv": screened, "aceitos.csv": listed} {
		if content == "" {
			continue
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	return root
}

func TestAnalyze(t *testing.T) {
	t.Parallel()

	screened := screenedHead +
		"Elienaide e Diones,2,,,A,Accepted,,,,\n" +
		"Elienaide e Diones,3,,,B,Rejected,Out,,,\n" +
		"Elienaide e Diones,4,,,C,Rejected,,,,\n" +
		"Daniel e Jo\u00e3o,2,,,D,Rejected,Out,,,\n" +
		"Daniel e Jo\u00e3o,3,,,E,Accepted,,,,\n"
	listed := listedHead + "10.1/a,A,Diones_Elienaide\n" + "10.1/e,E,Daniel e Jo\u00e3o\n" + "10.1/f,F,Daniel e Jo\u00e3o\n"
	outputs, err := Analyze(writeNormalized(t, screened, listed))
	if err != nil {
		t.Fatalf("Analyze() = %v", err)
	}
	pairs := duplas.All()
	testCases := []struct {
		name string
		file string
		want [][]string
	}{
		{"per pair", "por_dupla.csv", [][]string{
			{"dupla", "linhas", "aceitos", "rejeitados", "pct_aceitos"},
			{pairs[0].Name, "3", "1", "2", "0.3333333333"},
			{pairs[1].Name, "0", "0", "0", "0"},
			{pairs[2].Name, "0", "0", "0", "0"},
			{pairs[3].Name, "0", "0", "0", "0"},
			{pairs[4].Name, "2", "1", "1", "0.5"},
			{pairs[5].Name, "0", "0", "0", "0"},
			{pairs[6].Name, "0", "0", "0", "0"},
			{"Total", "5", "2", "3", "0.4"},
		}},
		{"per criterion", "por_criterio.csv", [][]string{
			{"criterio", "01", "02", "03", "04", "05", "06", "07", "total"},
			{"Out", "1", "0", "0", "0", "1", "0", "0", "2"},
			{"(sem crit\u00e9rio)", "1", "0", "0", "0", "0", "0", "0", "1"},
		}},
		{"accepted per pair", "aceitos_por_dupla.csv", [][]string{
			{"dupla", "aceitos_na_triagem", "aceitos_na_lista"},
			{pairs[0].Name, "1", "1"},
			{pairs[1].Name, "0", "0"},
			{pairs[2].Name, "0", "0"},
			{pairs[3].Name, "0", "0"},
			{pairs[4].Name, "1", "2"},
			{pairs[5].Name, "0", "0"},
			{pairs[6].Name, "0", "0"},
			{"Total", "2", "3"},
		}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := outputRows(outputs, testCase.file); !slices.EqualFunc(got, testCase.want, slices.Equal) {
				t.Fatalf("%s = %q, want %q", testCase.file, got, testCase.want)
			}
		})
	}
}

func TestAnalyzeFailures(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		screened string
		listed   string
		wantErr  error
	}{
		{name: "screening table missing", listed: listedHead, wantErr: os.ErrNotExist},
		{name: "accepted table missing", screened: screenedHead, wantErr: os.ErrNotExist},
		{name: "screening columns missing", screened: "dupla\nx\n", listed: listedHead, wantErr: table.ErrNoColumn},
		{name: "accepted columns missing", screened: screenedHead, listed: "doi\nx\n", wantErr: table.ErrNoColumn},
		{
			name:     "unknown pair in screening",
			screened: screenedHead + "Ninguem,2,,,A,Accepted,,,,\n",
			listed:   listedHead,
			wantErr:  duplas.ErrUnknownPair,
		},
		{
			name:     "unknown pair in rejected row",
			screened: screenedHead + "Ninguem,2,,,A,Rejected,Out,,,\n",
			listed:   listedHead,
			wantErr:  duplas.ErrUnknownPair,
		},
		{
			name:     "unknown pair in accepted list",
			screened: screenedHead,
			listed:   listedHead + "10.1/a,A,Ninguem\n",
			wantErr:  duplas.ErrUnknownPair,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			_, err := Analyze(writeNormalized(t, testCase.screened, testCase.listed))
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Analyze() err = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}
