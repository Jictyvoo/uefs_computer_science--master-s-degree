package stats

import "math"

func StudentTwoTailed(statistic float64, freedom int) float64 {
	const half = 0.5
	degrees := float64(freedom)
	return incompleteBeta(degrees/2, half, degrees/(degrees+statistic*statistic))
}

func incompleteBeta(shapeA, shapeB, point float64) float64 {
	if point <= 0 {
		return 0
	}
	if point >= 1 {
		return 1
	}
	logA, _ := math.Lgamma(shapeA)
	logB, _ := math.Lgamma(shapeB)
	logAB, _ := math.Lgamma(shapeA + shapeB)
	front := math.Exp(logAB - logA - logB + shapeA*math.Log(point) + shapeB*math.Log1p(-point))
	if point < (shapeA+1)/(shapeA+shapeB+2) {
		return front * betaFraction(shapeA, shapeB, point) / shapeA
	}
	return 1 - front*betaFraction(shapeB, shapeA, 1-point)/shapeB
}

func betaFraction(shapeA, shapeB, point float64) float64 {
	const (
		maxIterations = 300
		precision     = 1e-14
		tiny          = 1e-300
	)
	sum := shapeA + shapeB
	numerator := 1.0
	denominator := 1 - sum*point/(shapeA+1)
	if math.Abs(denominator) < tiny {
		denominator = tiny
	}
	denominator = 1 / denominator
	fraction := denominator
	for step := 1; step <= maxIterations; step++ {
		index := float64(step)
		for _, term := range [2]float64{
			index * (shapeB - index) * point / ((shapeA + 2*index - 1) * (shapeA + 2*index)),
			-(shapeA + index) * (sum + index) * point / ((shapeA + 2*index) * (shapeA + 2*index + 1)),
		} {
			denominator = 1 + term*denominator
			if math.Abs(denominator) < tiny {
				denominator = tiny
			}
			numerator = 1 + term/numerator
			if math.Abs(numerator) < tiny {
				numerator = tiny
			}
			denominator = 1 / denominator
			fraction *= denominator * numerator
		}
		if math.Abs(denominator*numerator-1) < precision {
			break
		}
	}
	return fraction
}
