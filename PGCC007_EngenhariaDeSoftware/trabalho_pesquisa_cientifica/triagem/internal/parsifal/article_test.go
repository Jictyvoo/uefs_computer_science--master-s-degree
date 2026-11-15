package parsifal

import (
	"errors"
	"testing"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/parsifal/parsifaltest"
)

func TestClientArticle(t *testing.T) {
	t.Parallel()

	_, client := loggedIn(t)
	article, err := client.Article(t.Context(), "4")
	if err != nil {
		t.Fatalf("Article() = %v", err)
	}
	got := []string{
		string(article.ID()), article.Title(), article.DOI(), string(article.Status()), article.Comment(),
		article.Summary(), article.values.Get("abstract"), article.values.Get("journal"),
	}
	want := []string{
		"4", "Copied Review", "10.1/d", "R", "old", "Rejected / N\u00e3o \u00e9 um estudo secund\u00e1rio",
		`An abstract with <tags> & "quotes"`, "value of journal & more",
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("field %d = %q, want %q", index, got[index], want[index])
		}
	}
	if _, err = client.Article(t.Context(), "404"); !errors.Is(err, ErrPageNotFound) {
		t.Fatalf("Article(missing) = %v, want %v", err, ErrPageNotFound)
	}
}

func TestArticleDecide(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		articleID     ArticleID
		decision      Decision
		wantCriterion string
		wantComment   string
		wantErr       error
	}{
		{"accepted takes the only inclusion", "1", Decision{Status: StatusAccepted}, "10", "", nil},
		{
			"label folded", "1",
			Decision{Status: StatusRejected, Criterion: "nao e um estudo secundario", Comment: "c"},
			"21", "c", nil,
		},
		{"criterion id", "1", Decision{Status: StatusRejected, Criterion: "20"}, "20", "", nil},
		{"rejected keeps current", "4", Decision{Status: StatusRejected}, "21", "old", nil},
		{"rejected without hint", "1", Decision{Status: StatusRejected}, "", "", nil},
		{"duplicated clears", "4", Decision{Status: StatusDuplicated}, "", "old", nil},
		{"unknown label", "1", Decision{Status: StatusRejected, Criterion: "off topic"}, "", "", ErrUnknownCriterion},
		{"wrong group", "1", Decision{Status: StatusAccepted, Criterion: "20"}, "", "", ErrCriterionMismatch},
	}
	_, client := loggedIn(t)
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			article, err := client.Article(t.Context(), testCase.articleID)
			if err != nil {
				t.Fatalf("Article() = %v", err)
			}
			decided, err := article.Decide(testCase.decision)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Decide() = %v, want %v", err, testCase.wantErr)
			}
			if err != nil {
				return
			}
			if decided.Status() != testCase.decision.Status || decided.Criterion().ID != testCase.wantCriterion ||
				decided.Comment() != testCase.wantComment {
				t.Fatalf("decided = %s %q %q", decided.Status(), decided.Criterion().ID, decided.Comment())
			}
			if article.Status() == decided.Status() && testCase.decision.Status != article.Status() {
				t.Fatal("Decide() changed the original article")
			}
		})
	}
}

func TestClientSave(t *testing.T) {
	t.Parallel()

	original := testArticles()[0]
	accepted := original
	accepted.Status, accepted.CriterionID, accepted.Comment = "A", "10", "fits"
	testCases := []struct {
		name         string
		isRejectSave bool
		want         parsifaltest.Article
		wantErr      error
	}{
		{"saved", false, accepted, nil},
		{"rejected", true, original, ErrSaveRejected},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			server, client := loggedIn(t)
			if testCase.isRejectSave {
				server.RejectSaves()
			}
			article, err := client.Article(t.Context(), "1")
			if err != nil {
				t.Fatalf("Article() = %v", err)
			}
			decided, err := article.Decide(Decision{Status: StatusAccepted, Comment: "fits"})
			if err != nil {
				t.Fatalf("Decide() = %v", err)
			}
			if err = client.Save(t.Context(), decided); !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Save() = %v, want %v", err, testCase.wantErr)
			}
			if saved := server.Article("1"); saved != testCase.want {
				t.Fatalf("server article = %+v, want %+v", saved, testCase.want)
			}
		})
	}
}
