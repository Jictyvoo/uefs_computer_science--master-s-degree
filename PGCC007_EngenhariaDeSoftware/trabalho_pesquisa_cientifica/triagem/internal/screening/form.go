package screening

import (
	_ "embed"
	"fmt"
	"io"
	"strings"
	"text/template"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/reviewer"
)

const acceptedValue = "accepted"

//go:embed form.tmpl
var formSource string

type FormInput struct {
	Article    Article
	Criteria   Criteria
	IsExternal bool
}

func RenderForm(writer io.Writer, input FormInput) error {
	tmpl, err := template.New("form").Option("missingkey=error").Parse(formSource)
	if err != nil {
		return fmt.Errorf("parse form template: %w", err)
	}
	if err = tmpl.Execute(writer, input); err != nil {
		return fmt.Errorf("render form: %w", err)
	}
	return nil
}

func NewForm(input FormInput) (reviewer.Form, error) {
	if err := input.Criteria.Validate(); err != nil {
		return reviewer.Form{}, fmt.Errorf("build form: %w", err)
	}
	var text strings.Builder
	if err := RenderForm(&text, input); err != nil {
		return reviewer.Form{}, err
	}
	return reviewer.Form{Text: text.String(), Questions: Questions(input.Criteria)}, nil
}

func Questions(criteria Criteria) []reviewer.Question {
	decisions := []reviewer.Choice{{Value: acceptedValue, Label: "Accept: every inclusion criterion holds"}}
	for _, criterion := range criteria.Exclusion {
		decisions = append(decisions, reviewer.Choice{
			Value: string(criterion.Code), Label: "Reject: " + string(criterion.Code) + " - " + criterion.Label,
		})
	}
	return []reviewer.Question{
		{Key: "decisao", Label: "Decision", Kind: reviewer.KindChoice, Choices: decisions},
		{Key: "confianca", Label: "Confidence", Kind: reviewer.KindChoice, Choices: []reviewer.Choice{
			{Value: string(ConfidenceHigh), Label: "high - the title or abstract state it explicitly"},
			{Value: string(ConfidenceMedium), Label: "medium - reasonable inference from the abstract"},
			{Value: string(ConfidenceLow), Label: "low - the metadata is not enough; the article returns for review"},
		}},
		{Key: "justificativa", Label: "Rationale (one sentence naming the evidence)", Kind: reviewer.KindText},
	}
}
