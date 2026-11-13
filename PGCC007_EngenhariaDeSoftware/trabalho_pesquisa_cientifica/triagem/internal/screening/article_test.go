package screening

import (
	"errors"
	"testing"
)

func TestArticlePageCount(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		pages string
		want  int
	}{
		{"double dash", "527--550", 24},
		{"single dash", "670-675", 6},
		{"spaces", " 1 - 4 ", 4},
		{"empty", "", 0},
		{"single page", "12", 0},
		{"article number", "e123-x", 0},
		{"reversed", "10-2", 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := (Article{Pages: testCase.pages}).PageCount(); got != testCase.want {
				t.Fatalf("PageCount() = %d, want %d", got, testCase.want)
			}
		})
	}
}

func TestRowRangeValidate(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		rows    RowRange
		wantErr error
	}{
		{"valid", RowRange{First: 3251, Last: 3900}, nil},
		{"single row", RowRange{First: 2, Last: 2}, nil},
		{"header row", RowRange{First: 1, Last: 5}, ErrInvalidRange},
		{"inverted", RowRange{First: 10, Last: 5}, ErrInvalidRange},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if err := testCase.rows.Validate(); !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Validate() = %v, want %v", err, testCase.wantErr)
			}
		})
	}
}

func TestRowRangeContains(t *testing.T) {
	t.Parallel()

	rows := RowRange{First: 10, Last: 20}
	testCases := []struct {
		name string
		row  int
		want bool
	}{
		{"first", 10, true},
		{"last", 20, true},
		{"before", 9, false},
		{"after", 21, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := rows.Contains(testCase.row); got != testCase.want {
				t.Fatalf("Contains(%d) = %v, want %v", testCase.row, got, testCase.want)
			}
		})
	}
}
