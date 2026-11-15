package parsifaltest

import (
	"html/template"
	"net/http"
	"slices"
)

func (server *Server) loginPage(writer http.ResponseWriter, _ *http.Request) {
	setToken(writer)
	render(writer, `<form method="post"><input type="hidden" name="csrfmiddlewaretoken" value="{{.}}">`+
		`<input name="username"><input type="password" name="password"></form>`, csrfToken)
}

func (server *Server) login(writer http.ResponseWriter, request *http.Request) {
	if !hasValidToken(request) {
		http.Error(writer, "csrf", http.StatusForbidden)
		return
	}
	if request.PostFormValue("username") != Username || request.PostFormValue("password") != Password {
		server.loginPage(writer, request)
		return
	}
	http.SetCookie(writer, &http.Cookie{Name: "sessionid", Value: SessionID, Path: "/"})
	http.Redirect(writer, request, "/login/success/", http.StatusFound)
}

func (server *Server) welcome(writer http.ResponseWriter, _ *http.Request) {
	render(writer, `<p>{{.}}</p>`, Username)
}

func (server *Server) studies(writer http.ResponseWriter, _ *http.Request) {
	render(writer, `<input type="hidden" id="review-id" value="{{.}}">`, ReviewID)
}

func (server *Server) list(writer http.ResponseWriter, request *http.Request) {
	if request.URL.Query().Get("review-id") != ReviewID {
		http.Error(writer, "forbidden", http.StatusForbidden)
		return
	}
	server.mutex.Lock()
	defer server.mutex.Unlock()
	render(writer, `<table><tbody>{{range .}}<tr oid="{{.ID}}" article-status="{{.Status}}">`+
		`<td><input type="checkbox" value="{{.ID}}"></td><td>key</td><td>{{.Title}}</td><td>author</td>`+
		`<td>journal</td><td>{{.Year}}</td><td>ana</td><td>today</td><td>{{.Status}}</td></tr>{{end}}</tbody></table>`,
		server.articles)
}

func (server *Server) details(writer http.ResponseWriter, request *http.Request) {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	index := server.index(request.URL.Query().Get("review-id"), request.URL.Query().Get("article-id"))
	if index < 0 {
		http.NotFound(writer, request)
		return
	}
	setToken(writer)
	const layout = `<form name="article-details" id="article-details" method="post" action="">
<input type="hidden" name="csrfmiddlewaretoken" value="{{.Token}}">
<input type="hidden" name="article-id" id="article-id" value="{{.Article.ID}}">
<input type="hidden" name="review-id" id="review-id" value="` + ReviewID + `">
<input type="hidden" name="source-id" id="source-id" value="7">
<select name="status" id="status">{{range .Statuses}}
<option value="{{.}}"{{if eq . $.Article.Status}} selected{{end}}>{{.}}</option>{{end}}
</select>
<select name="selection_criteria"><option value="">Select...</option>
<optgroup label="Inclusion Criterias">{{range .Criteria}}{{if .IsInclusion}}
<option value="{{.ID}}"{{if eq .ID $.Article.CriterionID}} selected{{end}}>{{.Label}}</option>{{end}}{{end}}
</optgroup>
<optgroup label="Exclusion Criterias">{{range .Criteria}}{{if not .IsInclusion}}
<option value="{{.ID}}"{{if eq .ID $.Article.CriterionID}} selected{{end}}>{{.Label}}</option>{{end}}{{end}}
</optgroup>
</select>
<input type="text" name="title" id="title" value="{{.Article.Title}}">
<input type="text" name="year" id="year" value="{{.Article.Year}}">
<input type="text" name="doi" id="doi" value="{{.Article.DOI}}">
{{range .Fields}}<input type="text" name="{{.}}" value="value of {{.}} &amp; more">
{{end}}<textarea name="abstract" id="abstract">An abstract with &lt;tags&gt; &amp; "quotes"</textarea>
<textarea name="comments" id="comments">{{.Article.Comment}}</textarea>
</form>`
	render(writer, layout, struct {
		Article  Article
		Token    string
		Criteria []Criterion
		Statuses []string
		Fields   []string
	}{
		server.articles[index], csrfToken, server.criteria,
		[]string{"U", "R", "A", "D"},
		[]string{
			"author", "keywords", "author_keywords", "bibtex-key", "journal", "document-type", "pages", "volume",
			"url", "affiliation", "publisher", "issn", "language", "note",
		},
	})
}

func (server *Server) save(writer http.ResponseWriter, request *http.Request) {
	server.mutex.Lock()
	defer server.mutex.Unlock()
	if !hasValidToken(request) {
		http.Error(writer, "csrf", http.StatusForbidden)
		return
	}
	index := server.index(request.PostFormValue("review-id"), request.PostFormValue("article-id"))
	if index < 0 || server.isRejectSaves || !hasEveryField(request) {
		http.Error(writer, "bad request", http.StatusBadRequest)
		return
	}
	article := &server.articles[index]
	article.Status = request.PostFormValue("status")
	article.CriterionID = request.PostFormValue("selection_criteria")
	article.Comment = request.PostFormValue("comments")
	server.saves++
	render(writer, `<tr oid="{{.ID}}" article-status="{{.Status}}"><td>{{.Title}}</td></tr>`, *article)
}

func (server *Server) index(reviewID, articleID string) int {
	if reviewID != ReviewID {
		return -1
	}
	return slices.IndexFunc(server.articles, func(article Article) bool { return article.ID == articleID })
}

func setToken(writer http.ResponseWriter) {
	http.SetCookie(writer, &http.Cookie{Name: "csrftoken", Value: csrfToken, Path: "/"})
}

func hasValidToken(request *http.Request) bool {
	cookie, err := request.Cookie("csrftoken")
	return err == nil && cookie.Value == csrfToken && request.PostFormValue("csrfmiddlewaretoken") == csrfToken &&
		request.Referer() != ""
}

func hasEveryField(request *http.Request) bool {
	required := []string{
		"article-id", "review-id", "source-id", "bibtex-key", "title", "author", "journal", "year", "pages",
		"volume", "abstract", "document-type", "doi", "url", "affiliation", "author_keywords", "keywords",
		"publisher", "issn", "language", "note", "comments", "status",
	}
	return !slices.ContainsFunc(required, func(field string) bool { return !request.PostForm.Has(field) })
}

func render(writer http.ResponseWriter, layout string, view any) {
	page := template.Must(template.New("page").Parse(layout))
	if err := page.Execute(writer, view); err != nil {
		http.Error(writer, "render", http.StatusInternalServerError)
	}
}
