package stats

import (
	"math"
	"testing"
)

func years() []float64 {
	return []float64{2015, 2016, 2017, 2018, 2019, 2020, 2021, 2022, 2023, 2024, 2025}
}

func requirementsShare() []float64 {
	return []float64{
		0.16, 0.2380952381, 0.1238938053, 0.203539823, 0.1076923077, 0.07746478873,
		0.1290322581, 0.1044776119, 0.1125827815, 0.1329113924, 0.05202312139,
	}
}

func TestSlope(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		horizontal []float64
		vertical   []float64
		want       float64
	}{
		{"sheet row", years(), requirementsShare(), -0.01064852108},
		{"exact line", []float64{1, 2, 3}, []float64{2, 4, 6}, 2},
		{"constant horizontal", []float64{1, 1, 1}, []float64{2, 4, 6}, 0},
		{"empty", nil, nil, 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := Slope(testCase.horizontal, testCase.vertical); math.Abs(got-testCase.want) > 1e-9 {
				t.Fatalf("Slope() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestRegressionP(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		horizontal []float64
		vertical   []float64
		want       float64
	}{
		{"sheet row", years(), requirementsShare(), 0.02597872133},
		{"perfect increasing fit has no residual", []float64{1, 2, 3, 4}, []float64{2, 4, 6, 8}, 0},
		{"perfect decreasing fit has no residual", []float64{1, 2, 3, 4}, []float64{8, 6, 4, 2}, 0},
		{"constant vertical is undefined", []float64{1, 2, 3, 4}, []float64{5, 5, 5, 5}, 1},
		{"too few points", []float64{1, 2}, []float64{3, 5}, 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := RegressionP(testCase.horizontal, testCase.vertical); math.Abs(got-testCase.want) > 1e-8 {
				t.Fatalf("RegressionP() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestMean(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		values []float64
		want   float64
	}{
		{"values", []float64{1, 2, 6}, 3},
		{"empty", nil, 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := Mean(testCase.values); got != testCase.want {
				t.Fatalf("Mean() = %v, want %v", got, testCase.want)
			}
		})
	}
}
