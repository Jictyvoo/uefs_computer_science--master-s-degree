package swebok

import (
	"errors"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/reviewer"
)

func TestCatalogParseVerdict(t *testing.T) {
	t.Parallel()

	catalog := loadCatalog(t)
	testCases := []struct {
		name          string
		output        string
		wantPrincipal int
		wantSecondary int
		wantIsSE      bool
		wantErr       error
	}{
		{
			name:          "plain json",
			output:        `{"engenharia_de_software":true,"principal":"07 - Software Maintenance","secundaria":"09 - Software Engineering Management","confianca":"alta","justificativa":"ok"}`,
			wantPrincipal: 7, wantSecondary: 9, wantIsSE: true,
		},
		{
			name:          "last object wins over echoed template",
			output:        "shape {\"principal\":\"NN\"}\nanswer {\"engenharia_de_software\":true,\"principal\":\"05\",\"secundaria\":\"\",\"confianca\":\"Media\",\"justificativa\":\"x\"} done",
			wantPrincipal: 5, wantIsSE: true,
		},
		{
			name:   "outside software engineering",
			output: `{"engenharia_de_software":false,"principal":"","secundaria":"","confianca":"baixa","justificativa":"fora"}`,
		},
		{
			name: "skipped keys are null",
			output: `{"engenharia_de_software":false,"principal":null,"secundaria":null,` +
				`"confianca":"baixa","justificativa":"fora"}`,
		},
		{name: "no json", output: "sorry", wantErr: reviewer.ErrNoAnswer},
		{
			name:    "wrong value type",
			output:  `{"principal":5,"justificativa":"x"}`,
			wantErr: reviewer.ErrNoAnswer,
		},
		{name: "no justification", output: `{"principal":"07"}`, wantErr: reviewer.ErrNoAnswer},
		{
			name:    "bad confidence",
			output:  `{"engenharia_de_software":true,"principal":"07","confianca":"total","justificativa":"x"}`,
			wantErr: ErrBadConfidence,
		},
		{
			name:    "outside but names area",
			output:  `{"engenharia_de_software":false,"principal":"07","confianca":"alta","justificativa":"x"}`,
			wantErr: ErrInconsistentVerdict,
		},
		{
			name:    "missing principal",
			output:  `{"engenharia_de_software":true,"principal":"","confianca":"alta","justificativa":"x"}`,
			wantErr: ErrMissingPrincipal,
		},
		{
			name:    "unknown principal",
			output:  `{"engenharia_de_software":true,"principal":"Gardening","confianca":"alta","justificativa":"x"}`,
			wantErr: ErrUnknownKA,
		},
		{
			name:    "unknown secondary",
			output:  `{"engenharia_de_software":true,"principal":"07","secundaria":"99","confianca":"alta","justificativa":"x"}`,
			wantErr: ErrUnknownKA,
		},
		{
			name:    "repeated area",
			output:  `{"engenharia_de_software":true,"principal":"07","secundaria":"Software Maintenance","confianca":"alta","justificativa":"x"}`,
			wantErr: ErrRepeatedKA,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			verdict, err := catalog.ParseVerdict(testCase.output)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("ParseVerdict() error = %v, want %v", err, testCase.wantErr)
			}
			if verdict.Principal.Number != testCase.wantPrincipal ||
				verdict.Secondary.Number != testCase.wantSecondary ||
				verdict.IsSoftwareEngineering != testCase.wantIsSE {
				t.Fatalf("ParseVerdict() = %+v", verdict)
			}
		})
	}
}

func TestCatalogParseVerdictNestedObjects(t *testing.T) {
	t.Parallel()

	catalog := loadCatalog(t)
	testCases := []struct {
		name              string
		output            string
		wantJustification string
		wantErr           error
	}{
		{
			name: "inner object does not replace the complete outer one",
			output: `{"engenharia_de_software":false,"principal":"","secundaria":"",` +
				`"confianca":"baixa","justificativa":"outer","meta":{"justificativa":"inner"}}`,
			wantJustification: "outer",
		},
		{
			name: "answer nested under another key is not found",
			output: `{"resposta":{"engenharia_de_software":false,"principal":"",` +
				`"secundaria":"","confianca":"baixa","justificativa":"wrapped"}}`,
			wantErr: reviewer.ErrNoAnswer,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			verdict, err := catalog.ParseVerdict(testCase.output)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("ParseVerdict() error = %v, want %v", err, testCase.wantErr)
			}
			if verdict.Justification != testCase.wantJustification {
				t.Fatalf("ParseVerdict() = %+v", verdict)
			}
		})
	}
}
