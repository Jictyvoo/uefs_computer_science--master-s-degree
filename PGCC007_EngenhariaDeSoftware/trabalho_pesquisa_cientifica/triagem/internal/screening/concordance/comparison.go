package concordance

import (
	"encoding/csv"
	"fmt"
	"io"
	"slices"
	"strconv"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/textkey"
)

type Reviewers struct {
	Own     string `json:"own"`
	Partner string `json:"partner"`
}

type Comparison struct {
	Agreement Agreement
	Criteria  screening.Criteria
	Reviewers Reviewers
}

func (comparison Comparison) WriteDivergences(writer io.Writer) error {
	own, partner := textkey.Fold(comparison.Reviewers.Own), textkey.Fold(comparison.Reviewers.Partner)
	rows := [][]string{{
		"row", "parsifal_id", "doi", "title", own + "_status", own + "_criterion",
		partner + "_status", partner + "_criterion", "final_status", "final_criterion",
	}}
	for _, pairing := range comparison.Agreement.Pairings {
		if pairing.IsFullyAgreed {
			continue
		}
		record := pairing.Record
		ours, final := record.Individual(), record.Final()
		rows = append(rows, []string{
			strconv.Itoa(record.Row), record.ParsifalID, record.DOI, record.Title,
			string(ours.Status), comparison.label(ours.Criterion),
			string(pairing.PartnerStatus), comparison.label(pairing.PartnerCriterion),
			string(final.Status), comparison.label(final.Criterion),
		})
	}
	return writeRows(writer, rows)
}

func (comparison Comparison) WriteTable(writer io.Writer) error {
	own, partner := comparison.Reviewers.Own, comparison.Reviewers.Partner
	rows := [][]string{{
		"Linha", "parsifal_id", "DOI", "T\u00edtulo",
		"Status " + own, "Status " + partner, "Status: concord\u00e2ncia",
		"Crit\u00e9rio " + own, "Crit\u00e9rio " + partner, "Crit\u00e9rio: concord\u00e2ncia",
		"Situa\u00e7\u00e3o", "Status consenso", "Crit\u00e9rio consenso", "Justificativa do consenso",
	}}
	pairings := slices.Clone(comparison.Agreement.Pairings)
	for _, record := range comparison.Agreement.Unmatched {
		pairings = append(pairings, Pairing{Record: record})
	}
	slices.SortFunc(pairings, func(left, right Pairing) int { return left.Record.Row - right.Record.Row })
	for _, pairing := range pairings {
		rows = append(rows, comparison.tableRow(pairing))
	}
	return writeRows(writer, rows)
}

func (comparison Comparison) tableRow(pairing Pairing) []string {
	const (
		pending  = "Pendente"
		agrees   = "Concorda"
		diverges = "Diverge"
	)
	record, ours := pairing.Record, pairing.Record.Individual()
	statusAgreement, criterionAgreement := diverges, "-"
	switch {
	case ours.IsEmpty() || pairing.PartnerStatus == "":
		statusAgreement = pending
	case pairing.IsStatusAgreed:
		statusAgreement = agrees
	}
	if ours.Status == screening.StatusRejected && pairing.PartnerStatus == screening.StatusRejected {
		criterionAgreement = diverges
		if pairing.IsFullyAgreed {
			criterionAgreement = agrees
		}
	}
	situation, final, justification := "OK", record.Final(), ""
	switch {
	case statusAgreement == pending:
		situation, final = "Aguardando", screening.Verdict{}
	case pairing.IsFullyAgreed:
	case record.Consensus.IsEmpty():
		situation, final = "Precisa consenso", screening.Verdict{}
	default:
		situation, justification = "Consenso feito", record.Comment
	}
	return []string{
		strconv.Itoa(record.Row), record.ParsifalID, record.DOI, record.Title,
		string(ours.Status), string(pairing.PartnerStatus), statusAgreement,
		comparison.label(ours.Criterion), comparison.label(pairing.PartnerCriterion), criterionAgreement,
		situation, string(final.Status), comparison.label(final.Criterion), justification,
	}
}

func (comparison Comparison) label(code screening.CriterionCode) string {
	return comparison.Criteria.Label(code)
}

func writeRows(writer io.Writer, rows [][]string) error {
	if err := csv.NewWriter(writer).WriteAll(rows); err != nil {
		return fmt.Errorf("write csv: %w", err)
	}
	return nil
}
