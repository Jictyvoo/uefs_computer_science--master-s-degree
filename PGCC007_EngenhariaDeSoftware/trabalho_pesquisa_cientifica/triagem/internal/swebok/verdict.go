package swebok

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/reviewer"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/textkey"
)

var (
	ErrMissingPrincipal    = errors.New("verdict without principal knowledge area")
	ErrInconsistentVerdict = errors.New("verdict marks the study outside software engineering but names a knowledge area")
	ErrRepeatedKA          = errors.New("secondary knowledge area repeats the principal one")
	ErrBadConfidence       = errors.New("confidence must be alta, media or baixa")
)

type Confidence string

const (
	ConfidenceHigh   Confidence = "alta"
	ConfidenceMedium Confidence = "media"
	ConfidenceLow    Confidence = "baixa"
)

type Verdict struct {
	IsSoftwareEngineering bool
	Principal             KA
	Secondary             KA
	Confidence            Confidence
	Justification         string
}

type rawVerdict struct {
	IsSoftwareEngineering bool       `json:"engenharia_de_software"`
	Principal             string     `json:"principal"`
	Secondary             string     `json:"secundaria"`
	Confidence            Confidence `json:"confianca"`
	Justification         string     `json:"justificativa"`
}

func (catalog Catalog) ParseVerdict(output string) (Verdict, error) {
	encoded, err := reviewer.LastObject(output, hasJustification)
	if err != nil {
		return Verdict{}, fmt.Errorf("find answer: %w", err)
	}
	var raw rawVerdict
	if err = json.Unmarshal(encoded, &raw); err != nil {
		return Verdict{}, fmt.Errorf("decode answer: %w", err)
	}
	verdict := Verdict{
		IsSoftwareEngineering: raw.IsSoftwareEngineering,
		Confidence:            Confidence(textkey.Fold(string(raw.Confidence))),
		Justification:         strings.TrimSpace(raw.Justification),
	}
	if verdict.Confidence != ConfidenceHigh && verdict.Confidence != ConfidenceMedium &&
		verdict.Confidence != ConfidenceLow {
		return Verdict{}, ErrBadConfidence
	}
	principal, secondary := strings.TrimSpace(raw.Principal), strings.TrimSpace(raw.Secondary)
	if !verdict.IsSoftwareEngineering {
		if principal != "" || secondary != "" {
			return Verdict{}, ErrInconsistentVerdict
		}
		return verdict, nil
	}
	if principal == "" {
		return Verdict{}, ErrMissingPrincipal
	}
	if verdict.Principal, err = catalog.Lookup(principal); err != nil {
		return Verdict{}, fmt.Errorf("resolve principal: %w", err)
	}
	if secondary == "" {
		return verdict, nil
	}
	if verdict.Secondary, err = catalog.Lookup(secondary); err != nil {
		return Verdict{}, fmt.Errorf("resolve secondary: %w", err)
	}
	if verdict.Secondary.Number == verdict.Principal.Number {
		return Verdict{}, ErrRepeatedKA
	}
	return verdict, nil
}

func hasJustification(candidate json.RawMessage) bool {
	var raw rawVerdict
	return json.Unmarshal(candidate, &raw) == nil && strings.TrimSpace(raw.Justification) != ""
}
