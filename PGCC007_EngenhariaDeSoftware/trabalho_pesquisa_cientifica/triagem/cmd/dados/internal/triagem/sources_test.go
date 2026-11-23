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

func TestReadOptional(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	present := filepath.Join(dir, "present.csv")
	if err := os.WriteFile(present, []byte("a,b\n1,2\n"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	testCases := []struct {
		name        string
		path        string
		wantHeader  []string
		wantRecords int
		isFailure   bool
	}{
		{"missing file is an empty table", filepath.Join(dir, "missing.csv"), nil, 0, false},
		{"present file is read", present, []string{"a", "b"}, 1, false},
		{"unreadable path fails", dir, nil, 0, true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := readOptional(testCase.path)
			if testCase.isFailure != (err != nil) {
				t.Fatalf("readOptional() err = %v, want failure %v", err, testCase.isFailure)
			}
			if !slices.Equal(got.Header, testCase.wantHeader) || len(got.Records) != testCase.wantRecords {
				t.Fatalf("readOptional() = %v, want header %v and %d records",
					got, testCase.wantHeader, testCase.wantRecords)
			}
		})
	}
}

func TestParsifalIDs(t *testing.T) {
	t.Parallel()

	const reportHead = "line,article_id,title,result,before,after,error\n"
	pair := duplas.All()[0]
	testCases := []struct {
		name  string
		files map[string]string
		want  map[string]string
	}{
		{"no reports", nil, map[string]string{}},
		{
			"titles are keyed without case, spacing or punctuation",
			map[string]string{pair.Slug + "_envio_parsifal.csv": reportHead + "2,900,\"Alpha, Study!\",updated,,,\n"},
			map[string]string{"alphastudy": "900"},
		},
		{
			"reports of the three kinds are merged",
			map[string]string{
				pair.Slug + "_envio_parsifal.csv":          reportHead + "2,900,Alpha,updated,,,\n",
				pair.Slug + "_previa_parsifal.csv":         reportHead + "3,901,Beta,updated,,,\n",
				pair.Slug + "_consenso_envio_parsifal.csv": reportHead + "4,902,Gamma,updated,,,\n",
			},
			map[string]string{"alpha": "900", "beta": "901", "gamma": "902"},
		},
		{
			"same title with the same id is kept",
			map[string]string{
				pair.Slug + "_envio_parsifal.csv":  reportHead + "2,900,Alpha,updated,,,\n",
				pair.Slug + "_previa_parsifal.csv": reportHead + "5,900,alpha,updated,,,\n",
			},
			map[string]string{"alpha": "900"},
		},
		{
			"same title with another id is ambiguous",
			map[string]string{
				pair.Slug + "_envio_parsifal.csv":  reportHead + "2,900,Alpha,updated,,,\n",
				pair.Slug + "_previa_parsifal.csv": reportHead + "5,901,alpha,updated,,,\n",
			},
			map[string]string{"alpha": ""},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := parsifalIDs(sourceDir(writeFixture(t, testCase.files)), pair)
			if err != nil {
				t.Fatalf("parsifalIDs() = %v", err)
			}
			if len(got) != len(testCase.want) {
				t.Fatalf("parsifalIDs() = %v, want %v", got, testCase.want)
			}
			for title, want := range testCase.want {
				if got[title] != want {
					t.Fatalf("parsifalIDs()[%q] = %q, want %q", title, got[title], want)
				}
			}
		})
	}
}

func TestDecisions(t *testing.T) {
	t.Parallel()

	const consensusHead = "row,title,doi,status,exclusion_criterion,justification,original_status,original_criterion\n"
	pair := duplas.All()[0]
	testCases := []struct {
		name     string
		files    map[string]string
		wantRows []string
		wantErr  error
	}{
		{
			name: "main and consensus rows come out in row order",
			files: map[string]string{
				pair.Slug + ".csv": decisionsHead +
					"5,,Beta,,Rejected,Out,,,\n2,,Alpha,,Accepted,,,,\n",
				pair.Slug + "_consenso.csv": consensusHead + "3,Gamma,,Accepted,,,,\n",
			},
			wantRows: []string{"2", "3", "5"},
		},
		{name: "no rows", wantRows: nil},
		{
			name:    "main file lacks columns",
			files:   map[string]string{pair.Slug + ".csv": "row\n"},
			wantErr: table.ErrNoColumn,
		},
		{
			name:    "main file is missing",
			files:   map[string]string{pair.Slug + ".csv": ""},
			wantErr: table.ErrNoColumn,
		},
		{
			name: "consensus file lacks columns",
			files: map[string]string{
				pair.Slug + "_consenso.csv": "row\n1\n",
			},
			wantErr: table.ErrNoColumn,
		},
		{
			name:    "row is not a number",
			files:   map[string]string{pair.Slug + ".csv": decisionsHead + "x,,T,,Accepted,,,,\n"},
			wantErr: ErrBadRow,
		},
		{
			name:    "status is neither accepted nor rejected",
			files:   map[string]string{pair.Slug + ".csv": decisionsHead + "1,,T,,Unclassified,,,,\n"},
			wantErr: ErrBadStatus,
		},
		{
			name: "consensus repeats a decided row",
			files: map[string]string{
				pair.Slug + ".csv":          decisionsHead + "2,,T,,Accepted,,,,\n",
				pair.Slug + "_consenso.csv": consensusHead + "2,T,,Accepted,,,,\n",
			},
			wantErr: ErrDuplicateRow,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := decisions(sourceDir(writeFixture(t, testCase.files)), pair)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("decisions() err = %v, want %v", err, testCase.wantErr)
			}
			var rows []string
			for _, entry := range got {
				rows = append(rows, entry.cells[1])
			}
			if !slices.Equal(rows, testCase.wantRows) {
				t.Fatalf("decisions() rows = %v, want %v", rows, testCase.wantRows)
			}
		})
	}
}

func TestNewDecision(t *testing.T) {
	t.Parallel()

	pair := duplas.All()[0]
	ids := map[string]string{"alpha": "900"}
	testCases := []struct {
		name    string
		record  table.Record
		want    []string
		wantErr error
	}{
		{
			name: "id comes from the title when the record has none",
			record: table.Record{
				"row": " 4 ", "title": "Alpha", "doi": "https://doi.org/10.1/A", "status": "Accepted",
				"justification": " ok ",
			},
			want: []string{pair.Name, "4", "900", "10.1/a", "Alpha", "Accepted", "", "ok", "", ""},
		},
		{
			name:   "id of the record wins",
			record: table.Record{"row": "4", "parsifal_id": "7", "title": "Alpha", "status": "Rejected"},
			want:   []string{pair.Name, "4", "7", "", "Alpha", "Rejected", "", "", "", ""},
		},
		{name: "row is not a number", record: table.Record{"row": "x", "status": "Accepted"}, wantErr: ErrBadRow},
		{name: "status is not valid", record: table.Record{"row": "1", "status": "Pending"}, wantErr: ErrBadStatus},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := newDecision(pair, testCase.record, ids)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("newDecision() err = %v, want %v", err, testCase.wantErr)
			}
			if err == nil && !slices.Equal(got.cells, testCase.want) {
				t.Fatalf("newDecision() cells = %q, want %q", got.cells, testCase.want)
			}
		})
	}
}
