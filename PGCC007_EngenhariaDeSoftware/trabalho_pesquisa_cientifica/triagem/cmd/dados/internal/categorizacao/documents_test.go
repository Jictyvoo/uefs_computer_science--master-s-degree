package categorizacao

import (
	"slices"
	"testing"
)

func TestDocumentGroups(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		docType string
		want    string
	}{
		{"journal article", "Article", "Artigo de peri\u00f3dico"},
		{"special issue article", "Special Issue Article", "Artigo de peri\u00f3dico"},
		{"conference paper", "Conference paper", "Trabalho de confer\u00eancia"},
		{"survey", "Survey", "Revis\u00e3o / survey"},
		{"chapter", "Chapter", "Cap\u00edtulo de livro"},
		{"type outside the groups", "Erratum", ""},
	}
	groups := documentGroups()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := groups[testCase.docType]; got != testCase.want {
				t.Fatalf("documentGroups()[%q] = %q, want %q", testCase.docType, got, testCase.want)
			}
		})
	}
}

func TestDocumentTypes(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		articles []fixtureArticle
		want     [][]string
	}{
		{"fixture", fixtureArticles(), [][]string{
			{"grupo", "artigos"},
			{"Artigo de peri\u00f3dico", "2"},
			{"Trabalho de confer\u00eancia", "1"},
			{"Revis\u00e3o / survey", "1"},
			{"Cap\u00edtulo de livro", "1"},
			{"Outros (anais, editorial, errata, retratado e tipos novos)", "1"},
			{"N\u00e3o informado (em branco)", "1"},
			{"Total", "7"},
		}},
		{"no articles", nil, [][]string{
			{"grupo", "artigos"},
			{"Artigo de peri\u00f3dico", "0"},
			{"Trabalho de confer\u00eancia", "0"},
			{"Revis\u00e3o / survey", "0"},
			{"Cap\u00edtulo de livro", "0"},
			{"Outros (anais, editorial, errata, retratado e tipos novos)", "0"},
			{"N\u00e3o informado (em branco)", "0"},
			{"Total", "0"},
		}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := documentTypes(loadFixture(t, testCase.articles))
			if !slices.EqualFunc(got, testCase.want, slices.Equal) {
				t.Fatalf("documentTypes() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestPublicationYears(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		articles []fixtureArticle
		want     [][]string
	}{
		{"fixture", fixtureArticles(), [][]string{
			{"ano", "artigos"}, {"2018", "2"}, {"2019", "3"}, {"2020", "1"}, {"sem ano", "1"}, {"Total", "7"},
		}},
		{"only undated", []fixtureArticle{{id: "1"}}, [][]string{{"ano", "artigos"}, {"sem ano", "1"}, {"Total", "1"}}},
		{"no articles", nil, [][]string{{"ano", "artigos"}, {"Total", "0"}}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := publicationYears(loadFixture(t, testCase.articles))
			if !slices.EqualFunc(got, testCase.want, slices.Equal) {
				t.Fatalf("publicationYears() = %q, want %q", got, testCase.want)
			}
		})
	}
}
