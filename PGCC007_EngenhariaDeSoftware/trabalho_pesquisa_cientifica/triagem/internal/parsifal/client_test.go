package parsifal

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/parsifal/parsifaltest"
)

func TestNew(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		url      string
		wantPath string
		wantErr  error
		wantAny  bool
	}{
		{"studies page", "https://parsif.al/owner/review/conducting/studies/", "/owner/review/", nil, false},
		{"review root", "https://parsif.al/owner/review", "/owner/review/", nil, false},
		{"only owner", "https://parsif.al/owner/", "", ErrInvalidReviewURL, false},
		{"no scheme", "/owner/review/", "", ErrInvalidReviewURL, false},
		{"unparsable", "://bad", "", nil, true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			client, err := New(testCase.url, http.DefaultTransport, time.Second)
			if testCase.wantAny {
				if err == nil {
					t.Fatal("expected an error")
				}
				return
			}
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("New() = %v, want %v", err, testCase.wantErr)
			}
			if err == nil && client.reviewPath != testCase.wantPath {
				t.Fatalf("reviewPath = %q, want %q", client.reviewPath, testCase.wantPath)
			}
		})
	}
}

func TestClientLogin(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		reviewPath  string
		credentials Credentials
		wantErr     error
	}{
		{
			"password", parsifaltest.ReviewPath,
			Credentials{Username: parsifaltest.Username, Password: parsifaltest.Password},
			nil,
		},
		{"session", parsifaltest.ReviewPath, Credentials{SessionID: parsifaltest.SessionID}, nil},
		{
			"wrong password", parsifaltest.ReviewPath,
			Credentials{Username: parsifaltest.Username, Password: "x"},
			ErrLoginFailed,
		},
		{"expired session", parsifaltest.ReviewPath, Credentials{SessionID: "old"}, ErrNotAuthenticated},
		{"no credentials", parsifaltest.ReviewPath, Credentials{Username: parsifaltest.Username}, ErrMissingCredential},
		{"unknown review", "/owner/other/", Credentials{SessionID: parsifaltest.SessionID}, ErrPageNotFound},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			_, client := newFakeClient(t, testCase.reviewPath)
			err := client.Login(t.Context(), testCase.credentials)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Login() = %v, want %v", err, testCase.wantErr)
			}
			if err == nil && client.reviewID != parsifaltest.ReviewID {
				t.Fatalf("reviewID = %q, want %q", client.reviewID, parsifaltest.ReviewID)
			}
		})
	}
}

func TestClientUnexpectedStatus(t *testing.T) {
	t.Parallel()

	_, client := loggedIn(t)
	client.reviewID = "999"
	if _, err := client.Studies(t.Context()); !errors.Is(err, ErrUnexpectedStatus) {
		t.Fatalf("Studies() = %v, want %v", err, ErrUnexpectedStatus)
	}
}

func TestClientSendError(t *testing.T) {
	t.Parallel()

	_, client := loggedIn(t)
	client.base.Host = "invalid host"
	if _, err := client.Studies(t.Context()); err == nil {
		t.Fatal("Studies() = nil, want a request error")
	}
}
