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

type category struct {
	Values  []float64 `json:"values"`
	Weights []float64 `json:"weights"`
}

type profile struct {
	Age        category             `json:"age"`
	Gender     []float64            `json:"gender"`
	Education  category             `json:"education"`
	Country    category             `json:"country"`
	Ethnicity  category             `json:"ethnicity"`
	DrugLevels map[string][]float64 `json:"drug_levels"`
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
	if len(parsed.Gender) == 0 {
		return fmt.Errorf("%w: gender has no values", ErrProfile)
	}
	for _, cat := range []category{parsed.Age, parsed.Education, parsed.Country, parsed.Ethnicity} {
		if len(cat.Values) == 0 || len(cat.Values) != len(cat.Weights) {
			return fmt.Errorf("%w: category values and weights differ", ErrProfile)
		}
	}
	for _, drug := range drugs() {
		if len(parsed.DrugLevels[drug]) == 0 {
			return fmt.Errorf("%w: drug without levels", ErrProfile)
		}
	}
	return nil
}
