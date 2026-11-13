package screening

import (
	"errors"
	"strings"
	"testing"
)

func TestLedgerWriteChoices(t *testing.T) {
	t.Parallel()

	ledger := Ledger{Criteria: testCriteria(), Records: []Record{
		{Row: 3, ParsifalID: "901", Comment: "Revisao sistematica", Initial: accepted(ConfidenceHigh)},
		{Row: 4, ParsifalID: "902", Comment: "Estudo primario", Initial: accepted(ConfidenceHigh), Consensus: rejected("not-secondary")},
	}}
	articles := []Article{
		{Row: 3, DOI: "10.1/a", Title: "Mapping", Authors: "Ada", Year: "2024", Venue: "EMSE", Abstract: "We map, SE."},
		{Row: 4, DOI: "10.1/b", Title: "Tool", Year: "2023"},
		{Row: 5, DOI: "10.1/c", Title: "Pending"},
	}
	testCases := []struct {
		name string
		want string
	}{
		{"header", "row,parsifal_id,doi,url,title,authors,year,venue,publisher,volume,pages,document_type,"},
		{"accepted with metadata", "3,901,10.1/a,,Mapping,Ada,2024,EMSE,,,,,,,,\"We map, SE.\",Accepted,,Revisao sistematica\n"},
		{"consensus decides", "4,902,10.1/b,,Tool,,2023,,,,,,,,,,Rejected,Nao e um estudo secundario,Estudo primario\n"},
		{"undecided row", "5,,10.1/c,,Pending,,,,,,,,,,,,,,\n"},
	}
	var output strings.Builder
	if err := ledger.WriteChoices(&output, articles); err != nil {
		t.Fatalf("WriteChoices() = %v", err)
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if !strings.Contains(output.String(), testCase.want) {
				t.Fatalf("choices misses %q:\n%s", testCase.want, output.String())
			}
		})
	}
}

func TestLedgerWriteChoicesWriteError(t *testing.T) {
	t.Parallel()

	err := (Ledger{Criteria: testCriteria()}).WriteChoices(failingWriter{}, []Article{{Row: 3}})
	if !errors.Is(err, errFailingWriter) {
		t.Fatalf("WriteChoices() = %v, want %v", err, errFailingWriter)
	}
}
