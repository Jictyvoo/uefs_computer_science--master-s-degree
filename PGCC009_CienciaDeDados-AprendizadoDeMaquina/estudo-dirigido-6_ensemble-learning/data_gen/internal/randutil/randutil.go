package randutil

import (
	"math"
	"math/rand/v2"
	"strconv"
)

func Norm(rng *rand.Rand, mean, std, lo, hi float64) float64 {
	for {
		if sample := mean + std*rng.NormFloat64(); sample >= lo && sample <= hi {
			return sample
		}
	}
}

func LogNormal(rng *rand.Rand, mu, sigma, lo, hi float64) float64 {
	for {
		if sample := math.Exp(mu + sigma*rng.NormFloat64()); sample >= lo && sample <= hi {
			return sample
		}
	}
}

func Weighted(rng *rand.Rand, weights []float64) int {
	draw := rng.Float64()
	cum := 0.0
	for idx, weight := range weights {
		cum += weight
		if draw < cum {
			return idx
		}
	}
	return len(weights) - 1
}

func Discrete(rng *rand.Rand, values []float64, weights []float64) float64 {
	return values[Weighted(rng, weights)]
}

func FormatUS(value float64) string {
	const (
		decimals = 5
		bitSize  = 64
	)
	return strconv.FormatFloat(value, 'f', decimals, bitSize)
}
