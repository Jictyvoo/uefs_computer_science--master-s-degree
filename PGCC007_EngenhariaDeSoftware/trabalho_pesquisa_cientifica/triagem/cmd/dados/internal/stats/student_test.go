package stats

import (
	"math"
	"testing"
)

func TestStudentTwoTailed(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		statistic float64
		freedom   int
		want      float64
	}{
		{"zero statistic", 0, 9, 1},
		{"one degree of freedom", 1, 1, 0.5},
		{"critical value at five percent", 2.262157163, 9, 0.05},
		{"critical value at one percent", 3.249835542, 9, 0.01},
		{"large statistic", 10, 9, 3.578e-6},
		{"negative is symmetric", -2.262157163, 9, 0.05},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := StudentTwoTailed(testCase.statistic, testCase.freedom)
			if math.Abs(got-testCase.want) > testCase.want*1e-3+1e-9 {
				t.Fatalf("StudentTwoTailed(%v, %d) = %v, want %v", testCase.statistic, testCase.freedom, got, testCase.want)
			}
		})
	}
}

func TestIncompleteBetaBounds(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		point float64
		want  float64
	}{
		{"below range", -0.5, 0},
		{"at zero", 0, 0},
		{"at one", 1, 1},
		{"above range", 2, 1},
		{"symmetric midpoint", 0.5, 0.5},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := incompleteBeta(2, 2, testCase.point); math.Abs(got-testCase.want) > 1e-12 {
				t.Fatalf("incompleteBeta(2, 2, %v) = %v, want %v", testCase.point, got, testCase.want)
			}
		})
	}
}
