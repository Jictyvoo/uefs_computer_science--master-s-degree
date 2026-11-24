package stats

import (
	"math"
	"testing"
)

func TestKendallS(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		values []float64
		want   int
	}{
		{"sheet row", requirementsShare(), -23},
		{"increasing", []float64{1, 2, 3, 4}, 6},
		{"decreasing", []float64{4, 3, 2, 1}, -6},
		{"all equal", []float64{2, 2, 2}, 0},
		{"empty", nil, 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := KendallS(testCase.values); got != testCase.want {
				t.Fatalf("KendallS() = %d, want %d", got, testCase.want)
			}
		})
	}
}

func TestKendallP(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		values []float64
		want   float64
	}{
		{"sheet row", requirementsShare(), 0.0867681727},
		{"tied values shrink the variance", []float64{1, 2, 2, 3, 4, 4, 5, 6}, 0.0016813974},
		{"all equal has no variance", []float64{0, 0, 0, 0, 0}, 1},
		{"monotonic", []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}, 2.6236e-5},
		{"single value", []float64{3}, 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := KendallP(testCase.values); math.Abs(got-testCase.want) > testCase.want*1e-2+1e-9 {
				t.Fatalf("KendallP() = %v, want %v", got, testCase.want)
			}
		})
	}
}
