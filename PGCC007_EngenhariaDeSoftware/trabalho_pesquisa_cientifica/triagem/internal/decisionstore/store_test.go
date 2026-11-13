package decisionstore

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening"
)

func seededStore(t *testing.T, decidedAt time.Time) Store {
	t.Helper()
	store, err := New(filepath.Join(t.TempDir(), "decisoes"))
	if err != nil {
		t.Fatalf("New() = %v", err)
	}
	records := []screening.Record{
		{Row: 3260, Title: "B", Initial: screening.Verdict{Status: screening.StatusAccepted, Rationale: "x", DecidedAt: decidedAt}},
		{Row: 3251, Title: "A", Initial: screening.Verdict{Status: screening.StatusRejected, Criterion: "lang", Rationale: "y"}},
	}
	for _, record := range records {
		if err = store.Save(record); err != nil {
			t.Fatalf("Save() = %v", err)
		}
	}
	if err = os.WriteFile(filepath.Join(store.dir, "notes.txt"), []byte("ignored"), 0o600); err != nil {
		t.Fatalf("write noise: %v", err)
	}
	return store
}

func TestStoreLoad(t *testing.T) {
	t.Parallel()

	store := seededStore(t, time.Date(2026, 11, 16, 10, 0, 0, 0, time.UTC))
	testCases := []struct {
		name    string
		row     int
		want    string
		wantErr error
	}{
		{"saved row", 3260, "B", nil},
		{"other row", 3251, "A", nil},
		{"missing row", 3999, "", ErrNotFound},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := store.Load(testCase.row)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Load() err = %v, want %v", err, testCase.wantErr)
			}
			if got.Title != testCase.want {
				t.Fatalf("title = %q, want %q", got.Title, testCase.want)
			}
		})
	}
}

func TestStoreLoadUnknownKeys(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		content string
		wantErr error
		wantAny bool
	}{
		{"current keys", `{"row":5,"initial":{"status":"Accepted","rationale":"x","decided_at":"2026-11-16T10:00:00Z"}}`, nil, false},
		{"obsolete role keys", `{"row":5,"first":{"status":"Accepted","rationale":"x"},"second":{"status":"Rejected"}}`, ErrLegacyRecord, false},
		{"unknown extra key", `{"row":5,"title":"A","extra":1}`, ErrLegacyRecord, false},
		{"syntax error", `{"row":`, nil, true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			store, err := New(filepath.Join(t.TempDir(), "decisoes"))
			if err != nil {
				t.Fatalf("New() = %v", err)
			}
			if err = os.WriteFile(store.path(5), []byte(testCase.content), 0o600); err != nil {
				t.Fatalf("write: %v", err)
			}
			_, err = store.Load(5)
			switch {
			case testCase.wantAny:
				if err == nil || errors.Is(err, ErrLegacyRecord) {
					t.Fatalf("Load() = %v, want a decode error that is not a migration one", err)
				}
			case !errors.Is(err, testCase.wantErr):
				t.Fatalf("Load() = %v, want %v", err, testCase.wantErr)
			}
			if errors.Is(err, ErrLegacyRecord) && !strings.Contains(err.Error(), store.path(5)) {
				t.Fatalf("Load() = %q, want the file path in the message", err)
			}
			if _, err = store.All(); errors.Is(testCase.wantErr, ErrLegacyRecord) && !errors.Is(err, ErrLegacyRecord) {
				t.Fatalf("All() = %v, want %v", err, ErrLegacyRecord)
			}
			content, readErr := os.ReadFile(store.path(5))
			if readErr != nil || string(content) != testCase.content {
				t.Fatalf("file = %q, %v; want it untouched", content, readErr)
			}
		})
	}
}

func TestStoreAll(t *testing.T) {
	t.Parallel()

	decidedAt := time.Date(2026, 11, 16, 10, 0, 0, 0, time.UTC)
	all, err := seededStore(t, decidedAt).All()
	if err != nil {
		t.Fatalf("All() = %v", err)
	}
	if len(all) != 2 || all[0].Row != 3251 || !all[1].Initial.DecidedAt.Equal(decidedAt) {
		t.Fatalf("All() = %+v", all)
	}
}

func TestStoreFailures(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		prepare func(t *testing.T, store Store)
		act     func(store Store) error
	}{
		{
			name: "corrupt record",
			prepare: func(t *testing.T, store Store) {
				if err := os.WriteFile(store.path(5), []byte("{"), 0o600); err != nil {
					t.Fatalf("write: %v", err)
				}
			},
			act: func(store Store) error { _, err := store.All(); return err },
		},
		{
			name: "unreadable record",
			prepare: func(t *testing.T, store Store) {
				if err := os.Mkdir(store.path(6), 0o755); err != nil {
					t.Fatalf("mkdir: %v", err)
				}
			},
			act: func(store Store) error { _, err := store.Load(6); return err },
		},
		{
			name: "target is a directory",
			prepare: func(t *testing.T, store Store) {
				if err := os.MkdirAll(filepath.Join(store.path(7), "child"), 0o755); err != nil {
					t.Fatalf("mkdir: %v", err)
				}
			},
			act: func(store Store) error { return store.Save(screening.Record{Row: 7}) },
		},
		{
			name: "directory removed",
			prepare: func(t *testing.T, store Store) {
				if err := os.RemoveAll(store.dir); err != nil {
					t.Fatalf("remove: %v", err)
				}
			},
			act: func(store Store) error { _, err := store.All(); return err },
		},
		{
			name: "cannot create temp file",
			prepare: func(t *testing.T, store Store) {
				if err := os.RemoveAll(store.dir); err != nil {
					t.Fatalf("remove: %v", err)
				}
			},
			act: func(store Store) error { return store.Save(screening.Record{Row: 8}) },
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			store, err := New(filepath.Join(t.TempDir(), "decisoes"))
			if err != nil {
				t.Fatalf("New() = %v", err)
			}
			testCase.prepare(t, store)
			if err = testCase.act(store); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestNewFailsOnFile(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	if _, err := New(filepath.Join(path, "decisoes")); err == nil {
		t.Fatal("New() = nil, want error")
	}
}
