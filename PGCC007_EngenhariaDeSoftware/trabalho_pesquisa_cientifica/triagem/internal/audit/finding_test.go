package audit

import (
	"slices"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening"
)

func verdict(status screening.Status, code screening.CriterionCode) screening.Verdict {
	return screening.Verdict{Status: status, Criterion: code, Confidence: screening.ConfidenceHigh, Rationale: "r"}
}

type checkCase struct {
	name       string
	signals    Signals
	record     screening.Record
	wantIssues []Issue
	wantRule   screening.CriterionCode
}

func runCheckCases(t *testing.T, testCases []checkCase) {
	t.Helper()
	priority := Priority{CodeDuplicate, CodeLanguage, CodeShort, CodeIncomplete, CodeProtocol, CodeNotSecondary, CodeNotSE}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			finding := Check(testCase.signals, testCase.record, priority)
			if !slices.Equal(finding.Issues, testCase.wantIssues) {
				t.Fatalf("issues = %v, want %v", finding.Issues, testCase.wantIssues)
			}
			if finding.Rule.Criterion != testCase.wantRule {
				t.Fatalf("rule = %q, want %q", finding.Rule.Criterion, testCase.wantRule)
			}
		})
	}
}

func plainReview() Signals {
	return Signals{HasReviewTitle: true, HasReviewMethod: true, HasSETerm: true}
}

func TestCheckObjective(t *testing.T) {
	t.Parallel()

	accepted := verdict(screening.StatusAccepted, "")
	notSecondary := verdict(screening.StatusRejected, CodeNotSecondary)
	testCases := []checkCase{
		{"undecided gets rule only", Signals{IsShort: true}, screening.Record{}, nil, CodeShort},
		{"clean accepted review", plainReview(), screening.Record{Initial: accepted}, nil, ""},
		{
			"duplicate beats everything",
			Signals{DuplicateOf: 9, IsNonEnglish: true, HasSETerm: true},
			screening.Record{Initial: notSecondary},
			[]Issue{IssueMissedDuplicate, IssueMissedLanguage},
			CodeDuplicate,
		},
		{
			"missed language beats short",
			Signals{IsNonEnglish: true, IsShort: true, HasSETerm: true},
			screening.Record{Initial: notSecondary},
			[]Issue{IssueMissedLanguage, IssueMissedShort},
			CodeLanguage,
		},
		{
			"language without evidence",
			Signals{PageCount: 9},
			screening.Record{Initial: verdict(screening.StatusRejected, CodeLanguage)},
			[]Issue{IssueLanguageWithoutEvidence},
			"",
		},
		{
			"agreeing rule is dropped",
			Signals{IsShort: true, PageCount: 4},
			screening.Record{Initial: verdict(screening.StatusRejected, CodeShort)},
			nil, "",
		},
		{
			"short without pages",
			Signals{PageCount: 8, IsIncomplete: true},
			screening.Record{Validation: verdict(screening.StatusRejected, CodeShort)},
			[]Issue{IssueShortWithoutPages},
			"",
		},
		{
			"incomplete before not-se",
			Signals{IsIncomplete: true, HasSETerm: true},
			screening.Record{Initial: verdict(screening.StatusRejected, CodeNotSE)},
			[]Issue{IssueMissedIncomplete},
			"",
		},
		{
			"protocol before not-secondary",
			Signals{HasProtocol: true, HasSETerm: true},
			screening.Record{Initial: notSecondary},
			[]Issue{IssueMissedProtocol},
			"",
		},
		{
			"unknown criterion ranks last",
			Signals{HasProtocol: true, HasSETerm: true},
			screening.Record{Initial: verdict(screening.StatusRejected, "gone")},
			[]Issue{IssueMissedProtocol},
			"",
		},
	}
	runCheckCases(t, testCases)
}

func TestCheckContent(t *testing.T) {
	t.Parallel()

	accepted := verdict(screening.StatusAccepted, "")
	notSecondary := verdict(screening.StatusRejected, CodeNotSecondary)
	testCases := []checkCase{
		{
			"accepted with every warning",
			Signals{HasProtocol: true, HasEmpiricalPart: true, IsBookChapter: true, IsEducation: true},
			screening.Record{Initial: accepted},
			[]Issue{
				IssueAcceptedWithoutReview, IssueAcceptedProtocol, IssueAcceptedMixed,
				IssueAcceptedChapter, IssueAcceptedEducation, IssueAcceptedOutsideSE,
			},
			"",
		},
		{"rejected plain review", plainReview(), screening.Record{Initial: notSecondary}, []Issue{IssueRejectedReview}, ""},
		{
			"rejected review with interviews",
			Signals{HasReviewTitle: true, HasReviewMethod: true, HasEmpiricalPart: true},
			screening.Record{Initial: notSecondary},
			nil, "",
		},
		{
			"rejected outside se", plainReview(),
			screening.Record{Initial: verdict(screening.StatusRejected, CodeNotSE)},
			nil, "",
		},
	}
	runCheckCases(t, testCases)
}

func TestFindingOpenIssues(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		resolved []string
		want     []Issue
	}{
		{"none resolved", nil, []Issue{IssueMissedShort, IssueAcceptedProtocol}},
		{"one resolved", []string{"accepted-protocol"}, []Issue{IssueMissedShort}},
		{"all resolved", []string{"missed-short", "accepted-protocol"}, nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			finding := Finding{
				Record: screening.Record{Resolved: testCase.resolved},
				Issues: []Issue{IssueMissedShort, IssueAcceptedProtocol},
			}
			if got := finding.OpenIssues(); !slices.Equal(got, testCase.want) {
				t.Fatalf("OpenIssues() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestFindingIsSettled(t *testing.T) {
	t.Parallel()

	rejected := verdict(screening.StatusRejected, CodeShort)
	testCases := []struct {
		name   string
		record screening.Record
		want   bool
	}{
		{"preliminary only", screening.Record{Initial: rejected, Revision: rejected, Rule: rejected}, false},
		{"validation", screening.Record{Validation: rejected}, true},
		{"consensus", screening.Record{Consensus: rejected}, true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := (Finding{Record: testCase.record}).IsSettled(); got != testCase.want {
				t.Fatalf("IsSettled() = %v, want %v", got, testCase.want)
			}
		})
	}
}
