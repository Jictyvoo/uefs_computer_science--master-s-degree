package screening

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/textkey"
)

var (
	ErrUnknownStatus       = errors.New("unknown status")
	ErrUnknownConfidence   = errors.New("unknown confidence")
	ErrUnknownRole         = errors.New("unknown role")
	ErrMissingCriterion    = errors.New("rejected verdict needs an exclusion criterion")
	ErrUnexpectedCriterion = errors.New("accepted verdict cannot carry an exclusion criterion")
	ErrMissingRationale    = errors.New("verdict needs a rationale")
)

type Status string

const (
	StatusAccepted Status = "Accepted"
	StatusRejected Status = "Rejected"
)

type Confidence string

const (
	ConfidenceHigh   Confidence = "high"
	ConfidenceMedium Confidence = "medium"
	ConfidenceLow    Confidence = "low"
)

type Role string

const (
	RoleInitial    Role = "initial"
	RoleRevision   Role = "revision"
	RoleRule       Role = "rule"
	RoleProposal   Role = "proposal"
	RoleValidation Role = "validation"
	RoleConsensus  Role = "consensus"
)

func ParseStatus(raw string) (Status, error) {
	for _, status := range []Status{StatusAccepted, StatusRejected} {
		if textkey.Equal(raw, string(status)) {
			return status, nil
		}
	}
	return "", fmt.Errorf("parse status: %w", ErrUnknownStatus)
}

func ParseConfidence(raw string) (Confidence, error) {
	for _, confidence := range []Confidence{ConfidenceHigh, ConfidenceMedium, ConfidenceLow} {
		if textkey.Equal(raw, string(confidence)) {
			return confidence, nil
		}
	}
	return "", fmt.Errorf("parse confidence: %w", ErrUnknownConfidence)
}

func (role Role) RequiresConfidence() bool {
	return role == RoleInitial || role == RoleRevision || role == RoleRule || role == RoleProposal
}

func ParseRole(raw string) (Role, error) {
	for _, role := range []Role{RoleInitial, RoleRevision, RoleRule, RoleProposal, RoleValidation, RoleConsensus} {
		if textkey.Equal(raw, string(role)) {
			return role, nil
		}
	}
	return "", fmt.Errorf("parse role: %w", ErrUnknownRole)
}

type Verdict struct {
	Status     Status        `json:"status"`
	Criterion  CriterionCode `json:"criterion,omitempty"`
	Confidence Confidence    `json:"confidence,omitempty"`
	Rationale  string        `json:"rationale"`
	Reviewer   string        `json:"reviewer,omitempty"`
	DecidedAt  time.Time     `json:"decided_at"`
}

func (verdict Verdict) IsEmpty() bool {
	return verdict.Status == ""
}

func (verdict Verdict) Validate(criteria Criteria) error {
	if strings.TrimSpace(verdict.Rationale) == "" {
		return ErrMissingRationale
	}
	switch verdict.Status {
	case StatusAccepted:
		if verdict.Criterion != "" {
			return ErrUnexpectedCriterion
		}
		return nil
	case StatusRejected:
		if verdict.Criterion == "" {
			return ErrMissingCriterion
		}
		_, err := criteria.ExclusionByCode(verdict.Criterion)
		return err
	default:
		return fmt.Errorf("validate verdict: %w", ErrUnknownStatus)
	}
}
