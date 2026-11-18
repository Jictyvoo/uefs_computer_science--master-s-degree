package fulltext

import (
	"strings"
	"testing"
)

func TestMentionsTitle(t *testing.T) {
	t.Parallel()

	title := "Model-driven development of accessible software: a systematic literature review"
	testCases := []struct {
		name  string
		text  string
		title string
		want  bool
	}{
		{"same paper", "Universal Access\nModel-driven development of accessible soft-\nware: a systematic literature review", title, true},
		{"extra acronym", "Natural Language Processing (NLP) for Requirements Engineering", "Natural Language Processing for Requirements Engineering", true},
		{"other paper", "Benchmarking between the DQL Index and the Web Application Accessibility Index", title, false},
		{"title beyond the head", strings.Repeat("filler ", 1000) + title, title, false},
		{"only short words", "anything", "On a UX", true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := MentionsTitle(testCase.text, testCase.title); got != testCase.want {
				t.Fatalf("MentionsTitle() = %v, want %v", got, testCase.want)
			}
		})
	}
}
