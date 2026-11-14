package audit

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func WriteFindings(writer io.Writer, findings []Finding) error {
	sheet := csv.NewWriter(writer)
	rows := [][]string{{
		"row", "title", "final_status", "final_criterion", "settled",
		"page_count", "signals", "issues", "open_issues", "rule_status", "rule_criterion",
	}}
	for _, finding := range findings {
		final := finding.Record.Final()
		rows = append(rows, []string{
			strconv.Itoa(finding.Record.Row), finding.Record.Title, string(final.Status), string(final.Criterion),
			strconv.FormatBool(finding.IsSettled()), strconv.Itoa(finding.Signals.PageCount),
			strings.Join(finding.Signals.Names(), ";"), JoinIssues(finding.Issues, ";"),
			JoinIssues(finding.OpenIssues(), ";"),
			string(finding.Rule.Status), string(finding.Rule.Criterion),
		})
	}
	if err := sheet.WriteAll(rows); err != nil {
		return fmt.Errorf("write findings: %w", err)
	}
	return nil
}

func JoinIssues(issues []Issue, separator string) string {
	names := make([]string, 0, len(issues))
	for _, issue := range issues {
		names = append(names, string(issue))
	}
	return strings.Join(names, separator)
}
