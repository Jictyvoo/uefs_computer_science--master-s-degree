package randutil

import (
	"math/rand/v2"
	"testing"
)

func newRand() *rand.Rand {
	return rand.New(rand.NewPCG(1, 2))
}

func TestNorm(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		mean, std    float64
		lower, upper float64
	}{
		{"standard", 0, 1, -1, 1},
		{"shifted", 10, 2, 9, 12},
		{"narrow window", 0, 1, 0.5, 0.6},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			rng := newRand()
			for range 500 {
				got := Norm(rng, testCase.mean, testCase.std, testCase.lower, testCase.upper)
				if got < testCase.lower || got > testCase.upper {
					t.Fatalf("Norm() = %v, want within [%v, %v]", got, testCase.lower, testCase.upper)
				}
			}
		})
	}
}

func TestLogNormal(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		mu, sigma    float64
		lower, upper float64
	}{
		{"unit", 0, 1, 0.5, 2},
		{"wide", 7, 0.8, 1, 10000},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			rng := newRand()
			for range 500 {
				got := LogNormal(rng, testCase.mu, testCase.sigma, testCase.lower, testCase.upper)
				if got < testCase.lower || got > testCase.upper {
					t.Fatalf("LogNormal() = %v, want within [%v, %v]", got, testCase.lower, testCase.upper)
				}
			}
		})
	}
}

func TestWeighted(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		weights []float64
		want    int
	}{
		{"first certain", []float64{1, 0, 0}, 0},
		{"middle certain", []float64{0, 1, 0}, 1},
		{"last certain", []float64{0, 0, 1}, 2},
		{"weights below one fall back to last", []float64{0, 0, 0}, 2},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			rng := newRand()
			for range 100 {
				if got := Weighted(rng, testCase.weights); got != testCase.want {
					t.Fatalf("Weighted() = %d, want %d", got, testCase.want)
				}
			}
		})
	}
}

func TestFormatBR(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		value float64
		want  string
	}{
		{"zero", 0, "0,000000"},
		{"negative", -0.95197, "-0,951970"},
		{"rounds", 1.2345678, "1,234568"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := FormatBR(testCase.value); got != testCase.want {
				t.Fatalf("FormatBR() = %q, want %q", got, testCase.want)
			}
		})
	}
}
