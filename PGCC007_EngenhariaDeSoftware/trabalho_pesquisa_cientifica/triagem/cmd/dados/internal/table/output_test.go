package table

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestTrim(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		rows [][]string
		want [][]string
	}{
		{
			name: "trailing rows and columns",
			rows: [][]string{{"a", "b", "", ""}, {"1", "", "", ""}, {"", "", "", ""}, nil},
			want: [][]string{{"a", "b"}, {"1", ""}},
		},
		{
			name: "short rows are padded",
			rows: [][]string{{"a", "b", "c"}, {"1"}},
			want: [][]string{{"a", "b", "c"}, {"1", "", ""}},
		},
		{
			name: "interior blank row stays",
			rows: [][]string{{"a"}, nil, {"b"}},
			want: [][]string{{"a"}, {""}, {"b"}},
		},
		{name: "all empty", rows: [][]string{{""}, nil}, want: [][]string{}},
		{name: "no rows", rows: nil, want: [][]string{}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := Trim(testCase.rows)
			if !slices.EqualFunc(got, testCase.want, slices.Equal) {
				t.Fatalf("Trim() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestWriteAll(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	target := filepath.Join(dir, "nested", "out.csv")
	outputs := []Output{{Path: target, Rows: [][]string{{"id", "title"}, {"1", "a, \"b\""}}}}
	if err := WriteAll(outputs); err != nil {
		t.Fatalf("WriteAll() = %v", err)
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if want := "id,title\n1,\"a, \"\"b\"\"\"\n"; string(got) != want {
		t.Fatalf("file = %q, want %q", got, want)
	}
	if rows := outputs[0].DataRows(); rows != 1 {
		t.Fatalf("DataRows() = %d, want 1", rows)
	}
	if rows := (Output{}).DataRows(); rows != 0 {
		t.Fatalf("empty DataRows() = %d, want 0", rows)
	}
}

func TestWriteAllReplacesTarget(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		before  string
		rows    [][]string
		want    string
		wantDir []string
	}{
		{"new file", "", [][]string{{"a"}, {"1"}}, "a\n1\n", []string{"out.csv"}},
		{"existing file replaced", "old,old\n", [][]string{{"a"}}, "a\n", []string{"out.csv"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			target := filepath.Join(dir, "out.csv")
			if testCase.before != "" {
				if err := os.WriteFile(target, []byte(testCase.before), 0o600); err != nil {
					t.Fatalf("seed: %v", err)
				}
			}
			if err := WriteAll([]Output{{Path: target, Rows: testCase.rows}}); err != nil {
				t.Fatalf("WriteAll() = %v", err)
			}
			got, err := os.ReadFile(target)
			if err != nil || string(got) != testCase.want {
				t.Fatalf("file = %q, %v, want %q", got, err, testCase.want)
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatalf("read dir: %v", err)
			}
			var names []string
			for _, entry := range entries {
				names = append(names, entry.Name())
			}
			if !slices.Equal(names, testCase.wantDir) {
				t.Fatalf("directory = %q, want %q", names, testCase.wantDir)
			}
		})
	}
}

func TestWriteAllLeavesTargetWhenTempFileFails(t *testing.T) {
	t.Parallel()

	if os.Geteuid() == 0 {
		t.Skip("directory permissions do not bind the superuser")
	}
	dir := t.TempDir()
	target := filepath.Join(dir, "out.csv")
	if err := os.WriteFile(target, []byte("old\n"), 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	if err := WriteAll([]Output{{Path: target, Rows: [][]string{{"new"}}}}); err == nil {
		t.Fatal("WriteAll() = nil, want failure")
	}
	got, err := os.ReadFile(target)
	if err != nil || string(got) != "old\n" {
		t.Fatalf("target = %q, %v, want it untouched", got, err)
	}
}

func TestWriteAllFailures(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	blocker := filepath.Join(dir, "file")
	if err := os.WriteFile(blocker, nil, 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	testCases := []struct {
		name string
		path string
	}{
		{"parent is a file", filepath.Join(blocker, "out.csv")},
		{"target is a directory", dir},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if err := WriteAll(
				[]Output{{Path: testCase.path, Rows: [][]string{{"a"}}}},
			); err == nil {
				t.Fatal("WriteAll() = nil, want failure")
			}
		})
	}
}
