package screening

import (
	"slices"
	"testing"
)

func TestBuildReviewQueue(t *testing.T) {
	t.Parallel()

	records := []Record{
		{Row: 1, Initial: accepted(ConfidenceLow)},
		{Row: 2, Initial: accepted(ConfidenceHigh)},
		{Row: 3, Initial: accepted(ConfidenceMedium)},
		{Row: 4, Initial: rejected("lang")},
		{Row: 5, Initial: rejected("lang")},
		{Row: 6, Initial: rejected("not-secondary")},
		{Row: 7, Initial: rejected("lang"), Validation: rejected("lang")},
		{Row: 8, Consensus: rejected("lang")},
		{Row: 9, Initial: accepted(ConfidenceHigh), Revision: accepted(ConfidenceLow)},
	}
	testCases := []struct {
		name           string
		size           int
		wantDoubts     []int
		wantValidation int
		wantAccepted   int
	}{
		{"half accepted", 4, []int{1, 9}, 4, 2},
		{"accepted capped by availability", 6, []int{1, 9}, 5, 2},
		{"odd size favours rejected", 3, []int{1, 9}, 3, 1},
		{"empty sample", 0, []int{1, 9}, 0, 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			queue := BuildReviewQueue(slices.Clone(records), SampleSpec{Size: testCase.size, Seed: 3})
			if doubts := rowsOf(queue.Doubts); !slices.Equal(doubts, testCase.wantDoubts) {
				t.Fatalf("doubts = %v, want %v", doubts, testCase.wantDoubts)
			}
			if len(queue.Validation) != testCase.wantValidation {
				t.Fatalf("validation size = %d, want %d", len(queue.Validation), testCase.wantValidation)
			}
			if sampled := rowsOf(queue.Validation); slices.ContainsFunc(sampled, isExcludedFromSample) {
				t.Fatalf("sample %v holds a decided or doubtful row", sampled)
			}
			if acceptedCount := countAccepted(queue.Validation); acceptedCount != testCase.wantAccepted {
				t.Fatalf("accepted in sample = %d, want %d", acceptedCount, testCase.wantAccepted)
			}
		})
	}
}

func rowsOf(records []Record) []int {
	var rows []int
	for _, record := range records {
		rows = append(rows, record.Row)
	}
	return rows
}

func isExcludedFromSample(row int) bool {
	return slices.Contains([]int{1, 7, 8, 9}, row)
}

func countAccepted(records []Record) int {
	count := 0
	for _, record := range records {
		if record.Initial.Status == StatusAccepted {
			count++
		}
	}
	return count
}
