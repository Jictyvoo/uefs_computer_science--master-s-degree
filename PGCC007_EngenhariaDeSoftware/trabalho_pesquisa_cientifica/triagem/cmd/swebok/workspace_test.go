package main

import (
	"path/filepath"
	"testing"
)

func TestCSVRoundTrip(t *testing.T) {
	t.Parallel()

	blocker := filepath.Join(t.TempDir(), "file")
	writeFile(t, blocker, "")
	malformed := filepath.Join(t.TempDir(), "bad.csv")
	writeFile(t, malformed, "a,\"b\n")

	testCases := []struct {
		name     string
		write    string
		read     string
		rows     [][]string
		wantErr  bool
		wantRows int
	}{
		{name: "round trip", rows: [][]string{{"a", "b"}, {"1", "2"}}, wantRows: 2},
		{name: "write under a file", write: filepath.Join(blocker, "x", "out.csv"), wantErr: true},
		{name: "write into a directory", write: t.TempDir(), wantErr: true},
		{name: "read missing", read: filepath.Join(t.TempDir(), "absent.csv"), wantErr: true},
		{name: "read malformed", read: malformed, wantErr: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), "nested", "out.csv")
			var err error
			switch {
			case testCase.write != "":
				err = writeCSV(testCase.write, testCase.rows)
			case testCase.read != "":
				_, err = readCSV(testCase.read)
			default:
				if err = writeCSV(path, testCase.rows); err == nil {
					var rows [][]string
					rows, err = readCSV(path)
					if len(rows) != testCase.wantRows {
						t.Fatalf("readCSV() rows = %d", len(rows))
					}
				}
			}
			if (err != nil) != testCase.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, testCase.wantErr)
			}
		})
	}
}
