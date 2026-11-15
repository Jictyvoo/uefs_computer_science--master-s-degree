package parsifal

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strings"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/textkey"
)

var ErrUnknownStatus = errors.New("unknown status, use accepted, rejected, duplicated or unclassified")

type (
	ArticleID string
	Status    string
)

const (
	StatusUnclassified Status = "U"
	StatusRejected     Status = "R"
	StatusAccepted     Status = "A"
	StatusDuplicated   Status = "D"
)

type Study struct {
	ID     ArticleID
	Title  string
	Year   string
	Status Status
}

func ParseStatus(value string) (Status, error) {
	aliases := map[Status][]string{
		StatusAccepted:     {"a", "accepted", "aceito", "aceita", "incluido", "incluida"},
		StatusRejected:     {"r", "rejected", "rejeitado", "rejeitada", "excluido", "excluida"},
		StatusDuplicated:   {"d", "duplicated", "duplicado", "duplicada"},
		StatusUnclassified: {"u", "unclassified", "nao classificado", "nao classificada"},
	}
	normalized := fold(value)
	for status, names := range aliases {
		if slices.Contains(names, normalized) {
			return status, nil
		}
	}
	return "", ErrUnknownStatus
}

func (status Status) String() string {
	switch status {
	case StatusAccepted:
		return "Accepted"
	case StatusRejected:
		return "Rejected"
	case StatusDuplicated:
		return "Duplicated"
	default:
		return "Unclassified"
	}
}

func (client *Client) Studies(ctx context.Context) ([]Study, error) {
	page, err := client.get(ctx, "/reviews/conducting/source_articles/", url.Values{
		"review-id": {client.reviewID}, "source-id": {"None"},
	})
	if err != nil {
		return nil, fmt.Errorf("list articles: %w", err)
	}
	const titleCell, yearCell = 2, 5
	var studies []Study
	for _, row := range page.Find("tr[oid]").EachIter() {
		cells := row.Find("td")
		if cells.Length() <= yearCell {
			return nil, fmt.Errorf("read article row: %w", ErrUnexpectedPage)
		}
		studies = append(studies, Study{
			ID:     ArticleID(row.AttrOr("oid", "")),
			Title:  strings.TrimSpace(cells.Eq(titleCell).Text()),
			Year:   strings.TrimSpace(cells.Eq(yearCell).Text()),
			Status: Status(row.AttrOr("article-status", "")),
		})
	}
	return studies, nil
}

func fold(value string) string {
	return textkey.Words(value)
}

var _ fmt.Stringer = (*Status)(nil)
