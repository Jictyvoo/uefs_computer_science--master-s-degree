package generator

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
)

//go:embed profile.json
var profileJSON []byte

var ErrProfile = errors.New("invalid generator profile")

type spread struct {
	Center float64 `json:"center"`
	Scale  float64 `json:"scale"`
	Min    float64 `json:"min"`
	Max    float64 `json:"max"`
}

type areaSpread struct {
	Base       float64 `json:"base"`
	PerBedroom float64 `json:"per_bedroom"`
	Scale      float64 `json:"scale"`
	Min        float64 `json:"min"`
	Max        float64 `json:"max"`
}

type hdiSpread struct {
	Floor float64 `json:"floor"`
	Span  float64 `json:"span"`
	Scale float64 `json:"scale"`
	Min   float64 `json:"min"`
	Max   float64 `json:"max"`
}

type amenityRates struct {
	Pool  float64 `json:"pool"`
	Gym   float64 `json:"gym"`
	Court float64 `json:"court"`
}

type countRange struct {
	Min  int `json:"min"`
	Span int `json:"span"`
}

type coordinateRange struct {
	Origin float64 `json:"origin"`
	Span   float64 `json:"span"`
}

type profile struct {
	BedroomWeights  []float64       `json:"bedroom_weights"`
	Area            areaSpread      `json:"area"`
	MaxSuites       int             `json:"max_suites"`
	SuiteWeights    []float64       `json:"suite_weights"`
	BathroomWeights []float64       `json:"bathroom_weights"`
	ParkingWeights  []float64       `json:"parking_weights"`
	Condo           spread          `json:"condo"`
	AmenityRates    amenityRates    `json:"amenity_rates"`
	PricePerSqMeter spread          `json:"price_per_sq_meter"`
	MinTotalPrice   int             `json:"min_total_price"`
	DistrictSamples countRange      `json:"district_samples"`
	HDI             hdiSpread       `json:"hdi"`
	LifeExpectancy  spread          `json:"life_expectancy"`
	Income          spread          `json:"income"`
	StationDistance spread          `json:"station_distance"`
	Latitude        coordinateRange `json:"latitude"`
	Longitude       coordinateRange `json:"longitude"`
}

func parseProfile(raw []byte) (profile, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	var parsed profile
	if err := decoder.Decode(&parsed); err != nil {
		return profile{}, fmt.Errorf("decode profile: %w", errors.Join(ErrProfile, err))
	}
	if err := parsed.validate(); err != nil {
		return profile{}, err
	}
	return parsed, nil
}

func (parsed profile) validate() error {
	for _, weights := range [][]float64{parsed.BedroomWeights, parsed.BathroomWeights, parsed.ParkingWeights} {
		if len(weights) == 0 {
			return fmt.Errorf("%w: empty weights", ErrProfile)
		}
	}
	if parsed.MaxSuites < 0 || len(parsed.SuiteWeights) <= parsed.MaxSuites {
		return fmt.Errorf("%w: suite weights do not cover max suites", ErrProfile)
	}
	if parsed.DistrictSamples.Span <= 0 {
		return fmt.Errorf("%w: district samples span must be positive", ErrProfile)
	}
	spreads := []spread{parsed.Condo, parsed.PricePerSqMeter, parsed.LifeExpectancy, parsed.Income, parsed.StationDistance}
	for _, current := range spreads {
		if current.Min >= current.Max {
			return fmt.Errorf("%w: spread bounds are inverted", ErrProfile)
		}
	}
	if parsed.Area.Min >= parsed.Area.Max || parsed.HDI.Min >= parsed.HDI.Max {
		return fmt.Errorf("%w: spread bounds are inverted", ErrProfile)
	}
	return nil
}
