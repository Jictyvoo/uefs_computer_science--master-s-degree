package screening

import "errors"

func testCriteria() Criteria {
	return Criteria{
		Inclusion: []Criterion{{Code: "secondary-se", Label: "Estudo secundario em ES", Guidance: "include"}},
		Exclusion: []Criterion{
			{Code: "lang", Label: "Nao esta em ingles", Guidance: "language"},
			{
				Code: "not-secondary", Label: "Nao e um estudo secundario", Guidance: "primary",
				Aliases: []string{"N\u00e3o \u00e9 uma estudo secund\u00e1rio"},
			},
		},
	}
}

func rejected(code CriterionCode) Verdict {
	return Verdict{Status: StatusRejected, Criterion: code, Confidence: ConfidenceHigh, Rationale: "motivo"}
}

func accepted(confidence Confidence) Verdict {
	return Verdict{Status: StatusAccepted, Confidence: confidence, Rationale: "motivo"}
}

var errFailingWriter = errors.New("write failed")
