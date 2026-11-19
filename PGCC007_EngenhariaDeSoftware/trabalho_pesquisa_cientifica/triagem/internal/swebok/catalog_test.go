package swebok

import (
	"errors"
	"testing"
)

func loadCatalog(tb testing.TB) Catalog {
	tb.Helper()
	catalog, err := Load()
	if err != nil {
		tb.Fatalf("Load() = %v", err)
	}
	return catalog
}

func TestLoad(t *testing.T) {
	t.Parallel()

	catalog := loadCatalog(t)
	if got := len(catalog.Areas()); got != 18 {
		t.Fatalf("areas = %d, want 18", got)
	}
	for _, area := range catalog.Areas() {
		if area.Scope == "" || len(area.Topics) == 0 || len(area.Signals) == 0 {
			t.Fatalf("area %s lacks scope, topics or signals", area.Label())
		}
	}
}

func TestParseCatalog(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		source  string
		wantErr error
	}{
		{"valid", `[{"number":1,"name":"A","signals":[{"pattern":"a","weight":1}]}]`, nil},
		{"empty", `[]`, ErrInvalidCatalog},
		{"out of order", `[{"number":2,"name":"A"}]`, ErrInvalidCatalog},
		{"unnamed", `[{"number":1,"name":""}]`, ErrInvalidCatalog},
		{"bad regex", `[{"number":1,"name":"A","signals":[{"pattern":"(","weight":1}]}]`, ErrInvalidCatalog},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			_, err := parseCatalog([]byte(testCase.source))
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("parseCatalog() = %v, want %v", err, testCase.wantErr)
			}
		})
	}

	t.Run("invalid json", func(t *testing.T) {
		t.Parallel()
		if _, err := parseCatalog([]byte("{")); err == nil {
			t.Fatal("parseCatalog() error = nil")
		}
	})
}

func TestCatalogLookup(t *testing.T) {
	t.Parallel()

	catalog := loadCatalog(t)
	testCases := []struct {
		name      string
		reference string
		want      int
		wantErr   error
	}{
		{"full label", "07 - Software Maintenance", 7, nil},
		{"label with spaces and case", "  5 - software testing ", 5, nil},
		{"number only", "13", 13, nil},
		{"name only", "Software Architecture", 2, nil},
		{"number and name disagree", "07 - Software Testing", 0, ErrUnknownKA},
		{"unknown name", "Software Gardening", 0, ErrUnknownKA},
		{"unknown number", "19", 0, ErrUnknownKA},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			area, err := catalog.Lookup(testCase.reference)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Lookup() error = %v, want %v", err, testCase.wantErr)
			}
			if area.Number != testCase.want {
				t.Fatalf("Lookup() = %d, want %d", area.Number, testCase.want)
			}
		})
	}
}

func TestKALabel(t *testing.T) {
	t.Parallel()

	if got := (KA{Number: 3, Name: "Software Design"}).Label(); got != "03 - Software Design" {
		t.Fatalf("Label() = %q", got)
	}
}
