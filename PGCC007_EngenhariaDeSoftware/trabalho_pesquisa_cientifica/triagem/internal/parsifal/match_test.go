package parsifal

import (
	"slices"
	"testing"
)

func TestMatch(t *testing.T) {
	t.Parallel()

	studies := []Study{
		{ID: "1", Title: "Mapping Study of Tests", Status: StatusUnclassified},
		{ID: "2", Title: "Twin Title", Status: StatusUnclassified},
		{ID: "3", Title: "Twin Title", Status: StatusUnclassified},
		{ID: "4", Title: "Copied Review", Status: StatusRejected},
		{ID: "5", Title: "Copied Review", Status: StatusDuplicated},
		{ID: "6", Title: "Only Copies", Status: StatusDuplicated},
		{ID: "7", Title: "Only Copies", Status: StatusDuplicated},
	}
	testCases := []struct {
		name     string
		decision Decision
		want     []ArticleID
	}{
		{"by id", Decision{ArticleID: "3", Title: "ignored"}, []ArticleID{"3"}},
		{"unknown id", Decision{ArticleID: "9", Title: "Twin Title"}, nil},
		{"folded title", Decision{Title: "mapping study of tests."}, []ArticleID{"1"}},
		{"twins", Decision{Title: "Twin Title", Status: StatusAccepted}, []ArticleID{"2", "3"}},
		{"prefers originals", Decision{Title: "Copied Review", Status: StatusAccepted}, []ArticleID{"4"}},
		{"duplicated keeps copies", Decision{Title: "Copied Review", Status: StatusDuplicated}, []ArticleID{"4", "5"}},
		{"only copies", Decision{Title: "Only Copies", Status: StatusRejected}, []ArticleID{"6", "7"}},
		{"missing title", Decision{Title: "Nowhere"}, nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			targets := Match([]Decision{testCase.decision}, studies)
			var got []ArticleID
			for _, study := range targets[0].Candidates {
				got = append(got, study.ID)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("candidates = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestSameDOI(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		left  string
		right string
		want  bool
	}{
		{"url prefix", "https://doi.org/10.1007/X", "10.1007/x", true},
		{"doi prefix", "doi:10.1/a ", "10.1/a", true},
		{"different", "10.1/a", "10.1/b", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := sameDOI(testCase.left, testCase.right); got != testCase.want {
				t.Fatalf("sameDOI() = %v, want %v", got, testCase.want)
			}
		})
	}
}
