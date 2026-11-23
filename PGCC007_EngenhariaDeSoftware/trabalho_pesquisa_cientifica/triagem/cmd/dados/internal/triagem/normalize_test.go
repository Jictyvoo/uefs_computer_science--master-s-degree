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
	decisionsHead = "row,parsifal_id,title,doi,status,exclusion_criterion,justification,original_status,original_criterion\n"
	acceptedHead  = "title,abstract,doi,url,equipe\n"
)

func writeFixture(t *testing.T, overrides map[string]string) string {
	t.Helper()
	root := t.TempDir()
	dir := sourceDir(root)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	files := map[string]string{"aceitos_consolidados.csv": acceptedHead}
	for _, pair := range duplas.All() {
		files[pair.Slug+".csv"] = decisionsHead
	}
	for name, content := range overrides {
		files[name] = content
	}
	for name, content := range files {
		if content == "" {
			continue
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	return root
}

func outputRows(outputs []table.Output, name string) [][]string {
	for _, output := range outputs {
		if filepath.Base(output.Path) == name {
			return output.Rows
		}
	}
	return nil
}

func TestNormalize(t *testing.T) {
	t.Parallel()

	const (
		consensusHead = "row,title,doi,status,exclusion_criterion,justification,original_status,original_criterion\n"
		pendingHead   = "row,title,doi,status,exclusion_criterion,justification,original_status,original_criterion,motivo\n"
		conflictHead  = "row,parsifal_id,title,parsifal_atual,planilha,original_status,original_criterion\n"
		reportHead    = "line,article_id,title,result,before,after,error\n"
	)

	testCases := []struct {
		name         string
		files        map[string]string
		wantScreened [][]string
		wantPending  [][]string
		wantAccepted [][]string
		wantErr      error
	}{
		{
			name: "consensus decides and pending conflicts stay open",
			files: map[string]string{
				"01_elienaide_diones.csv": decisionsHead +
					"5,,\"Beta  Study\",https://doi.org/10.1/B,Rejected,Out,why ,Rejected,Out\n" +
					"2,,Alpha,10.1/A,Accepted,,,Accepted,\n",
				"01_elienaide_diones_consenso.csv": consensusHead +
					"3,Gamma,10.1/G,Accepted,,Consenso,X=Rejected / Y=Accepted,X=a / Y=b\n",
				"01_elienaide_diones_pendentes.csv": pendingHead +
					"3,Gamma,10.1/G,,,,X=Rejected / Y=Accepted,X=a / Y=b,divergencia\n",
				"01_elienaide_diones_envio_parsifal.csv": reportHead +
					"2,900,Alpha,updated,Unclassified,Accepted,\n",
				"01_elienaide_diones_consenso_envio_parsifal.csv": reportHead +
					"4,901,gamma,updated,Unclassified,Accepted,\n",
				"02_aide_matheus_thiago_pendentes.csv": pendingHead +
					"7,Delta,10.1/D,,,,Unclassified,,\n",
				"02_aide_matheus_thiago_conflitos.csv": conflictHead +
					"8,555,Epsilon,Rejected / A,Accepted / B,Rejected,A\n",
				"aceitos_consolidados.csv": acceptedHead +
					"Zeta  Paper,abs,https://doi.org/10.1/Z,,Thiago & Douglas\n",
			},
			wantScreened: [][]string{
				decisionHeader(),
				{"Elienaide e Diones", "2", "900", "10.1/a", "Alpha", "Accepted", "", "", "Accepted", ""},
				{"Elienaide e Diones", "3", "901", "10.1/g", "Gamma", "Accepted", "", "Consenso", "X=Rejected / Y=Accepted", "X=a / Y=b"},
				{"Elienaide e Diones", "5", "", "10.1/b", "Beta Study", "Rejected", "Out", "why", "Rejected", "Out"},
			},
			wantPending: [][]string{
				pendingHeader(),
				{"Aid\u00ea, Matheus e Thiago", "7", "", "10.1/d", "Delta", "pendente", "sem decis\u00e3o registrada"},
				{"Aid\u00ea, Matheus e Thiago", "8", "555", "", "Epsilon", "conflito", "parsifal: Rejected / A; planilha: Accepted / B"},
			},
			wantAccepted: [][]string{acceptedHeader(), {"10.1/z", "Zeta Paper", "Douglas e Thiago"}},
		},
		{
			name:    "accepted team is unknown",
			files:   map[string]string{"aceitos_consolidados.csv": acceptedHead + "T,a,10.1/x,,Equipe Fantasma\n"},
			wantErr: duplas.ErrUnknownPair,
		},
		{
			name:    "accepted list is missing a column",
			files:   map[string]string{"aceitos_consolidados.csv": "title,doi\nT,10.1/x\n"},
			wantErr: table.ErrNoColumn,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			outputs, err := Normalize(writeFixture(t, testCase.files))
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Normalize() err = %v, want %v", err, testCase.wantErr)
			}
			if testCase.wantErr != nil {
				return
			}
			checks := map[string][][]string{
				"triagem.csv":    testCase.wantScreened,
				"pendencias.csv": testCase.wantPending,
				"aceitos.csv":    testCase.wantAccepted,
			}
			for name, want := range checks {
				if got := outputRows(outputs, name); !slices.EqualFunc(got, want, slices.Equal) {
					t.Fatalf("%s = %q, want %q", name, got, want)
				}
			}
		})
	}
}
