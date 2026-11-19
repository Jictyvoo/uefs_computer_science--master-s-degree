package swebok

import (
	_ "embed"
	"fmt"
	"io"
	"text/template"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/reviewer"
)

//go:embed form.tmpl
var formSource string

//go:embed answer.md
var answerSource string

type Dossier struct {
	Row          int
	Title        string
	Year         string
	Venue        string
	DOI          string
	Keywords     string
	Abstract     string
	Excerpt      string
	FullTextPath string
	Hints        []Score
}

type formInput struct {
	Areas   []KA
	Dossier Dossier
}

func (catalog Catalog) RenderForm(writer io.Writer, dossier Dossier) error {
	tmpl, err := template.New("form").Option("missingkey=error").Parse(formSource)
	if err != nil {
		return fmt.Errorf("parse form template: %w", err)
	}
	if err = tmpl.Execute(writer, formInput{Areas: catalog.areas, Dossier: dossier}); err != nil {
		return fmt.Errorf("render form: %w", err)
	}
	return nil
}

func AnswerFormat() string {
	return answerSource
}

func (catalog Catalog) Form(text string) reviewer.Form {
	const seKey = "engenharia_de_software"
	areas := make([]reviewer.Choice, len(catalog.areas))
	for position, area := range catalog.areas {
		areas[position] = reviewer.Choice{Value: area.Label(), Label: area.Label()}
	}
	return reviewer.Form{Text: text, Questions: []reviewer.Question{
		{Key: seKey, Label: "O estudo \u00e9 de engenharia de software?", Kind: reviewer.KindYesNo},
		{
			Key: "principal", Label: "KA principal", Kind: reviewer.KindChoice,
			Choices: areas, OnlyIf: seKey,
		},
		{
			Key: "secundaria", Label: "KA secund\u00e1ria", Kind: reviewer.KindChoice,
			Choices: areas, Optional: true, OnlyIf: seKey,
		},
		{
			Key: "confianca", Label: "Confian\u00e7a", Kind: reviewer.KindChoice,
			Choices: []reviewer.Choice{
				{Value: string(ConfidenceHigh), Label: "alta"},
				{Value: string(ConfidenceMedium), Label: "m\u00e9dia"},
				{Value: string(ConfidenceLow), Label: "baixa"},
			},
		},
		{
			Key: "justificativa", Label: "Justificativa (uma ou duas frases)",
			Kind: reviewer.KindText,
		},
	}}
}
