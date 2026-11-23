package categorizacao

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/duplas"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/table"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/swebok"
)

func writeConsolidated(t *testing.T, content string) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, Stage, "fontes")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if content != "" {
		if err := os.WriteFile(filepath.Join(dir, "consolidado.csv"), []byte(content), 0o600); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
	return root
}

func sourceHead() string {
	return strings.Join(sourceColumns(), ",") + "\n"
}

func TestNormalize(t *testing.T) {
	t.Parallel()

	const full = "1.0,01 - Elienaide e Diones,A  Study,2018.0,Article,https://doi.org/10.1/X,u,18 - Engineering Foundations," +
		",Concord\u00e2ncia direta,note,Jaime e Lucas: 11 - Software Engineering Models and Methods,Sim\n"
	const bare = "2.0,Nenhuma (ID sem dupla),B,2019.0,,,," + OutOfScope + ",16 - Computing Foundations,Consenso da dupla,,,\n"

	testCases := []struct {
		name    string
		content string
		missing bool
		want    [][]string
		wantErr error
	}{
		{
			name:    "values are normalized",
			content: sourceHead() + full + bare,
			want: [][]string{
				normalizedHeader(),
				{
					"1", "1", "Elienaide e Diones", "A Study", "2018", "Article", "10.1/x", "u",
					"18 - Engineering Foundations", "", "Concord\u00e2ncia direta", "note", "Jaime e Lucas",
					"11 - Software Engineering Models and Methods", "Sim",
				},
				{
					"2", "", "", "B", "2019", "", "", "", OutOfScope, "16 - Computing Foundations",
					"Consenso da dupla", "", "", "", "",
				},
			},
		},
		{
			name:    "alias of an area is completed",
			content: sourceHead() + "3.0,05 - Daniel e Jo\u00e3o,C,2020.0,,,,05 - software testing,,x,,,\n",
			want: [][]string{
				normalizedHeader(),
				{"3", "5", "Daniel e Jo\u00e3o", "C", "2020", "", "", "", "05 - Software Testing", "", "x", "", "", "", ""},
			},
		},
		{
			name:    "unknown area",
			content: sourceHead() + "1.0,01 - Elienaide e Diones,A,2018.0,,,,99 - Nothing,,x,,,\n",
			wantErr: swebok.ErrUnknownKA,
		},
		{
			name:    "unknown secondary area",
			content: sourceHead() + "1.0,01 - Elienaide e Diones,A,2018.0,,,,,99 - Nothing,x,,,\n",
			wantErr: swebok.ErrUnknownKA,
		},
		{
			name:    "unknown pair",
			content: sourceHead() + "1.0,Equipe Fantasma,A,2018.0,,,,,,x,,,\n",
			wantErr: duplas.ErrUnknownPair,
		},
		{
			name:    "unknown pair in the second opinion",
			content: sourceHead() + "1.0,01 - Elienaide e Diones,A,2018.0,,,,,,x,,Equipe Fantasma: 05 - Software Testing,Sim\n",
			wantErr: duplas.ErrUnknownPair,
		},
		{
			name:    "unknown area in the second opinion",
			content: sourceHead() + "1.0,01 - Elienaide e Diones,A,2018.0,,,,,,x,,Jaime e Lucas: 99 - Nothing,Sim\n",
			wantErr: swebok.ErrUnknownKA,
		},
		{
			name:    "id is not whole",
			content: sourceHead() + "1.5,01 - Elienaide e Diones,A,2018.0,,,,,,x,,,\n",
			wantErr: ErrBadNumber,
		},
		{
			name:    "year is not a number",
			content: sourceHead() + "1.0,01 - Elienaide e Diones,A,abc,,,,,,x,,,\n",
			wantErr: ErrBadNumber,
		},
		{name: "missing column", content: "ID,Dupla\n1,x\n", wantErr: table.ErrNoColumn},
		{name: "missing file", missing: true, wantErr: os.ErrNotExist},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			content := testCase.content
			if testCase.missing {
				content = ""
			}
			outputs, err := Normalize(writeConsolidated(t, content))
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
