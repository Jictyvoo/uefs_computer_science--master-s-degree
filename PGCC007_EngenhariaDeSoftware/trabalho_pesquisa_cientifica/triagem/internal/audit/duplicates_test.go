package audit

import (
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening"
)

func TestDuplicateIndexObserve(t *testing.T) {
	t.Parallel()

	steps := []struct {
		name    string
		article screening.Article
		want    int
	}{
		{"first seen", screening.Article{Row: 2, DOI: "10.1/A", Title: "Testing smells in practice today"}, 0},
		{"same doi", screening.Article{Row: 3, DOI: " 10.1/a ", Title: "Other"}, 2},
		{"same title", screening.Article{Row: 4, Title: "Testing  Smells in practice, today!"}, 2},
		{"generic title", screening.Article{Row: 5, Title: "Introduction"}, 0},
		{"generic title again", screening.Article{Row: 6, Title: "Introduction"}, 0},
		{"same row again", screening.Article{Row: 2, DOI: "10.1/a"}, 0},
		{"new paper", screening.Article{Row: 7, DOI: "10.1/b", Title: "A mapping of code review studies"}, 0},
	}
	index := NewDuplicateIndex()
	for _, step := range steps {
		if got := index.Observe(step.article); got != step.want {
			t.Fatalf("%s: Observe() = %d, want %d", step.name, got, step.want)
		}
	}
}
