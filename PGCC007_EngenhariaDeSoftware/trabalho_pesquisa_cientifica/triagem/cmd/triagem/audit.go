package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
	"time"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/audit"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/spreadsheet"
)

func (application app) audit(args []string) error {
	flags := flag.NewFlagSet("audit", flag.ContinueOnError)
	isApplying := flags.Bool("apply", false, "record objective rule verdicts on rows without validation or consensus")
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	findings, err := application.auditFindings()
	if err != nil {
		return err
	}
	err = application.writeOutput("auditoria.csv", func(writer io.Writer) error {
		return audit.WriteFindings(writer, findings)
	})
	if err != nil {
		return err
	}
	if err = application.say("%s", summarizeFindings(findings)); err != nil {
		return err
	}
	if !*isApplying {
		return nil
	}
	return application.applyRules(findings)
}

func (application app) auditFindings() (findings []audit.Finding, err error) {
	var records []screening.Record
	if records, err = application.store.All(); err != nil {
		return nil, err
	}
	byRow := make(map[int]screening.Record, len(records))
	for _, record := range records {
		byRow[record.Row] = record
	}
	var workbook *spreadsheet.Workbook
	if workbook, err = spreadsheet.Open(application.config.Spreadsheet); err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, workbook.Close()) }()

	var priority audit.Priority
	for _, criterion := range application.config.Criteria.Exclusion {
		priority = append(priority, criterion.Code)
	}
	detector, duplicates := audit.NewDetector(), audit.NewDuplicateIndex()
	for article, readErr := range workbook.Articles(screening.RowRange{First: 2, Last: application.config.Rows.Last}) {
		if readErr != nil {
			return nil, readErr
		}
		earlierRow := duplicates.Observe(article)
		if !application.config.Rows.Contains(article.Row) {
			continue
		}
		signals := detector.Inspect(article)
		signals.DuplicateOf = earlierRow
		record := byRow[article.Row]
		record.Row, record.Title = article.Row, article.Title
		findings = append(findings, audit.Check(signals, record, priority))
	}
	return findings, nil
}

func (application app) applyRules(findings []audit.Finding) error {
	for _, finding := range findings {
		if finding.Rule.IsEmpty() || finding.IsSettled() {
			continue
		}
		verdict := finding.Rule
		verdict.Reviewer, verdict.DecidedAt = "regras", time.Now().UTC()
		if err := application.saveVerdict(finding.Record.Row, screening.RoleRule, verdict); err != nil {
			return err
		}
	}
	return nil
}

func summarizeFindings(findings []audit.Finding) string {
	counts := make(map[audit.Issue]int)
	var queue strings.Builder
	for _, finding := range findings {
		for _, issue := range finding.Issues {
			counts[issue]++
		}
		open := finding.OpenIssues()
		if len(open) == 0 || finding.IsSettled() {
			continue
		}
		fmt.Fprintf(&queue, "%d\t%s\n", finding.Record.Row, audit.JoinIssues(open, ","))
	}
	var summary strings.Builder
	fmt.Fprintf(&summary, "audited %d rows\n", len(findings))
	for _, issue := range slices.Sorted(maps.Keys(counts)) {
		fmt.Fprintf(&summary, "  %-32s %d\n", issue, counts[issue])
	}
	return summary.String() + queue.String()
}
