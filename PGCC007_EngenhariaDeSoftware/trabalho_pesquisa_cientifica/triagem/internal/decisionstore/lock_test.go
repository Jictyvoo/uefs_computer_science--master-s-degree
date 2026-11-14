package decisionstore

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestStoreLock(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		prepare func(t *testing.T, store Store)
		row     int
		wantErr error
		wantAny bool
	}{
		{name: "free row", row: 3},
		{
			name: "row held by another session",
			prepare: func(t *testing.T, store Store) {
				if _, err := store.Lock(3); err != nil {
					t.Fatalf("first Lock() = %v", err)
				}
			},
			row:     3,
			wantErr: ErrLocked,
		},
		{
			name: "other row is free",
			prepare: func(t *testing.T, store Store) {
				if _, err := store.Lock(4); err != nil {
					t.Fatalf("first Lock() = %v", err)
				}
			},
			row: 3,
		},
		{
			name: "directory removed",
			prepare: func(t *testing.T, store Store) {
				if err := os.RemoveAll(store.dir); err != nil {
					t.Fatalf("remove: %v", err)
				}
			},
			row:     3,
			wantAny: true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			store, err := New(filepath.Join(t.TempDir(), "decisoes"))
			if err != nil {
				t.Fatalf("New() = %v", err)
			}
			if testCase.prepare != nil {
				testCase.prepare(t, store)
			}
			release, err := store.Lock(testCase.row)
			switch {
			case testCase.wantAny:
				if err == nil || errors.Is(err, ErrLocked) {
					t.Fatalf("Lock() = %v, want a create error", err)
				}
				return
			case !errors.Is(err, testCase.wantErr):
				t.Fatalf("Lock() = %v, want %v", err, testCase.wantErr)
			}
			if testCase.wantErr == nil {
				assertReleaseCycle(t, store, testCase.row, release)
			}
		})
	}
}

func assertReleaseCycle(t *testing.T, store Store, row int, release func() error) {
	t.Helper()
	if _, err := os.Stat(store.lockPath(row)); err != nil {
		t.Fatalf("lock file missing while held: %v", err)
	}
	if err := release(); err != nil {
		t.Fatalf("release() = %v", err)
	}
	if _, err := os.Stat(store.lockPath(row)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("lock file after release: %v, want not exist", err)
	}
	if _, err := store.Lock(row); err != nil {
		t.Fatalf("Lock() after release = %v", err)
	}
}

func TestStoreLockReleaseFailure(t *testing.T) {
	t.Parallel()

	store, err := New(filepath.Join(t.TempDir(), "decisoes"))
	if err != nil {
		t.Fatalf("New() = %v", err)
	}
	release, err := store.Lock(3)
	if err != nil {
		t.Fatalf("Lock() = %v", err)
	}
	if err = os.Remove(store.lockPath(3)); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if err = release(); err == nil {
		t.Fatal("release() = nil, want an error for the vanished lock file")
	}
}

func TestStoreAllIgnoresLocks(t *testing.T) {
	t.Parallel()

	store, err := New(filepath.Join(t.TempDir(), "decisoes"))
	if err != nil {
		t.Fatalf("New() = %v", err)
	}
	if _, err = store.Lock(3); err != nil {
		t.Fatalf("Lock() = %v", err)
	}
	records, err := store.All()
	if err != nil || len(records) != 0 {
		t.Fatalf("All() = %v, %v; want no records while a lock is held", records, err)
	}
}
