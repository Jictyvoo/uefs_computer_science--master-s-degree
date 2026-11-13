package reviewer

import (
	"encoding/json"
	"errors"
	"testing"
)

type validateCase struct {
	name    string
	form    Form
	wantErr error
}

func runValidateCases(t *testing.T, testCases []validateCase) {
	t.Helper()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			err := testCase.form.validate()
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("err = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}

func TestFormValidate(t *testing.T) {
	t.Parallel()

	choices := []Choice{{Value: "one", Label: "One"}}
	testCases := []validateCase{
		{
			name: "valid form",
			form: Form{Questions: []Question{
				{Key: "gate", Label: "Gate", Kind: KindYesNo},
				{Key: "pick", Label: "Pick", Kind: KindChoice, Choices: choices},
				{Key: "why", Label: "Why", Kind: KindText, OnlyIf: "gate"},
			}},
		},
		{
			name: "no questions",
			form: Form{Text: "nothing to ask"},
		},
		{
			name: "duplicate key",
			form: Form{Questions: []Question{
				{Key: "same", Label: "One", Kind: KindText},
				{Key: "same", Label: "Two", Kind: KindText},
			}},
			wantErr: ErrInvalidForm,
		},
		{
			name: "condition on an unknown key",
			form: Form{Questions: []Question{
				{Key: "why", Label: "Why", Kind: KindText, OnlyIf: "gate"},
			}},
			wantErr: ErrInvalidForm,
		},
		{
			name: "condition on a later question",
			form: Form{Questions: []Question{
				{Key: "why", Label: "Why", Kind: KindText, OnlyIf: "gate"},
				{Key: "gate", Label: "Gate", Kind: KindYesNo},
			}},
			wantErr: ErrInvalidForm,
		},
		{
			name: "condition on a question that is not yes or no",
			form: Form{Questions: []Question{
				{Key: "gate", Label: "Gate", Kind: KindText},
				{Key: "why", Label: "Why", Kind: KindText, OnlyIf: "gate"},
			}},
			wantErr: ErrInvalidForm,
		},
	}
	runValidateCases(t, testCases)
}

func TestFormValidateQuestions(t *testing.T) {
	t.Parallel()

	choices := []Choice{{Value: "one", Label: "One"}}
	testCases := []validateCase{
		{
			name:    "missing key",
			form:    Form{Questions: []Question{{Label: "Odd", Kind: KindText}}},
			wantErr: ErrInvalidForm,
		},
		{
			name:    "missing label",
			form:    Form{Questions: []Question{{Key: "odd", Kind: KindText}}},
			wantErr: ErrInvalidForm,
		},
		{
			name: "unknown kind",
			form: Form{Questions: []Question{
				{Key: "odd", Label: "Odd", Kind: Kind("number")},
			}},
			wantErr: ErrInvalidForm,
		},
		{
			name: "choice without choices",
			form: Form{Questions: []Question{
				{Key: "pick", Label: "Pick", Kind: KindChoice},
			}},
			wantErr: ErrInvalidForm,
		},
		{
			name: "choice with an empty value",
			form: Form{Questions: []Question{{
				Key: "pick", Label: "Pick", Kind: KindChoice,
				Choices: []Choice{{Value: "", Label: "Blank"}},
			}}},
			wantErr: ErrInvalidForm,
		},
		{
			name: "choice with an empty label",
			form: Form{Questions: []Question{{
				Key: "pick", Label: "Pick", Kind: KindChoice,
				Choices: []Choice{{Value: "one", Label: ""}},
			}}},
			wantErr: ErrInvalidForm,
		},
		{
			name: "choice with a duplicate value",
			form: Form{Questions: []Question{{
				Key: "pick", Label: "Pick", Kind: KindChoice,
				Choices: []Choice{
					{Value: "one", Label: "One"},
					{Value: "one", Label: "Again"},
				},
			}}},
			wantErr: ErrInvalidForm,
		},
		{
			name: "choices on a text question",
			form: Form{Questions: []Question{
				{Key: "note", Label: "Note", Kind: KindText, Choices: choices},
			}},
			wantErr: ErrInvalidForm,
		},
		{
			name: "choices on a yes or no question",
			form: Form{Questions: []Question{
				{Key: "gate", Label: "Gate", Kind: KindYesNo, Choices: choices},
			}},
			wantErr: ErrInvalidForm,
		},
	}
	runValidateCases(t, testCases)
}

func TestFormIsComplete(t *testing.T) {
	t.Parallel()

	form := Form{Questions: []Question{
		{Key: "gate", Label: "Gate", Kind: KindYesNo},
		{Key: "why", Label: "Why", Kind: KindText, OnlyIf: "gate"},
		{Key: "note", Label: "Note", Kind: KindText, Optional: true},
	}}
	testCases := []struct {
		name   string
		form   Form
		answer string
		want   bool
	}{
		{
			name:   "every question answered",
			form:   form,
			answer: `{"gate":true,"why":"fits","note":"fine"}`,
			want:   true,
		},
		{
			name:   "optional answer is null",
			form:   form,
			answer: `{"gate":true,"why":"fits","note":null}`,
			want:   true,
		},
		{
			name:   "gated answer skipped as null",
			form:   form,
			answer: `{"gate":false,"why":null,"note":null}`,
			want:   true,
		},
		{
			name:   "gated answer missing after a no",
			form:   form,
			answer: `{"gate":false,"note":null}`,
			want:   false,
		},
		{
			name:   "gated answer null after a yes",
			form:   form,
			answer: `{"gate":true,"why":null,"note":null}`,
			want:   false,
		},
		{
			name:   "required answer is null",
			form:   form,
			answer: `{"gate":null,"why":null,"note":null}`,
			want:   false,
		},
		{
			name:   "question key missing",
			form:   form,
			answer: `{"gate":true,"why":"fits"}`,
			want:   false,
		},
		{
			name:   "extra keys are accepted",
			form:   form,
			answer: `{"gate":false,"why":null,"note":null,"extra":1}`,
			want:   true,
		},
		{
			name:   "answer is not an object",
			form:   form,
			answer: `["gate"]`,
			want:   false,
		},
		{
			name:   "answer is null",
			form:   form,
			answer: `null`,
			want:   false,
		},
		{
			name:   "answer is not json",
			form:   form,
			answer: `{"gate":`,
			want:   false,
		},
		{
			name:   "form without questions",
			form:   Form{Text: "just read"},
			answer: `{}`,
			want:   true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := testCase.form.IsComplete(json.RawMessage(testCase.answer))
			if got != testCase.want {
				t.Fatalf("IsComplete(%s) = %v, want %v", testCase.answer, got, testCase.want)
			}
		})
	}
}
