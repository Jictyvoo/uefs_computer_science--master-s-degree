package screening

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/reviewer"
)

func TestRenderForm(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		article    Article
		isExternal bool
		want       []string
		wantNone   []string
	}{
		{
			name:    "terminal full metadata",
			article: Article{Row: 3251, Title: "A mapping study", Pages: "1--10", Abstract: "We map.", Keywords: "kw"},
			want: []string{
				"row 3251", "A mapping study", "(10 pages)", "We map.", "kw", "- secondary-se", "- lang", "- not-secondary",
			},
			wantNone: []string{
				"no abstract available", "record --row", "--reviewer", "browse", "ONE article",
				"JSON", "\"decisao\"", "\"confianca\"", "\"justificativa\"", "lang|not-secondary", "## Answer", "## Confidence",
			},
		},
		{
			name:       "external full metadata",
			article:    Article{Row: 3251, Title: "A mapping study", Pages: "1--10", Abstract: "We map.", Keywords: "kw"},
			isExternal: true,
			want: []string{
				"row 3251", "A mapping study", "(10 pages)", "We map.", "kw", "- secondary-se", "- lang", "- not-secondary",
				"As one JSON object", "lang|not-secondary", "\"decisao\"", "\"confianca\"", "\"justificativa\"", "## Confidence",
			},
			wantNone: []string{"no abstract available", "record --row", "--reviewer", "browse", "ONE article"},
		},
		{
			name:     "terminal missing metadata",
			article:  Article{Row: 9, Title: "Untitled"},
			want:     []string{"- Pages: -", "(no abstract available)", "- Keywords: -"},
			wantNone: []string{"pages)", "JSON"},
		},
		{
			name:       "external missing metadata",
			article:    Article{Row: 9, Title: "Untitled"},
			isExternal: true,
			want:       []string{"- Pages: -", "(no abstract available)", "- Keywords: -", "JSON"},
			wantNone:   []string{"pages)"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			var output strings.Builder
			input := FormInput{Article: testCase.article, Criteria: testCriteria(), IsExternal: testCase.isExternal}
			if err := RenderForm(&output, input); err != nil {
				t.Fatalf("RenderForm() = %v", err)
			}
			for _, fragment := range testCase.want {
				if !strings.Contains(output.String(), fragment) {
					t.Fatalf("form misses %q:\n%s", fragment, output.String())
				}
			}
			for _, fragment := range testCase.wantNone {
				if strings.Contains(output.String(), fragment) {
					t.Fatalf("form unexpectedly contains %q:\n%s", fragment, output.String())
				}
			}
		})
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errFailingWriter }

func TestRenderFormWriteError(t *testing.T) {
	t.Parallel()

	err := RenderForm(failingWriter{}, FormInput{Criteria: testCriteria()})
	if err == nil {
		t.Fatal("RenderForm() = nil, want write error")
	}
}

func TestNewForm(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		isExternal bool
		wantJSON   bool
	}{
		{name: "terminal form has no answer block", isExternal: false, wantJSON: false},
		{name: "external form carries the answer block", isExternal: true, wantJSON: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			input := FormInput{
				Article: Article{Row: 3251, Title: "A mapping study"}, Criteria: testCriteria(), IsExternal: testCase.isExternal,
			}
			form, err := NewForm(input)
			if err != nil {
				t.Fatalf("NewForm() = %v", err)
			}
			if !strings.Contains(form.Text, "A mapping study") {
				t.Fatalf("form text misses the title:\n%s", form.Text)
			}
			if got := strings.Contains(form.Text, "As one JSON object"); got != testCase.wantJSON {
				t.Fatalf("answer block present = %v, want %v:\n%s", got, testCase.wantJSON, form.Text)
			}
			assertQuestions(t, form)
		})
	}
}

func assertQuestions(t *testing.T, form reviewer.Form) {
	t.Helper()
	keys := make([]string, 0, len(form.Questions))
	for _, question := range form.Questions {
		keys = append(keys, question.Key)
	}
	if !slices.Equal(keys, []string{"decisao", "confianca", "justificativa"}) {
		t.Fatalf("question keys = %v", keys)
	}
	var values []string
	for _, choice := range form.Questions[0].Choices {
		values = append(values, choice.Value)
	}
	if !slices.Equal(values, []string{"accepted", "lang", "not-secondary"}) {
		t.Fatalf("decision choices = %v, want accepted then exclusions in config order", values)
	}
	if form.Questions[1].Kind != reviewer.KindChoice || len(form.Questions[1].Choices) != 3 {
		t.Fatalf("confidence question = %+v", form.Questions[1])
	}
}

func TestNewFormWithoutCriteria(t *testing.T) {
	t.Parallel()

	if _, err := NewForm(FormInput{Criteria: Criteria{}}); !errors.Is(err, ErrNoCriteria) {
		t.Fatalf("NewForm() = %v, want %v", err, ErrNoCriteria)
	}
}
