package swebok

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/reviewer"
)

var errWriterClosed = errors.New("writer closed")

type closedWriter struct{}

func (closedWriter) Write([]byte) (int, error) {
	return 0, errWriterClosed
}

func TestCatalogRenderForm(t *testing.T) {
	t.Parallel()

	catalog := loadCatalog(t)
	dossier := Dossier{
		Row: 7, Title: "Debt study", Year: "2024", DOI: "10.1/x", Abstract: "About debt.",
		Excerpt: "Full text start", FullTextPath: "/tmp/texto/0007.txt",
		Hints: catalog.Score(Document{Title: "Technical debt"}),
	}
	testCases := []struct {
		name     string
		dossier  Dossier
		want     []string
		wantNone []string
	}{
		{
			name:    "with full text",
			dossier: dossier,
			want: []string{
				"Debt study", "18 - Engineering Foundations", "Full text start", "/tmp/texto/0007.txt",
				"07 - Software Maintenance:", "## Boundary rules",
			},
			wantNone: []string{
				"browse the web", "modify any file", "ONLY one JSON", "markdown fence",
				"## Answer", "\"justificativa\"",
			},
		},
		{
			name:     "abstract only",
			dossier:  Dossier{Title: "Only abstract", Abstract: "Short."},
			want:     []string{"Only abstract", "Short.", "no signal matched"},
			wantNone: []string{"Full-text excerpt", "complete extracted text"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			var output strings.Builder
			if err := catalog.RenderForm(&output, testCase.dossier); err != nil {
				t.Fatalf("RenderForm() = %v", err)
			}
			for _, fragment := range testCase.want {
				if !strings.Contains(output.String(), fragment) {
					t.Fatalf("form lacks %q", fragment)
				}
			}
			for _, fragment := range testCase.wantNone {
				if strings.Contains(output.String(), fragment) {
					t.Fatalf("form has %q", fragment)
				}
			}
		})
	}

	t.Run("write failure", func(t *testing.T) {
		t.Parallel()
		if err := catalog.RenderForm(closedWriter{}, dossier); !errors.Is(err, errWriterClosed) {
			t.Fatalf("RenderForm() = %v, want %v", err, errWriterClosed)
		}
	})
}

func TestCatalogForm(t *testing.T) {
	t.Parallel()

	catalog := loadCatalog(t)
	form := catalog.Form("study text")
	if form.Text != "study text" {
		t.Fatalf("Form().Text = %q", form.Text)
	}
	gotKeys := make([]string, 0, len(form.Questions))
	for _, question := range form.Questions {
		gotKeys = append(gotKeys, question.Key)
	}
	wantKeys := []string{
		"engenharia_de_software", "principal", "secundaria", "confianca", "justificativa",
	}
	if !slices.Equal(gotKeys, wantKeys) {
		t.Fatalf("Form() keys = %v, want %v", gotKeys, wantKeys)
	}
	for _, question := range form.Questions[1:3] {
		isConditional := question.OnlyIf == "engenharia_de_software"
		if !isConditional || len(question.Choices) != len(catalog.Areas()) {
			t.Fatalf("question %s = %+v", question.Key, question)
		}
	}
	if form.Questions[1].Optional || !form.Questions[2].Optional {
		t.Fatal("principal must be required and secundaria optional")
	}
}

func TestCatalogFormAnswers(t *testing.T) {
	t.Parallel()

	catalog := loadCatalog(t)
	testCases := []struct {
		name          string
		input         string
		wantPrincipal int
		wantSecondary int
		wantIsSE      bool
		wantErr       error
	}{
		{name: "principal only", input: "s\n7\n\n1\ndivida\n", wantPrincipal: 7, wantIsSE: true},
		{
			name: "both areas", input: "s\n7\n9\n2\ngestao\n",
			wantPrincipal: 7, wantSecondary: 9, wantIsSE: true,
		},
		{name: "outside software engineering", input: "n\n3\nagronomia\n"},
		{name: "repeated area", input: "s\n7\n7\n1\nx\n", wantErr: ErrRepeatedKA},
		{name: "input ends early", input: "s\n7\n", wantErr: reviewer.ErrAborted},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			terminal := reviewer.NewTerminal(strings.NewReader(testCase.input), io.Discard)
			answer, err := terminal.Review(context.Background(), catalog.Form("study text"))
			if err == nil {
				var verdict Verdict
				verdict, err = catalog.ParseVerdict(string(answer))
				if verdict.Principal.Number != testCase.wantPrincipal ||
					verdict.Secondary.Number != testCase.wantSecondary ||
					verdict.IsSoftwareEngineering != testCase.wantIsSE {
					t.Fatalf("ParseVerdict(%s) = %+v", answer, verdict)
				}
			}
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("review error = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}

func TestAnswerFormat(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		want string
	}{
		{name: "heading", want: "## Answer\n"},
		{name: "answer keys", want: "- \"justificativa\": "},
		{name: "no file changes", want: "The reviewer must not modify any file.\n"},
		{
			name: "empty areas outside software engineering",
			want: `When "engenharia_de_software" is false, ` +
				`"principal" and "secundaria" are empty strings.` + "\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := AnswerFormat(); !strings.Contains(got, testCase.want) {
				t.Fatalf("AnswerFormat() lacks %q: %q", testCase.want, got)
			}
		})
	}
}
