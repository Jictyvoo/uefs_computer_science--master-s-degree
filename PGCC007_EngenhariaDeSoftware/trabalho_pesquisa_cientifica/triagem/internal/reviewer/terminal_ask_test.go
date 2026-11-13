package reviewer

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func optionalForm(kind Kind) Form {
	question := Question{Key: "extra", Label: "Extra", Kind: kind, Optional: true}
	if kind == KindChoice {
		question.Choices = []Choice{{Value: "only", Label: "Only"}}
	}
	return Form{Questions: []Question{question}}
}

func TestTerminalAsk(t *testing.T) {
	t.Parallel()

	testCases := []reviewCase{
		{
			name:  "optional text left empty",
			form:  mixedForm(),
			input: "n\n1\n\n",
			want:  `{"relevant":false,"area":"ka1","note":null}`,
		},
		{
			name:  "text is escaped as json",
			form:  mixedForm(),
			input: "s\n1\nsay \"hi\" \\ there\n",
			want:  `{"relevant":true,"area":"ka1","note":"say \"hi\" \\ there"}`,
		},
		{
			name:      "invalid choice is asked again",
			form:      mixedForm(),
			input:     "s\n0\n9\nabc\n\n1\nx\n",
			want:      `{"relevant":true,"area":"ka1","note":"x"}`,
			wantShown: []string{"choose a number from 1 to 2"},
		},
		{
			name:      "invalid yes or no is asked again",
			form:      mixedForm(),
			input:     "maybe\nsim\n1\nx\n",
			want:      `{"relevant":true,"area":"ka1","note":"x"}`,
			wantShown: []string{"answer s or n"},
		},
		{
			name: "required text is asked again",
			form: Form{Questions: []Question{
				{Key: "note", Label: "Note", Kind: KindText},
			}},
			input:     "\n   \nhello\n",
			want:      `{"note":"hello"}`,
			wantShown: []string{"an answer is required"},
		},
		{
			name:      "optional choice left empty",
			form:      optionalForm(KindChoice),
			input:     "\n",
			want:      `{"extra":null}`,
			wantShown: []string{"(Enter to skip)"},
		},
		{
			name:      "optional yes or no left empty",
			form:      optionalForm(KindYesNo),
			input:     "\n",
			want:      `{"extra":null}`,
			wantShown: []string{"(Enter to skip)"},
		},
	}
	runReviewCases(t, testCases)
}

func TestTerminalReviewYesNoWords(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		word string
		want string
	}{
		{"s", `{"gate":true}`},
		{"y", `{"gate":true}`},
		{"sim", `{"gate":true}`},
		{"yes", `{"gate":true}`},
		{"SIM", `{"gate":true}`},
		{"  Yes  ", `{"gate":true}`},
		{"n", `{"gate":false}`},
		{"nao", `{"gate":false}`},
		{"n\u00e3o", `{"gate":false}`},
		{"N\u00c3O", `{"gate":false}`},
		{"no", `{"gate":false}`},
		{"NAO", `{"gate":false}`},
	}
	form := Form{Questions: []Question{{Key: "gate", Label: "Gate?", Kind: KindYesNo}}}
	for _, testCase := range testCases {
		t.Run(strings.TrimSpace(testCase.word), func(t *testing.T) {
			t.Parallel()
			var shown bytes.Buffer
			terminal := NewTerminal(strings.NewReader(testCase.word+"\n"), &shown)
			got, err := terminal.Review(context.Background(), form)
			if err != nil {
				t.Fatalf("Review() = %v", err)
			}
			if string(got) != testCase.want {
				t.Fatalf("got = %s, want %s", got, testCase.want)
			}
		})
	}
}
