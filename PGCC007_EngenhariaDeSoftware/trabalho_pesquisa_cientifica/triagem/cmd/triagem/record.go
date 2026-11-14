package main

import (
	"flag"
	"fmt"
	"slices"
	"strings"
	"time"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening"
)

type recordInput struct {
	row                                  int
	role, status, criterion, confidence  string
	rationale, reviewer, comment, issues string
}

func (application app) record(args []string) error {
	flags := flag.NewFlagSet("record", flag.ContinueOnError)
	var input recordInput
	flags.IntVar(&input.row, "row", 0, "spreadsheet row")
	flags.StringVar(&input.role, "role", string(screening.RoleInitial), "initial | revision | rule | proposal | validation | consensus")
	flags.StringVar(&input.status, "status", "", "accepted | rejected")
	flags.StringVar(&input.criterion, "criterion", "", "exclusion criterion code, only when rejected")
	flags.StringVar(&input.confidence, "confidence", "", "high | medium | low")
	flags.StringVar(&input.rationale, "rationale", "", "short justification")
	flags.StringVar(&input.reviewer, "reviewer", "", "reviewer who decided")
	flags.StringVar(&input.comment, "comment", "", "note exported to the comments column")
	flags.StringVar(&input.issues, "resolves", "", "comma-separated audit issues this verdict settles")
	if err := parseFlags(flags, args); err != nil {
		return err
	}
	role, verdict, err := application.verdict(input)
	if err != nil {
		return err
	}
	if err = application.saveVerdict(input.row, role, verdict); err != nil {
		return err
	}
	return application.amend(input.row, input.annotate)
}

func (application app) verdict(input recordInput) (screening.Role, screening.Verdict, error) {
	role, err := screening.ParseRole(input.role)
	if err != nil {
		return "", screening.Verdict{}, err
	}
	status, err := screening.ParseStatus(input.status)
	if err != nil {
		return "", screening.Verdict{}, err
	}
	var confidence screening.Confidence
	if input.confidence != "" {
		if confidence, err = screening.ParseConfidence(input.confidence); err != nil {
			return "", screening.Verdict{}, err
		}
	}
	if role.RequiresConfidence() && confidence == "" {
		return "", screening.Verdict{}, ErrMissingConfidence
	}
	decided := screening.Verdict{
		Status:     status,
		Criterion:  screening.CriterionCode(input.criterion),
		Confidence: confidence,
		Rationale:  input.rationale,
		Reviewer:   input.reviewer,
		DecidedAt:  time.Now().UTC(),
	}
	if err = decided.Validate(application.config.Criteria); err != nil {
		return "", screening.Verdict{}, fmt.Errorf("validate verdict: %w", err)
	}
	if decided.Criterion != "" {
		canonical, _ := application.config.Criteria.ExclusionByCode(decided.Criterion)
		decided.Criterion = canonical.Code
	}
	return role, decided, nil
}

func (input recordInput) annotate(stored screening.Record) screening.Record {
	if input.comment != "" {
		stored.Comment = strings.TrimSpace(input.comment)
	}
	for issue := range strings.SplitSeq(input.issues, ",") {
		if issue = strings.TrimSpace(issue); issue != "" && !slices.Contains(stored.Resolved, issue) {
			stored.Resolved = append(stored.Resolved, issue)
		}
	}
	return stored
}
