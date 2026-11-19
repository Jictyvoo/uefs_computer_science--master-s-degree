package swebok

import (
	"testing"
)

func TestCatalogScore(t *testing.T) {
	t.Parallel()

	catalog := loadCatalog(t)
	testCases := []struct {
		name     string
		document Document
		wantTop  int
		wantNone bool
	}{
		{
			name:     "maintenance title dominates",
			document: Document{Title: "Technical debt in open source", Abstract: "We study technical debt."},
			wantTop:  7,
		},
		{
			name:     "testing abstract",
			document: Document{Abstract: "A mapping study on mutation testing and test case generation."},
			wantTop:  5,
		},
		{
			name:     "no signal",
			document: Document{Title: "Zzz", Abstract: "Qqq"},
			wantNone: true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			scores := catalog.Score(testCase.document)
			if testCase.wantNone {
				if len(scores) != 0 {
					t.Fatalf("Score() = %v, want none", scores)
				}
				return
			}
			if len(scores) == 0 || scores[0].Area.Number != testCase.wantTop {
				t.Fatalf("Score() top = %+v, want %d", scores, testCase.wantTop)
			}
			for index := 1; index < len(scores); index++ {
				if scores[index].Points > scores[index-1].Points {
					t.Fatalf("Score() not sorted at %d", index)
				}
			}
		})
	}
}

func TestCatalogScoreNormalizesHits(t *testing.T) {
	t.Parallel()

	catalog := loadCatalog(t)
	scores := catalog.Score(Document{Body: "the TECHNICAL\n   DEBT of systems"})
	for _, score := range scores {
		for _, hit := range score.Hits {
			if hit.Field == FieldBody && hit.Term == "technical debt" {
				return
			}
		}
	}
	t.Fatalf("Score() hits = %+v, want normalized technical debt", scores)
}
