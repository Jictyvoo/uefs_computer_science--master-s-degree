package parsifal

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func defaultFormat() Format {
	return Format{
		ArticleID: "parsifal_id", Title: "title", DOI: "doi", Status: "status",
		Criterion: "exclusion_criterion", Comment: "justification",
	}
}

func TestReadDecisions(t *testing.T) {
	t.Parallel()

	portuguese := Format{
		Delimiter: ';', Title: "T\u00edtulo", Status: "Status final",
		Criterion: "Crit\u00e9rio de exclus\u00e3o final", ArticleID: "absent",
	}
	testCases := []struct {
		name    string
		content string
		format  Format
		want    []Decision
		wantErr error
		wantAny bool
	}{
		{
			"choices csv",
			"row,parsifal_id,doi,title,status,exclusion_criterion,justification\n" +
				"3,77,10.1/a,Mapping,Accepted,,fits\n\n" +
				"4,,,Other,Rejected,Lang,\"short, sorry\"\n",
			defaultFormat(),
			[]Decision{
				{Line: 2, ArticleID: "77", Title: "Mapping", DOI: "10.1/a", Status: StatusAccepted, Comment: "fits"},
				{Line: 4, Title: "Other", Status: StatusRejected, Criterion: "Lang", Comment: "short, sorry"},
			},
			nil, false,
		},
		{
			"portuguese sheet",
			"\ufeffLinha original;T\u00edtulo;Status final;Crit\u00e9rio de exclus\u00e3o final\n" +
				"651; A Title ;Rejeitado;Idioma\n",
			portuguese,
			[]Decision{{Line: 2, Title: "A Title", Status: StatusRejected, Criterion: "Idioma"}},
			nil, false,
		},
		{
			"line problems",
			"title,status\n,Accepted\nKnown,maybe\n",
			defaultFormat(),
			[]Decision{
				{Line: 2, Status: StatusAccepted, Problem: ErrMissingKey},
				{Line: 3, Title: "Known", Problem: ErrUnknownStatus},
			},
			nil, false,
		},
		{"empty", "", defaultFormat(), nil, ErrEmptyCSV, false},
		{"no status column", "title,decision\nA,Accepted\n", defaultFormat(), nil, ErrMissingColumn, false},
		{"no key column", "doi,status\n10.1/a,Accepted\n", defaultFormat(), nil, ErrMissingColumn, false},
		{"broken header", "\"title,status\n", defaultFormat(), nil, nil, true},
		{"broken line", "title,status\n\"A,Accepted\n", defaultFormat(), nil, nil, true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := ReadDecisions(strings.NewReader(testCase.content), testCase.format)
			if testCase.wantAny {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("ReadDecisions() = %v, want %v", err, testCase.wantErr)
			}
			if !slices.EqualFunc(got, testCase.want, sameDecision) {
				t.Fatalf("ReadDecisions() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func sameDecision(left, right Decision) bool {
	isSameProblem := errors.Is(left.Problem, right.Problem) && (left.Problem == nil) == (right.Problem == nil)
	left.Problem, right.Problem = nil, nil
	return left == right && isSameProblem
}
