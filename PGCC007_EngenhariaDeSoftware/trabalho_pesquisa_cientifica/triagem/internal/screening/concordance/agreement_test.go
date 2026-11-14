package concordance

import (
	"math"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening"
)

func TestCompare(t *testing.T) {
	t.Parallel()

	records := []screening.Record{
		{Row: 10, DOI: "10.1/A", Initial: accepted(screening.ConfidenceHigh)},
		{Row: 11, DOI: "10.1/b", Initial: rejected("lang")},
		{Row: 12, Title: "Same  Title", Initial: rejected("lang"), Validation: rejected("not-secondary")},
		{Row: 13, DOI: "10.1/missing", Initial: rejected("lang")},
		{Row: 14, DOI: "10.1/undecided"},
		{Row: 15, DOI: "10.1/unclassified", Initial: rejected("lang")},
		{Row: 16, DOI: "10.1/stray", Initial: accepted(screening.ConfidenceHigh)},
		{Row: 17, DOI: "10.1/alias", Initial: rejected("not-secondary")},
	}
	partner := []screening.Article{
		{Row: 2, DOI: "10.1/a", Status: "Accepted"},
		{Row: 3, DOI: "10.1/b", Status: "Rejected", ExclusionCriterion: "Nao e um estudo secundario"},
		{Row: 4, Title: "same title", Status: "rejected", ExclusionCriterion: "Nao e um estudo secundario"},
		{Row: 5, DOI: "10.1/undecided", Status: "Rejected", ExclusionCriterion: "Nao esta em ingles"},
		{Row: 6, DOI: "10.1/unclassified", Status: "Unclassified"},
		{Row: 7, DOI: "10.1/stray", Status: "Accepted", ExclusionCriterion: "Nao esta em ingles"},
		{Row: 8, DOI: "10.1/alias", Status: "Rejected", ExclusionCriterion: "N\u00e3o \u00e9 uma estudo secund\u00e1rio"},
	}
	testCases := []struct {
		name          string
		row           int
		wantStatus    bool
		wantFull      bool
		wantUnmatched bool
	}{
		{"doi match full agreement", 10, true, true, false},
		{"status agrees criterion differs", 11, true, false, false},
		{"title match uses validation verdict", 12, true, true, false},
		{"missing in partner", 13, false, false, true},
		{"undecided on our side", 14, false, false, true},
		{"partner unclassified", 15, false, false, true},
		{"criterion ignored on accepted", 16, true, true, false},
		{"partner alias label", 17, true, true, false},
	}
	agreement := Compare(records, partner, testCriteria())
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			for _, record := range agreement.Unmatched {
				if record.Row == testCase.row {
					if !testCase.wantUnmatched {
						t.Fatalf("row %d unexpectedly unmatched", testCase.row)
					}
					return
				}
			}
			for _, pairing := range agreement.Pairings {
				if pairing.Record.Row != testCase.row {
					continue
				}
				if pairing.IsStatusAgreed != testCase.wantStatus || pairing.IsFullyAgreed != testCase.wantFull {
					t.Fatalf("row %d agreed status=%v full=%v", testCase.row, pairing.IsStatusAgreed, pairing.IsFullyAgreed)
				}
				return
			}
			t.Fatalf("row %d missing from result", testCase.row)
		})
	}
}

func TestCohenKappa(t *testing.T) {
	t.Parallel()

	pair := func(ours, theirs screening.Status) Pairing {
		verdict := screening.Verdict{Status: ours}
		return Pairing{Record: screening.Record{Initial: verdict}, PartnerStatus: theirs, IsStatusAgreed: ours == theirs}
	}
	testCases := []struct {
		name     string
		pairings []Pairing
		want     float64
	}{
		{"empty", nil, 0},
		{"perfect mixed", []Pairing{pair(screening.StatusAccepted, screening.StatusAccepted), pair(screening.StatusRejected, screening.StatusRejected)}, 1},
		{"all same category", []Pairing{pair(screening.StatusRejected, screening.StatusRejected)}, 1},
		{"textbook", []Pairing{
			pair(screening.StatusAccepted, screening.StatusAccepted), pair(screening.StatusAccepted, screening.StatusRejected),
			pair(screening.StatusRejected, screening.StatusRejected), pair(screening.StatusRejected, screening.StatusRejected),
		}, 0.5},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := cohenKappa(testCase.pairings); math.Abs(got-testCase.want) > 1e-9 {
				t.Fatalf("kappa = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestAgreementStatusAgreements(t *testing.T) {
	t.Parallel()

	agreement := Agreement{Pairings: []Pairing{{IsStatusAgreed: true}, {}, {IsStatusAgreed: true}}}
	if got := agreement.StatusAgreements(); got != 2 {
		t.Fatalf("StatusAgreements() = %d, want 2", got)
	}
}
