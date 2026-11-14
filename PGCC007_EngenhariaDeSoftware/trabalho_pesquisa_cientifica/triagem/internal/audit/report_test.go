package audit

import (
	"errors"
	"strings"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening"
)

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func TestWriteFindings(t *testing.T) {
	t.Parallel()

	findings := []Finding{{
		Record:  screening.Record{Row: 7, Title: "T", Initial: verdict(screening.StatusAccepted, "")},
		Signals: Signals{PageCount: 3, IsShort: true, HasSETerm: true},
		Issues:  []Issue{IssueMissedShort, IssueAcceptedProtocol},
		Rule:    verdict(screening.StatusRejected, CodeShort),
	}}
	findings[0].Record.Resolved = []string{"missed-short"}
	var output strings.Builder
	if err := WriteFindings(&output, findings); err != nil {
		t.Fatalf("WriteFindings() = %v", err)
	}
	if !strings.HasPrefix(output.String(), "row,title,final_status,final_criterion,settled,page_count,") {
		t.Fatalf("findings csv header = %q", output.String())
	}
	want := "7,T,Accepted,,false,3,short-pages;se-term,missed-short;accepted-protocol,accepted-protocol,Rejected,short\n"
	if !strings.HasSuffix(output.String(), want) {
		t.Fatalf("findings csv = %q, want suffix %q", output.String(), want)
	}
}

func TestWriteFindingsError(t *testing.T) {
	t.Parallel()

	if err := WriteFindings(failingWriter{}, nil); err == nil {
		t.Fatal("WriteFindings() = nil, want write error")
	}
}
