package audit

import (
	"slices"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening"
)

func TestDetectorInspect(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		article screening.Article
		want    []string
	}{
		{
			"systematic review",
			screening.Article{
				Title: "Testing smells: a systematic literature review", Pages: "1--20",
				Abstract: "We selected 45 primary studies on software testing.",
			},
			[]string{"review-title", "review-method", "se-term"},
		},
		{
			"short poster in a chapter",
			screening.Article{Title: "A poster", Pages: "10--13", DocumentType: " Chapter "},
			[]string{"short-pages", "book-chapter"},
		},
		{
			"protocol with interviews",
			screening.Article{
				Title:    "Requirements for cloud: a mapping study design",
				Abstract: "This review protocol is complemented by interviews with 12 practitioners.",
			},
			[]string{"review-title", "review-method", "protocol", "empirical-part", "se-term"},
		},
		{
			"education outside se",
			screening.Article{
				Title: "Gamified courses", DocumentType: "Living reference work entry",
				Abstract: "Students in a classroom enjoyed the experience.",
			},
			[]string{"book-chapter", "education"},
		},
		{
			"poster venue",
			screening.Article{Title: "Gesture study", Venue: "HCI International 2018 - Posters' Extended Abstracts"},
			[]string{"incomplete"},
		},
		{
			"combined proceedings volume",
			screening.Article{Title: "Debt in voting", Venue: "ECSA 2023 Tracks, Workshops, and Doctoral Symposium"},
			nil,
		},
		{
			"workshop summary title",
			screening.Article{Title: "3rd International Workshop on Usability Factors", Pages: "453--456"},
			[]string{"short-pages", "incomplete"},
		},
		{
			"german chapter",
			screening.Article{
				Title:    "Verifikation und Validierung",
				Abstract: "Die Verifikation ist mit der Validierung von Software nicht zu verwechseln, und die Pruefung der Anforderungen.",
			},
			[]string{"non-english", "se-term"},
		},
	}
	detector := NewDetector()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := detector.Inspect(testCase.article).Names(); !slices.Equal(got, testCase.want) {
				t.Fatalf("signals = %v, want %v", got, testCase.want)
			}
		})
	}
}
