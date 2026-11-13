package screening

import (
	"errors"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/reviewer"
)

func TestParseAnswer(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		output  string
		want    Verdict
		wantErr error
	}{
		{
			name:   "accepted",
			output: `{"decisao":"accepted","confianca":"high","justificativa":"mapeamento"}`,
			want:   Verdict{Status: StatusAccepted, Confidence: ConfidenceHigh, Rationale: "mapeamento"},
		},
		{
			name:   "rejected with canonical code",
			output: `{"decisao":"LANG","confianca":"Medium","justificativa":" outro idioma "}`,
			want: Verdict{
				Status: StatusRejected, Criterion: "lang", Confidence: ConfidenceMedium, Rationale: "outro idioma",
			},
		},
		{
			name: "last complete object among noise",
			output: "draft {\"decisao\":\"lang\"}\nfinal: " +
				`{"decisao":"not-secondary","confianca":"low","justificativa":"primario"}` + "\nend",
			want: Verdict{
				Status: StatusRejected, Criterion: "not-secondary", Confidence: ConfidenceLow, Rationale: "primario",
			},
		},
		{"no object", "nothing to see", Verdict{}, reviewer.ErrNoAnswer},
		{
			name:    "missing rationale key",
			output:  `{"decisao":"accepted","confianca":"high"}`,
			wantErr: reviewer.ErrNoAnswer,
		},
		{
			name:    "null confidence",
			output:  `{"decisao":"accepted","confianca":null,"justificativa":"x"}`,
			wantErr: reviewer.ErrNoAnswer,
		},
		{
			name:    "empty decision",
			output:  `{"decisao":"","confianca":"high","justificativa":"x"}`,
			wantErr: ErrMissingCriterion,
		},
		{
			name:    "unknown criterion",
			output:  `{"decisao":"short","confianca":"high","justificativa":"x"}`,
			wantErr: ErrUnknownCriterion,
		},
		{
			name:    "unknown confidence",
			output:  `{"decisao":"accepted","confianca":"sure","justificativa":"x"}`,
			wantErr: ErrUnknownConfidence,
		},
		{
			name:    "blank rationale",
			output:  `{"decisao":"accepted","confianca":"high","justificativa":"  "}`,
			wantErr: ErrMissingRationale,
		},
		{
			name:    "wrong field type",
			output:  `{"decisao":3,"confianca":"high","justificativa":"x"}`,
			wantErr: ErrInvalidAnswer,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := ParseAnswer(testCase.output, testCriteria())
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("ParseAnswer() err = %v, want %v", err, testCase.wantErr)
			}
			if got != testCase.want {
				t.Fatalf("ParseAnswer() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
