package screening

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
)

type Ledger struct {
	Records  []Record
	Criteria Criteria
}

func (ledger Ledger) WriteReport(writer io.Writer) error {
	sheet := csv.NewWriter(writer)
	rows := [][]string{{
		"row", "doi", "title",
		"pre_consensus_status", "pre_consensus_criterion", "pre_consensus_confidence", "pre_consensus_by",
		"initial_status", "initial_criterion", "initial_confidence", "initial_reviewer", "initial_rationale",
		"revision_status", "revision_criterion", "revision_confidence", "revision_reviewer", "revision_rationale",
		"rule_status", "rule_criterion", "rule_rationale",
		"validation_status", "validation_criterion", "validation_rationale",
		"consensus_status", "consensus_criterion", "consensus_rationale",
		"final_status", "final_criterion", "final_comment",
	}}
	for _, record := range ledger.Records {
		individual := record.Individual()
		individualBy := RoleInitial
		switch {
		case !record.Validation.IsEmpty():
			individualBy = RoleValidation
		case !record.Rule.IsEmpty():
			individualBy = RoleRule
		case !record.Revision.IsEmpty():
			individualBy = RoleRevision
		}
		final := record.Final()
		rows = append(rows, []string{
			strconv.Itoa(record.Row), record.DOI, record.Title,
			string(individual.Status), ledger.Criteria.Label(individual.Criterion),
			string(individual.Confidence), string(individualBy),
			string(record.Initial.Status), string(record.Initial.Criterion), string(record.Initial.Confidence),
			record.Initial.Reviewer, record.Initial.Rationale,
			string(record.Revision.Status), string(record.Revision.Criterion), string(record.Revision.Confidence),
			record.Revision.Reviewer, record.Revision.Rationale,
			string(record.Rule.Status), string(record.Rule.Criterion), record.Rule.Rationale,
			string(record.Validation.Status), string(record.Validation.Criterion), record.Validation.Rationale,
			string(record.Consensus.Status), string(record.Consensus.Criterion), record.Consensus.Rationale,
			string(final.Status), ledger.Criteria.Label(final.Criterion), record.Comment,
		})
	}
	return flush(sheet, rows)
}

func (ledger Ledger) WriteSheetColumns(writer io.Writer, rowRange RowRange) error {
	byRow := make(map[int]Record, len(ledger.Records))
	for _, record := range ledger.Records {
		byRow[record.Row] = record
	}
	const unclassified = "Unclassified"
	sheet := csv.NewWriter(writer)
	sheet.Comma = '\t'
	rows := make([][]string, 0, rowRange.Last-rowRange.First+1)
	for row := rowRange.First; row <= rowRange.Last; row++ {
		record := byRow[row]
		final := record.Final()
		if final.IsEmpty() {
			rows = append(rows, []string{unclassified, "", ""})
			continue
		}
		rows = append(rows, []string{
			string(final.Status), ledger.Criteria.Label(final.Criterion), record.Comment,
		})
	}
	return flush(sheet, rows)
}

func flush(sheet *csv.Writer, rows [][]string) error {
	if err := sheet.WriteAll(rows); err != nil {
		return fmt.Errorf("write csv: %w", err)
	}
	return nil
}
