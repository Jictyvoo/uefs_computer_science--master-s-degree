package parsifal

import (
	"errors"
	"slices"
	"testing"
)

func TestParseStatus(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		input   string
		want    Status
		wantErr error
	}{
		{"english", " Accepted ", StatusAccepted, nil},
		{"letter", "r", StatusRejected, nil},
		{"portuguese feminine", "Rejeitada", StatusRejected, nil},
		{"duplicated", "DUPLICADO", StatusDuplicated, nil},
		{"unclassified accent", "N\u00e3o classificado", StatusUnclassified, nil},
		{"unknown", "maybe", "", ErrUnknownStatus},
		{"empty", "", "", ErrUnknownStatus},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := ParseStatus(testCase.input)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("ParseStatus() error = %v, want %v", err, testCase.wantErr)
			}
			if got != testCase.want {
				t.Fatalf("ParseStatus() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestStatusString(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		status Status
		want   string
	}{
		{StatusAccepted, "Accepted"},
		{StatusRejected, "Rejected"},
		{StatusDuplicated, "Duplicated"},
		{StatusUnclassified, "Unclassified"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.want, func(t *testing.T) {
			t.Parallel()
			if got := testCase.status.String(); got != testCase.want {
				t.Fatalf("String() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestFold(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		input string
		want  string
	}{
		{"N\u00e3o \u00e9 um Estudo  Secund\u00e1rio.", "nao e um estudo secundario"},
		{"\ufeffparsifal_id", "parsifal id"},
		{"Software-Engineering: A (Tertiary) Study", "software engineering a tertiary study"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.want, func(t *testing.T) {
			t.Parallel()
			if got := fold(testCase.input); got != testCase.want {
				t.Fatalf("fold() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestClientStudies(t *testing.T) {
	t.Parallel()

	_, client := loggedIn(t)
	studies, err := client.Studies(t.Context())
	if err != nil {
		t.Fatalf("Studies() = %v", err)
	}
	want := []Study{
		{ID: "1", Title: "Mapping Study of Tests", Year: "2020", Status: StatusUnclassified},
		{ID: "2", Title: "Twin Title", Year: "2021", Status: StatusUnclassified},
		{ID: "3", Title: "Twin Title", Year: "2021", Status: StatusUnclassified},
		{ID: "4", Title: "Copied Review", Status: StatusRejected},
		{ID: "5", Title: "Copied Review", Status: StatusDuplicated},
	}
	if !slices.Equal(studies, want) {
		t.Fatalf("Studies() = %+v, want %+v", studies, want)
	}
}
