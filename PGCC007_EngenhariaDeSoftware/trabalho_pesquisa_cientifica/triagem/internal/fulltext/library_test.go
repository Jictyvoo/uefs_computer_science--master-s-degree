package fulltext

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLibraryFind(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	names := []string{
		"Maintenance_effort_estimation_for_open_source_software_A_systematic_review_10.1109_ICSME.2016.87.pdf",
		"Requirements_engineering_for_sustainable_software_systems_a_mapping_study.PDF",
		"notes.txt",
	}
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			t.Fatalf("write fixture: %v", err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "nested.pdf"), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	library, err := Index(dir)
	if err != nil {
		t.Fatalf("Index() = %v", err)
	}

	testCases := []struct {
		name      string
		doi       string
		title     string
		want      string
		wantFound bool
	}{
		{"doi url", "https://doi.org/10.1109/icsme.2016.87", "", names[0], true},
		{"doi prefix", "doi:10.1109/ICSME.2016.87", "", names[0], true},
		{
			"title prefix", "10.9/none",
			"Requirements engineering for sustainable software systems: a mapping study of 2023", names[1], true,
		},
		{"short title", "", "Requirements engineering", "", false},
		{"unknown", "10.9/none", "A completely different title about something else entirely", "", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, isFound := library.Find(testCase.doi, testCase.title)
			if isFound != testCase.wantFound {
				t.Fatalf("Find() found = %v, want %v", isFound, testCase.wantFound)
			}
			if testCase.wantFound && got != filepath.Join(dir, testCase.want) {
				t.Fatalf("Find() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestIndexMissingDir(t *testing.T) {
	t.Parallel()

	if _, err := Index(filepath.Join(t.TempDir(), "absent")); err == nil {
		t.Fatal("Index() error = nil")
	}
}
