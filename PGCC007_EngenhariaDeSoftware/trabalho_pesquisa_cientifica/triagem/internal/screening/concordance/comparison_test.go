package concordance

import (
	"errors"
	"io"
	"strings"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening"
)

func testComparison() Comparison {
	return Comparison{
		Criteria:  testCriteria(),
		Reviewers: Reviewers{Own: "jictyvoo", Partner: "Daniel"},
		Agreement: Agreement{
			Pairings: []Pairing{
				{
					Record:        screening.Record{Row: 7, DOI: "f", Title: "V", Initial: rejected("lang")},
					PartnerStatus: screening.StatusRejected, PartnerCriterion: "not-secondary", IsStatusAgreed: true,
				},
				{
					Record: screening.Record{
						Row: 5, ParsifalID: "77", DOI: "d", Title: "T", Comment: "nota",
						Initial: accepted(screening.ConfidenceHigh), Consensus: rejected("not-secondary"),
					},
					PartnerStatus: screening.StatusRejected, PartnerCriterion: "not-secondary",
				},
				{
					Record:        screening.Record{Row: 6, DOI: "e", Title: "U", Initial: rejected("lang")},
					PartnerStatus: screening.StatusRejected, PartnerCriterion: "lang", IsStatusAgreed: true, IsFullyAgreed: true,
				},
			},
			Unmatched: []screening.Record{{Row: 3, DOI: "a", Title: "S", Initial: accepted(screening.ConfidenceHigh)}},
		},
	}
}

func TestComparisonWrite(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		write func(Comparison, io.Writer) error
		want  string
	}{
		{
			"divergences", Comparison.WriteDivergences,
			"row,parsifal_id,doi,title,jictyvoo_status,jictyvoo_criterion,daniel_status,daniel_criterion," +
				"final_status,final_criterion\n" +
				"7,,f,V,Rejected,Nao esta em ingles,Rejected,Nao e um estudo secundario,Rejected,Nao esta em ingles\n" +
				"5,77,d,T,Accepted,,Rejected,Nao e um estudo secundario,Rejected,Nao e um estudo secundario\n",
		},
		{
			"table", Comparison.WriteTable,
			"Linha,parsifal_id,DOI,T\u00edtulo,Status jictyvoo,Status Daniel,Status: concord\u00e2ncia," +
				"Crit\u00e9rio jictyvoo,Crit\u00e9rio Daniel,Crit\u00e9rio: concord\u00e2ncia,Situa\u00e7\u00e3o," +
				"Status consenso,Crit\u00e9rio consenso,Justificativa do consenso\n" +
				"3,,a,S,Accepted,,Pendente,,,-,Aguardando,,,\n" +
				"5,77,d,T,Accepted,Rejected,Diverge,,Nao e um estudo secundario,-,Consenso feito," +
				"Rejected,Nao e um estudo secundario,nota\n" +
				"6,,e,U,Rejected,Rejected,Concorda,Nao esta em ingles,Nao esta em ingles,Concorda,OK," +
				"Rejected,Nao esta em ingles,\n" +
				"7,,f,V,Rejected,Rejected,Concorda,Nao esta em ingles,Nao e um estudo secundario,Diverge," +
				"Precisa consenso,,,\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			var output strings.Builder
			if err := testCase.write(testComparison(), &output); err != nil {
				t.Fatalf("write = %v", err)
			}
			if output.String() != testCase.want {
				t.Fatalf("output = %q, want %q", output.String(), testCase.want)
			}
			if err := testCase.write(testComparison(), failingWriter{}); !errors.Is(err, errFailingWriter) {
				t.Fatalf("write to failing writer = %v, want %v", err, errFailingWriter)
			}
		})
	}
}
