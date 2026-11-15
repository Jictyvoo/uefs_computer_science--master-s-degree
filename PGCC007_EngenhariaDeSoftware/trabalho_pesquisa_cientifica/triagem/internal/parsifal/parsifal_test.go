package parsifal

import (
	"testing"
	"time"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/parsifal/parsifaltest"
)

func testCriteria() []parsifaltest.Criterion {
	return []parsifaltest.Criterion{
		{ID: "10", Label: "Estudo secundario em ES", IsInclusion: true},
		{ID: "20", Label: "N\u00e3o est\u00e1 em ingl\u00eas"},
		{ID: "21", Label: "N\u00e3o \u00e9 um estudo secund\u00e1rio"},
	}
}

func testArticles() []parsifaltest.Article {
	return []parsifaltest.Article{
		{ID: "1", Title: "Mapping Study of Tests", Year: "2020", DOI: "10.1/a", Status: "U"},
		{ID: "2", Title: "Twin Title", Year: "2021", DOI: "10.1/b", Status: "U"},
		{ID: "3", Title: "Twin Title", Year: "2021", DOI: "10.1/c", Status: "U"},
		{ID: "4", Title: "Copied Review", DOI: "10.1/d", Status: "R", CriterionID: "21", Comment: "old"},
		{ID: "5", Title: "Copied Review", DOI: "10.1/d", Status: "D"},
	}
}

func newFakeClient(tb testing.TB, reviewPath string) (*parsifaltest.Server, *Client) {
	tb.Helper()
	server := parsifaltest.New(tb, testArticles(), testCriteria())
	client, err := New(server.URL+reviewPath+"conducting/studies/", server.Transport(), time.Minute)
	if err != nil {
		tb.Fatalf("New() = %v", err)
	}
	return server, client
}

func loggedIn(tb testing.TB) (*parsifaltest.Server, *Client) {
	tb.Helper()
	server, client := newFakeClient(tb, parsifaltest.ReviewPath)
	if err := client.Login(tb.Context(), Credentials{SessionID: parsifaltest.SessionID}); err != nil {
		tb.Fatalf("Login() = %v", err)
	}
	return server, client
}
