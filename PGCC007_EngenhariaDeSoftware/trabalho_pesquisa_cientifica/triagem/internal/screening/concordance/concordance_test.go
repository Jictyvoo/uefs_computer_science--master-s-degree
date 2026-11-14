package concordance

import (
	"errors"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening"
)

func testCriteria() screening.Criteria {
	return screening.Criteria{
		Inclusion: []screening.Criterion{{Code: "secondary-se", Label: "Estudo secundario em ES", Guidance: "include"}},
		Exclusion: []screening.Criterion{
			{Code: "lang", Label: "Nao esta em ingles", Guidance: "language"},
			{
				Code: "not-secondary", Label: "Nao e um estudo secundario", Guidance: "primary",
				Aliases: []string{"N\u00e3o \u00e9 uma estudo secund\u00e1rio"},
			},
		},
	}
}

func rejected(code screening.CriterionCode) screening.Verdict {
	return screening.Verdict{
		Status: screening.StatusRejected, Criterion: code, Confidence: screening.ConfidenceHigh, Rationale: "motivo",
	}
}

func accepted(confidence screening.Confidence) screening.Verdict {
	return screening.Verdict{Status: screening.StatusAccepted, Confidence: confidence, Rationale: "motivo"}
}

var errFailingWriter = errors.New("write failed")

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errFailingWriter }
