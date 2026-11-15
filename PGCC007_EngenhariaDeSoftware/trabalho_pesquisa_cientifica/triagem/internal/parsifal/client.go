package parsifal

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

var (
	ErrInvalidReviewURL  = errors.New("review url must be https://host/<owner>/<review>/")
	ErrMissingCredential = errors.New("parsifal needs a session id or a username and password")
	ErrLoginFailed       = errors.New("parsifal rejected the username or password")
	ErrNotAuthenticated  = errors.New("parsifal session is not authenticated")
	ErrPageNotFound      = errors.New("parsifal page not found or review not shared with this account")
	ErrUnexpectedStatus  = errors.New("unexpected parsifal http status")
	ErrUnexpectedPage    = errors.New("unexpected parsifal page layout")
)

const loginPath = "/login/"

type Credentials struct {
	Username  string
	Password  string
	SessionID string
}

type Client struct {
	http       *http.Client
	base       *url.URL
	reviewPath string
	reviewID   string
}

func New(reviewURL string, transport http.RoundTripper, timeout time.Duration) (*Client, error) {
	parsed, err := url.Parse(reviewURL)
	if err != nil {
		return nil, fmt.Errorf("parse review url: %w", err)
	}
	segments := strings.FieldsFunc(parsed.Path, func(char rune) bool { return char == '/' })
	if parsed.Scheme == "" || parsed.Host == "" || len(segments) < 2 {
		return nil, ErrInvalidReviewURL
	}
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, fmt.Errorf("create cookie jar: %w", err)
	}
	return &Client{
		http:       &http.Client{Transport: transport, Jar: jar, Timeout: timeout},
		base:       &url.URL{Scheme: parsed.Scheme, Host: parsed.Host},
		reviewPath: "/" + segments[0] + "/" + segments[1] + "/",
	}, nil
}

func (client *Client) Login(ctx context.Context, credentials Credentials) error {
	switch {
	case credentials.SessionID != "":
		client.http.Jar.SetCookies(client.base, []*http.Cookie{{Name: "sessionid", Value: credentials.SessionID}})
	case credentials.Username != "" && credentials.Password != "":
		if err := client.signIn(ctx, credentials); err != nil {
			return err
		}
	default:
		return ErrMissingCredential
	}
	page, err := client.get(ctx, client.reviewPath+"conducting/studies/", nil)
	if err != nil {
		return fmt.Errorf("open review: %w", err)
	}
	if client.reviewID = page.Find("#review-id").AttrOr("value", ""); client.reviewID == "" {
		return fmt.Errorf("find review id: %w", ErrUnexpectedPage)
	}
	return nil
}

func (client *Client) signIn(ctx context.Context, credentials Credentials) error {
	page, err := client.get(ctx, loginPath, nil)
	if err != nil {
		return fmt.Errorf("open login: %w", err)
	}
	token := page.Find("input[name=csrfmiddlewaretoken]").AttrOr("value", "")
	if token == "" {
		return fmt.Errorf("find login token: %w", ErrUnexpectedPage)
	}
	form := url.Values{
		"csrfmiddlewaretoken": {token},
		"username":            {credentials.Username},
		"password":            {credentials.Password},
	}
	_, landing, err := client.send(ctx, client.postRequest(loginPath, loginPath, form))
	if err != nil {
		return fmt.Errorf("submit login: %w", err)
	}
	if landing.Path == loginPath {
		return ErrLoginFailed
	}
	return nil
}

func (client *Client) get(ctx context.Context, path string, query url.Values) (*goquery.Document, error) {
	body, _, err := client.send(ctx, func() (*http.Request, error) {
		target := client.base.JoinPath(path)
		target.RawQuery = query.Encode()
		return http.NewRequest(http.MethodGet, target.String(), nil)
	})
	if err != nil {
		return nil, err
	}
	page, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("parse page: %w", err)
	}
	return page, nil
}

func (client *Client) postRequest(path, refererPath string, form url.Values) func() (*http.Request, error) {
	return func() (*http.Request, error) {
		request, err := http.NewRequest(http.MethodPost, client.base.JoinPath(path).String(), strings.NewReader(form.Encode()))
		if err != nil {
			return nil, err
		}
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		request.Header.Set("Referer", client.base.JoinPath(refererPath).String())
		request.Header.Set("X-Requested-With", "XMLHttpRequest")
		return request, nil
	}
}

func (client *Client) send(ctx context.Context, build func() (*http.Request, error)) ([]byte, *url.URL, error) {
	request, err := build()
	if err != nil {
		return nil, nil, fmt.Errorf("build request: %w", err)
	}
	response, err := client.http.Do(request.WithContext(ctx))
	if err != nil {
		return nil, nil, fmt.Errorf("send request: %w", err)
	}
	defer func() { _ = response.Body.Close() }()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("read response: %w", err)
	}
	landing := response.Request.URL
	switch {
	case landing.Path == loginPath && request.URL.Path != loginPath:
		return nil, nil, ErrNotAuthenticated
	case response.StatusCode == http.StatusNotFound:
		return nil, nil, ErrPageNotFound
	case response.StatusCode == http.StatusBadRequest:
		return nil, nil, ErrSaveRejected
	case response.StatusCode != http.StatusOK:
		return nil, nil, ErrUnexpectedStatus
	}
	return body, landing, nil
}
