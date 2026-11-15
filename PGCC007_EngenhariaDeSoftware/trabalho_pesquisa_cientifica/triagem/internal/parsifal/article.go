package parsifal

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/url"
	"strings"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/textkey"

	"github.com/PuerkitoBio/goquery"
)

var (
	ErrSaveRejected      = errors.New("parsifal rejected the article update")
	ErrUnknownCriterion  = errors.New("criterion is not a selection criterion of the review")
	ErrCriterionMismatch = errors.New("criterion group does not match the status")
)

type CriterionKind string

const (
	KindInclusion CriterionKind = "inclusion"
	KindExclusion CriterionKind = "exclusion"
)

type Criterion struct {
	ID    string
	Label string
	Kind  CriterionKind
}

type Article struct {
	values   url.Values
	criteria []Criterion
}

func (article Article) ID() ArticleID { return ArticleID(article.values.Get("article-id")) }

func (article Article) Title() string { return article.values.Get("title") }

func (article Article) DOI() string { return article.values.Get("doi") }

func (article Article) Status() Status { return Status(article.values.Get("status")) }

func (article Article) Comment() string { return article.values.Get("comments") }

func (article Article) Criterion() Criterion {
	return article.criterionByID(article.values.Get("selection_criteria"))
}

func (article Article) Summary() string {
	if label := article.Criterion().Label; label != "" {
		return article.Status().String() + " / " + label
	}
	return article.Status().String()
}

func (article Article) IsSameDecision(other Article) bool {
	return article.Status() == other.Status() && article.Comment() == other.Comment() &&
		article.values.Get("selection_criteria") == other.values.Get("selection_criteria")
}

func (article Article) Decide(decision Decision) (Article, error) {
	criterion, err := article.resolveCriterion(decision)
	if err != nil {
		return Article{}, err
	}
	decided := Article{values: maps.Clone(article.values), criteria: article.criteria}
	decided.values.Set("status", string(decision.Status))
	decided.values.Set("selection_criteria", criterion.ID)
	if decision.Comment != "" {
		decided.values.Set("comments", decision.Comment)
	}
	return decided, nil
}

func (article Article) resolveCriterion(decision Decision) (Criterion, error) {
	kind := map[Status]CriterionKind{StatusAccepted: KindInclusion, StatusRejected: KindExclusion}[decision.Status]
	if decision.Criterion == "" {
		return article.defaultCriterion(kind), nil
	}
	wanted := fold(decision.Criterion)
	for _, criterion := range article.criteria {
		if criterion.ID != decision.Criterion && fold(criterion.Label) != wanted {
			continue
		}
		if kind != "" && criterion.Kind != kind {
			return Criterion{}, ErrCriterionMismatch
		}
		return criterion, nil
	}
	return Criterion{}, ErrUnknownCriterion
}

func (article Article) defaultCriterion(kind CriterionKind) Criterion {
	if kind == "" {
		return Criterion{}
	}
	if current := article.Criterion(); current.Kind == kind {
		return current
	}
	var group []Criterion
	for _, criterion := range article.criteria {
		if criterion.Kind == kind {
			group = append(group, criterion)
		}
	}
	if len(group) != 1 {
		return Criterion{}
	}
	return group[0]
}

func (article Article) criterionByID(id string) Criterion {
	for _, criterion := range article.criteria {
		if criterion.ID == id && id != "" {
			return criterion
		}
	}
	return Criterion{}
}

func (client *Client) Article(ctx context.Context, id ArticleID) (Article, error) {
	page, err := client.get(ctx, "/reviews/conducting/article_details/", url.Values{
		"review-id": {client.reviewID}, "article-id": {string(id)},
	})
	if err != nil {
		return Article{}, fmt.Errorf("open article: %w", err)
	}
	form := page.Find("form#article-details")
	if form.Length() == 0 {
		return Article{}, fmt.Errorf("find article form: %w", ErrUnexpectedPage)
	}
	article := Article{values: formValues(form)}
	for _, group := range form.Find("optgroup").EachIter() {
		kind := KindExclusion
		if strings.HasPrefix(textkey.Fold(group.AttrOr("label", "")), "inclusion") {
			kind = KindInclusion
		}
		for _, option := range group.Find("option").EachIter() {
			article.criteria = append(article.criteria, Criterion{
				ID: option.AttrOr("value", ""), Label: strings.TrimSpace(option.Text()), Kind: kind,
			})
		}
	}
	if article.ID() != id {
		return Article{}, fmt.Errorf("read article form: %w", ErrUnexpectedPage)
	}
	return article, nil
}

func (client *Client) Save(ctx context.Context, article Article) error {
	body, _, err := client.send(ctx, client.postRequest(
		"/reviews/conducting/save_article_details/", client.reviewPath+"conducting/studies/", article.values,
	))
	if err != nil {
		return fmt.Errorf("save article: %w", err)
	}
	table := io.MultiReader(strings.NewReader("<table><tbody>"), bytes.NewReader(body), strings.NewReader("</tbody></table>"))
	page, err := goquery.NewDocumentFromReader(table)
	if err != nil {
		return fmt.Errorf("parse saved row: %w", err)
	}
	for _, row := range page.Find("tr[oid]").EachIter() {
		if row.AttrOr("oid", "") == string(article.ID()) && Status(row.AttrOr("article-status", "")) == article.Status() {
			return nil
		}
	}
	return ErrSaveRejected
}
