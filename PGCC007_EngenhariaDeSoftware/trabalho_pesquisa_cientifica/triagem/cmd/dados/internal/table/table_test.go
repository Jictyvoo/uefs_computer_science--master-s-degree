package table

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		input       string
		wantHeader  []string
		wantRecords []Record
		wantErr     error
		isFailure   bool
	}{
		{
			name:       "quoted fields and short rows",
			input:      "id,title,note\n1,\"a, b\",x\n2,plain\n",
			wantHeader: []string{"id", "title", "note"},
			wantRecords: []Record{
				{"id": "1", "title": "a, b", "note": "x"},
				{"id": "2", "title": "plain"},
			},
		},
		{
			name:        "header only",
			input:       "id,title\n",
			wantHeader:  []string{"id", "title"},
			wantRecords: []Record{},
		},
		{name: "empty input", input: "", wantErr: ErrNoHeader},
		{name: "bare quote", input: "id\n\"broken\n", isFailure: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := Parse(strings.NewReader(testCase.input))
			if testCase.isFailure {
				if err == nil {
					t.Fatal("Parse() = nil error, want failure")
				}
				return
			}
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Parse() err = %v, want %v", err, testCase.wantErr)
			}
			if !slices.Equal(got.Header, testCase.wantHeader) {
				t.Fatalf("Header = %q, want %q", got.Header, testCase.wantHeader)
			}
			if len(got.Records) != len(testCase.wantRecords) {
				t.Fatalf("Records = %v, want %v", got.Records, testCase.wantRecords)
			}
			for position, want := range testCase.wantRecords {
				if len(got.Records[position]) != len(want) {
					t.Fatalf("Records[%d] = %v, want %v", position, got.Records[position], want)
				}
				for key, value := range want {
					if got.Records[position][key] != value {
						t.Fatalf(
							"Records[%d][%q] = %q, want %q",
							position,
							key,
							got.Records[position][key],
							value,
						)
					}
				}
			}
		})
	}
}

func TestRead(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	good := filepath.Join(dir, "good.csv")
	if err := os.WriteFile(good, []byte("a,b\n1,2\n"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	got, err := Read(good)
	if err != nil || len(got.Records) != 1 || got.Records[0]["b"] != "2" {
		t.Fatalf("Read() = %v, %v", got, err)
	}
	if _, err = Read(filepath.Join(dir, "missing.csv")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Read(missing) err = %v, want not exist", err)
	}
}

func TestRequire(t *testing.T) {
	t.Parallel()

	table := Table{Header: []string{"id", "title"}}
	testCases := []struct {
		name    string
		names   []string
		wantErr error
	}{
		{"all present", []string{"id", "title"}, nil},
		{"one missing", []string{"id", "year"}, ErrNoColumn},
		{"none asked", nil, nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if err := table.Require(testCase.names...); !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Require() err = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}
