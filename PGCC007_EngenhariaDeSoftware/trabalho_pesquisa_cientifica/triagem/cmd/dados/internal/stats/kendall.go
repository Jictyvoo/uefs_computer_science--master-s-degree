package stats

import "math"

func KendallS(values []float64) int {
	score := 0
	for first := range values {
		for second := first + 1; second < len(values); second++ {
			switch {
			case values[second] > values[first]:
				score++
			case values[second] < values[first]:
				score--
			}
		}
	}
	return score
}

func KendallP(values []float64) float64 {
	const (
		tieOffset       = 5
		varianceDivisor = 18
	)
	size := float64(len(values))
	ties := 0.0
	for _, value := range values {
		group := 0.0
		for _, other := range values {
			if other == value {
				group++
			}
		}
		ties += (group - 1) * (2*group + tieOffset)
	}
	variance := (size*(size-1)*(2*size+tieOffset) - ties) / varianceDivisor
	if variance <= 0 {
		return 1
	}
	corrected := math.Max(math.Abs(float64(KendallS(values)))-1, 0)
	return 2 * (1 - normalCDF(corrected/math.Sqrt(variance)))
}

func normalCDF(point float64) float64 {
	return math.Erfc(-point/math.Sqrt2) / 2
}
