package screening

import (
	"strings"
	"testing"
)

func TestLedgerWriteReport(t *testing.T) {
	t.Parallel()

	ledger := Ledger{Criteria: testCriteria(), Records: []Record{
		{Row: 3, DOI: "10.1/x", Title: "T", Initial: rejected("lang"), Validation: accepted(ConfidenceHigh)},
		{Row: 4, Initial: rejected("lang"), Consensus: rejected("not-secondary")},
		{Row: 5, Initial: accepted(ConfidenceHigh), Revision: rejected("not-secondary")},
		{Row: 6, Initial: accepted(ConfidenceHigh), Revision: accepted(ConfidenceHigh), Rule: rejected("lang")},
		{Row: 7, Comment: "capitulo", Initial: Verdict{Status: StatusAccepted, Rationale: "r"}},
	}}
	testCases := []struct {
		name string
		want string
	}{
		{"header", "row,doi,title,pre_consensus_status"},
		{"initial columns", "initial_status,initial_criterion,initial_confidence,initial_reviewer,initial_rationale,revision_status"},
		{"validation columns", "rule_rationale,validation_status,validation_criterion,validation_rationale,consensus_status"},
		{"validation beats initial before consensus", "3,10.1/x,T,Accepted,,high,validation"},
		{"consensus only in final", "Rejected,Nao esta em ingles,high,initial"},
		{"final label", "Rejected,Nao e um estudo secundario,\n"},
		{"rule beats revision", "6,,,Rejected,Nao esta em ingles,high,rule"},
		{"final comment", "Accepted,,capitulo\n"},
		{"revision beats initial", "5,,,Rejected,Nao e um estudo secundario,high,revision"},
	}
	var output strings.Builder
	if err := ledger.WriteReport(&output); err != nil {
		t.Fatalf("WriteReport() = %v", err)
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if !strings.Contains(output.String(), testCase.want) {
				t.Fatalf("report misses %q:\n%s", testCase.want, output.String())
			}
		})
	}
}

func TestLedgerWriteSheetColumns(t *testing.T) {
	t.Parallel()

	ledger := Ledger{Criteria: testCriteria(), Records: []Record{
		{Row: 10, Initial: accepted(ConfidenceHigh)},
		{Row: 12, Initial: rejected("lang")},
		{Row: 13, Comment: "nota", Initial: Verdict{Status: StatusRejected, Criterion: "gone"}},
	}}
	var output strings.Builder
	if err := ledger.WriteSheetColumns(&output, RowRange{First: 10, Last: 13}); err != nil {
		t.Fatalf("WriteSheetColumns() = %v", err)
	}
	want := "Accepted\t\t\nUnclassified\t\t\nRejected\tNao esta em ingles\t\nRejected\tgone\tnota\n"
	if output.String() != want {
		t.Fatalf("columns = %q, want %q", output.String(), want)
	}
}

func TestFlushWriteError(t *testing.T) {
	t.Parallel()

	if err := (Ledger{Criteria: testCriteria()}).WriteReport(failingWriter{}); err == nil {
		t.Fatal("WriteReport() = nil, want write error")
	}
}
