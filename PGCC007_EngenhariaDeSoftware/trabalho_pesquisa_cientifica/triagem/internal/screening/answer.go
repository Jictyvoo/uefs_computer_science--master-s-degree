package screening

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/reviewer"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/textkey"
)

var ErrInvalidAnswer = errors.New("answer fields have the wrong type")

type answer struct {
	Decision      string `json:"decisao"`
	Confidence    string `json:"confianca"`
	Justification string `json:"justificativa"`
}

func ParseAnswer(output string, criteria Criteria) (Verdict, error) {
	form := reviewer.Form{Questions: Questions(criteria)}
	raw, err := reviewer.LastObject(output, form.IsComplete)
	if err != nil {
		return Verdict{}, fmt.Errorf("find answer: %w", err)
	}
	var given answer
	if err = json.Unmarshal(raw, &given); err != nil {
		return Verdict{}, fmt.Errorf("%w: %w", ErrInvalidAnswer, err)
	}
	confidence, err := ParseConfidence(given.Confidence)
	if err != nil {
		return Verdict{}, err
	}
	verdict := Verdict{
		Status:     StatusRejected,
		Criterion:  CriterionCode(strings.TrimSpace(given.Decision)),
		Confidence: confidence,
		Rationale:  strings.TrimSpace(given.Justification),
	}
	if textkey.Equal(string(verdict.Criterion), acceptedValue) {
		verdict.Status, verdict.Criterion = StatusAccepted, ""
	}
	if err = verdict.Validate(criteria); err != nil {
		return Verdict{}, fmt.Errorf("validate answer: %w", err)
	}
	if verdict.Criterion != "" {
		canonical, _ := criteria.ExclusionByCode(verdict.Criterion)
		verdict.Criterion = canonical.Code
	}
	return verdict, nil
}
