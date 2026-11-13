package reviewer

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

type Kind string

const (
	KindText   Kind = "text"
	KindChoice Kind = "choice"
	KindYesNo  Kind = "yesno"
)

var ErrInvalidForm = errors.New("invalid form")

type Choice struct {
	Value string
	Label string
}

type Question struct {
	Key      string
	Label    string
	Kind     Kind
	Choices  []Choice
	Optional bool
	OnlyIf   string
}

type Form struct {
	Text      string
	Questions []Question
}

func (form Form) validate() error {
	kinds := make(map[string]Kind, len(form.Questions))
	for _, question := range form.Questions {
		if err := question.validate(kinds); err != nil {
			return err
		}
		kinds[question.Key] = question.Kind
	}
	return nil
}

func (form Form) IsComplete(answer json.RawMessage) bool {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(answer, &fields); err != nil || fields == nil {
		return false
	}
	for _, question := range form.Questions {
		value, isPresent := fields[question.Key]
		if !isPresent {
			return false
		}
		isAsked := question.OnlyIf == "" || isJSON(fields[question.OnlyIf], "true")
		if isAsked && !question.Optional && isJSON(value, "null") {
			return false
		}
	}
	return true
}

func isJSON(raw json.RawMessage, literal string) bool {
	return string(bytes.TrimSpace(raw)) == literal
}

func (question Question) validate(earlier map[string]Kind) error {
	if question.Key == "" {
		return fmt.Errorf("%w: question without key", ErrInvalidForm)
	}
	if question.Label == "" {
		return fmt.Errorf("%w: question without label", ErrInvalidForm)
	}
	if _, isDuplicate := earlier[question.Key]; isDuplicate {
		return fmt.Errorf("%w: duplicate key", ErrInvalidForm)
	}
	if err := question.validateChoices(); err != nil {
		return err
	}
	if question.OnlyIf != "" && earlier[question.OnlyIf] != KindYesNo {
		return fmt.Errorf("%w: condition needs an earlier yes or no question", ErrInvalidForm)
	}
	return nil
}

func (question Question) validateChoices() error {
	switch question.Kind {
	case KindText, KindYesNo:
		if len(question.Choices) > 0 {
			return fmt.Errorf("%w: choices on a question that is not a choice", ErrInvalidForm)
		}
	case KindChoice:
		if len(question.Choices) == 0 {
			return fmt.Errorf("%w: choice without choices", ErrInvalidForm)
		}
	default:
		return fmt.Errorf("%w: unknown kind", ErrInvalidForm)
	}
	values := make(map[string]struct{}, len(question.Choices))
	for _, choice := range question.Choices {
		if choice.Value == "" || choice.Label == "" {
			return fmt.Errorf("%w: choice without value or label", ErrInvalidForm)
		}
		if _, isDuplicate := values[choice.Value]; isDuplicate {
			return fmt.Errorf("%w: duplicate choice value", ErrInvalidForm)
		}
		values[choice.Value] = struct{}{}
	}
	return nil
}
