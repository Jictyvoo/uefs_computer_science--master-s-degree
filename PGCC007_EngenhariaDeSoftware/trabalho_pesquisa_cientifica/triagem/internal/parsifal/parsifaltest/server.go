package parsifaltest

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
)

const (
	Username   = "ana"
	Password   = "segredo"
	SessionID  = "session-ok"
	ReviewPath = "/owner/review/"
	ReviewID   = "81671"
	csrfToken  = "csrf-token"
)

type Article struct {
	ID, Title, Year, DOI, Status, CriterionID, Comment string
}

type Criterion struct {
	ID, Label   string
	IsInclusion bool
}

type Server struct {
	*httptest.Server
	transport     http.RoundTripper
	mutex         sync.Mutex
	articles      []Article
	criteria      []Criterion
	isRejectSaves bool
	saves         int
}

func New(tb testing.TB, articles []Article, criteria []Criterion) *Server {
	tb.Helper()
	server := &Server{articles: slices.Clone(articles), criteria: slices.Clone(criteria)}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /login/", server.loginPage)
	mux.HandleFunc("POST /login/", server.login)
	mux.HandleFunc("GET /login/success/", server.authenticated(server.welcome))
	mux.HandleFunc("GET "+ReviewPath+"conducting/studies/", server.authenticated(server.studies))
	mux.HandleFunc("GET /reviews/conducting/source_articles/", server.authenticated(server.list))
	mux.HandleFunc("GET /reviews/conducting/article_details/", server.authenticated(server.details))
	mux.HandleFunc("POST /reviews/conducting/save_article_details/", server.authenticated(server.save))
	server.Server = httptest.NewTestServer(tb, mux)
	tb.Cleanup(server.Close)
	server.transport = server.Client().Transport
	return server
}

func (server *Server) ReviewURL() string { return server.URL + ReviewPath }

func (server *Server) Transport() http.RoundTripper { return server.transport }

func (server *Server) RejectSaves() {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	server.isRejectSaves = true
}

func (server *Server) Article(id string) Article {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	for _, article := range server.articles {
		if article.ID == id {
			return article
		}
	}
	return Article{}
}

func (server *Server) Saves() int {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	return server.saves
}

func (server *Server) authenticated(handler http.HandlerFunc) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		if cookie, err := request.Cookie("sessionid"); err != nil || cookie.Value != SessionID {
			http.Redirect(writer, request, "/login/?next="+request.URL.Path, http.StatusFound)
			return
		}
		handler(writer, request)
	}
}
