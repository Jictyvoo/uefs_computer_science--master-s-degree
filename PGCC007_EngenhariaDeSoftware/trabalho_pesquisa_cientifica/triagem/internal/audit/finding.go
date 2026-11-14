package audit

import (
	"fmt"
	"slices"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening"
)

const (
	CodeDuplicate    screening.CriterionCode = "duplicate"
	CodeLanguage     screening.CriterionCode = "lang"
	CodeShort        screening.CriterionCode = "short"
	CodeIncomplete   screening.CriterionCode = "incomplete"
	CodeProtocol     screening.CriterionCode = "protocol"
	CodeNotSecondary screening.CriterionCode = "not-secondary"
	CodeNotSE        screening.CriterionCode = "not-se"
)

const maxShortPages = 4

type Issue string

const (
	IssueMissedDuplicate         Issue = "missed-duplicate"
	IssueMissedLanguage          Issue = "missed-language"
	IssueLanguageWithoutEvidence Issue = "language-without-evidence"
	IssueMissedShort             Issue = "missed-short"
	IssueShortWithoutPages       Issue = "short-without-pages"
	IssueMissedIncomplete        Issue = "missed-incomplete"
	IssueMissedProtocol          Issue = "missed-protocol"
	IssueAcceptedWithoutReview   Issue = "accepted-without-review-marker"
	IssueAcceptedProtocol        Issue = "accepted-protocol"
	IssueAcceptedMixed           Issue = "accepted-with-empirical-part"
	IssueAcceptedChapter         Issue = "accepted-book-chapter"
	IssueAcceptedEducation       Issue = "accepted-education"
	IssueAcceptedOutsideSE       Issue = "accepted-without-se-term"
	IssueRejectedReview          Issue = "rejected-despite-review-method"
)

type Finding struct {
	Record  screening.Record
	Signals Signals
	Issues  []Issue
	Rule    screening.Verdict
}

func Check(signals Signals, record screening.Record, priority Priority) Finding {
	final := record.Final()
	finding := Finding{Record: record, Signals: signals, Rule: objectiveVerdict(signals)}
	if !finding.Rule.IsEmpty() && finding.Rule.Status == final.Status && finding.Rule.Criterion == final.Criterion {
		finding.Rule = screening.Verdict{}
	}
	if final.IsEmpty() {
		return finding
	}
	finding.Issues = append(objectiveIssues(signals, final, priority), contentIssues(signals, final)...)
	return finding
}

func (finding Finding) OpenIssues() []Issue {
	var open []Issue
	for _, issue := range finding.Issues {
		if !slices.Contains(finding.Record.Resolved, string(issue)) {
			open = append(open, issue)
		}
	}
	return open
}

func (finding Finding) IsSettled() bool {
	return !finding.Record.Validation.IsEmpty() || !finding.Record.Consensus.IsEmpty()
}

func objectiveVerdict(signals Signals) screening.Verdict {
	switch {
	case signals.DuplicateOf > 0:
		return screening.Verdict{
			Status: screening.StatusRejected, Criterion: CodeDuplicate, Confidence: screening.ConfidenceHigh,
			Rationale: fmt.Sprintf("Regra: mesmo DOI ou titulo da linha %d.", signals.DuplicateOf),
		}
	case signals.IsNonEnglish:
		return screening.Verdict{
			Status: screening.StatusRejected, Criterion: CodeLanguage, Confidence: screening.ConfidenceHigh,
			Rationale: "Regra: titulo e resumo com predominancia de palavras de outro idioma.",
		}
	case signals.IsShort:
		return screening.Verdict{
			Status: screening.StatusRejected, Criterion: CodeShort, Confidence: screening.ConfidenceHigh,
			Rationale: "Regra: campo de paginas soma 4 paginas ou menos.",
		}
	default:
		return screening.Verdict{}
	}
}

type issueCheck struct {
	issue    Issue
	isRaised bool
}

func raised(checks ...issueCheck) []Issue {
	var issues []Issue
	for _, check := range checks {
		if check.isRaised {
			issues = append(issues, check.issue)
		}
	}
	return issues
}

func objectiveIssues(signals Signals, final screening.Verdict, priority Priority) []Issue {
	rank := priority.rank(final.Criterion)
	isMissed := func(isPresent bool, code screening.CriterionCode) bool {
		return isPresent && rank > priority.rank(code)
	}
	isRejected := final.Status == screening.StatusRejected
	return raised(
		issueCheck{IssueMissedDuplicate, signals.DuplicateOf > 0 && final.Criterion != CodeDuplicate},
		issueCheck{IssueMissedLanguage, isMissed(signals.IsNonEnglish, CodeLanguage)},
		issueCheck{IssueLanguageWithoutEvidence, !signals.IsNonEnglish && final.Criterion == CodeLanguage},
		issueCheck{IssueMissedShort, isMissed(signals.IsShort, CodeShort)},
		issueCheck{IssueShortWithoutPages, signals.PageCount > maxShortPages && final.Criterion == CodeShort},
		issueCheck{IssueMissedIncomplete, isMissed(signals.IsIncomplete, CodeIncomplete)},
		issueCheck{IssueMissedProtocol, isMissed(signals.HasProtocol && isRejected, CodeProtocol)},
	)
}

type Priority []screening.CriterionCode

func (priority Priority) rank(code screening.CriterionCode) int {
	if index := slices.Index(priority, code); index >= 0 {
		return index
	}
	return len(priority)
}

func contentIssues(signals Signals, final screening.Verdict) []Issue {
	if final.Status == screening.StatusRejected {
		return raised(issueCheck{IssueRejectedReview, final.Criterion == CodeNotSecondary && signals.isPlainReview()})
	}
	return raised(
		issueCheck{IssueAcceptedWithoutReview, !signals.HasReviewTitle && !signals.HasReviewMethod},
		issueCheck{IssueAcceptedProtocol, signals.HasProtocol},
		issueCheck{IssueAcceptedMixed, signals.HasEmpiricalPart},
		issueCheck{IssueAcceptedChapter, signals.IsBookChapter && !signals.HasReviewMethod},
		issueCheck{IssueAcceptedEducation, signals.IsEducation},
		issueCheck{IssueAcceptedOutsideSE, !signals.HasSETerm},
	)
}
