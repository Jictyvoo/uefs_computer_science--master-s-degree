package stats

import "math"

func Mean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	sum := 0.0
	for _, value := range values {
		sum += value
	}
	return sum / float64(len(values))
}

func sums(horizontal, vertical []float64) (cross, spreadX, spreadY float64) {
	meanX, meanY := Mean(horizontal), Mean(vertical)
	for position := range horizontal {
		deltaX := horizontal[position] - meanX
		deltaY := vertical[position] - meanY
		cross += deltaX * deltaY
		spreadX += deltaX * deltaX
		spreadY += deltaY * deltaY
	}
	return cross, spreadX, spreadY
}

func Slope(horizontal, vertical []float64) float64 {
	cross, spreadX, _ := sums(horizontal, vertical)
	if spreadX == 0 {
		return 0
	}
	return cross / spreadX
}

func Correlation(horizontal, vertical []float64) float64 {
	cross, spreadX, spreadY := sums(horizontal, vertical)
	if spreadX == 0 || spreadY == 0 {
		return math.NaN()
	}
	return cross / math.Sqrt(spreadX*spreadY)
}

func RegressionP(horizontal, vertical []float64) float64 {
	coefficient := Correlation(horizontal, vertical)
	freedom := len(horizontal) - 2
	if math.IsNaN(coefficient) || freedom < 1 {
		return 1
	}
	if coefficient*coefficient >= 1 {
		return 0
	}
	statistic := math.Abs(coefficient) * math.Sqrt(float64(freedom)/(1-coefficient*coefficient))
	return StudentTwoTailed(statistic, freedom)
}
