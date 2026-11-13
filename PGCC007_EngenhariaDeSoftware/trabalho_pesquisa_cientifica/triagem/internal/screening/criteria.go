package screening

import (
	"errors"
	"fmt"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/textkey"
)

var (
	ErrUnknownCriterion = errors.New("unknown exclusion criterion")
	ErrNoCriteria       = errors.New("criteria must list inclusion and exclusion entries")
)

type CriterionCode string

type Criterion struct {
	Code     CriterionCode `json:"code"`
	Label    string        `json:"label"`
	Guidance string        `json:"guidance"`
	Aliases  []string      `json:"aliases,omitempty"`
}

type Criteria struct {
	Inclusion []Criterion `json:"inclusion"`
	Exclusion []Criterion `json:"exclusion"`
}

func (criteria Criteria) Validate() error {
	if len(criteria.Inclusion) == 0 || len(criteria.Exclusion) == 0 {
		return ErrNoCriteria
	}
	return nil
}

func (criteria Criteria) ExclusionByCode(code CriterionCode) (Criterion, error) {
	for _, criterion := range criteria.Exclusion {
		if textkey.Equal(string(criterion.Code), string(code)) {
			return criterion, nil
		}
	}
	return Criterion{}, fmt.Errorf("find exclusion: %w", ErrUnknownCriterion)
}

func (criteria Criteria) ExclusionByLabel(label string) (Criterion, error) {
	wanted := normalizeLabel(label)
	for _, criterion := range criteria.Exclusion {
		for _, known := range append([]string{criterion.Label}, criterion.Aliases...) {
			if normalizeLabel(known) == wanted {
				return criterion, nil
			}
		}
	}
	return Criterion{}, fmt.Errorf("find exclusion by label: %w", ErrUnknownCriterion)
}

func normalizeLabel(label string) string {
	return textkey.Fold(label)
}

func (criteria Criteria) Label(code CriterionCode) string {
	if code == "" {
		return ""
	}
	criterion, err := criteria.ExclusionByCode(code)
	if err != nil {
		return string(code)
	}
	return criterion.Label
}
