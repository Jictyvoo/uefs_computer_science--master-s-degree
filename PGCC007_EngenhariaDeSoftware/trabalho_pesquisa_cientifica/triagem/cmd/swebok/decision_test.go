package main

import (
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/swebok"
)

func TestDecide(t *testing.T) {
	t.Parallel()

	const (
		reasonBothOutside = "revisores concordam que n\u00e3o \u00e9 da engenharia de software"
		reasonDiverge     = "revisores divergem na KA principal"
		reasonNoPDF       = "revisores concordam, mas sem o artigo completo"
		reasonApproved    = "revisores concordam com o artigo completo"
	)

	outside := opinion{observation: observationOutsideSE}
	noAnswer := opinion{observation: observationNoAnswer}
	maintenance := opinion{area: swebok.Categorization{Principal: 7, Secondary: 9}}
	maintenanceOnly := opinion{area: swebok.Categorization{Principal: 7}}
	testingOpinion := opinion{area: swebok.Categorization{Principal: 5}}
	rejected := decision{status: decisionRejected, reason: reasonBothOutside}
	diverge := decision{status: decisionPending, reason: reasonDiverge}
	noPDF := decision{status: decisionPending, reason: reasonNoPDF}
	testCases := []struct {
		name   string
		first  opinion
		second opinion
		status pdfStatus
		want   decision
	}{
		{"both outside without pdf", outside, outside, pdfMissing, rejected},
		{"one outside", outside, maintenance, pdfFound, diverge},
		{"no answer", noAnswer, noAnswer, pdfFound, diverge},
		{"different principal", maintenance, testingOpinion, pdfFound, diverge},
		{"agree without pdf", maintenance, maintenance, pdfMissing, noPDF},
		{"agree with pdf of another study", maintenance, maintenance, pdfOther, noPDF},
		{
			"agree with pdf", maintenance, maintenance, pdfFound,
			decision{status: decisionApproved, reason: reasonApproved, area: maintenance.area},
		},
		{
			"different secondary", maintenance, maintenanceOnly, pdfFound,
			decision{status: decisionApproved, reason: reasonApproved, area: maintenanceOnly.area},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := decide(testCase.first, testCase.second, testCase.status)
			if got != testCase.want {
				t.Fatalf("decide() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestCompareWithPartner(t *testing.T) {
	t.Parallel()

	names := parties{own: "Jo\u00e3o", partner: "Daniel"}
	pending := decision{status: decisionPending}
	rejected := decision{status: decisionRejected}
	approved := decision{
		status: decisionApproved, area: swebok.Categorization{Principal: 7, Secondary: 9},
	}
	testCases := []struct {
		name    string
		own     decision
		partner swebok.Categorization
		want    string
	}{
		{"pending", pending, swebok.Categorization{Principal: 7}, "Jo\u00e3o pendente"},
		{"both reject", rejected, swebok.Categorization{}, "ambos rejeitam"},
		{
			"only own rejects", rejected, swebok.Categorization{Principal: 7},
			"s\u00f3 Jo\u00e3o rejeita",
		},
		{"only partner rejects", approved, swebok.Categorization{}, "s\u00f3 Daniel rejeita"},
		{"same principal", approved, swebok.Categorization{Principal: 7}, "mesma KA principal"},
		{
			"different principal", approved, swebok.Categorization{Principal: 9, Secondary: 7},
			"KA principal diferente",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := compareWithPartner(names, testCase.own, testCase.partner)
			if got != testCase.want {
				t.Fatalf("compareWithPartner() = %q, want %q", got, testCase.want)
			}
		})
	}
}
