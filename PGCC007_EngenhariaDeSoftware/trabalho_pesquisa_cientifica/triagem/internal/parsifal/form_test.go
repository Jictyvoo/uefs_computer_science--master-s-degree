package parsifal

import (
	"net/url"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
)

func TestFormValues(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		html string
		want url.Values
	}{
		{"empty form", `<form></form>`, url.Values{}},
		{"input value", `<form><input name="title" value="Mapping"></form>`, url.Values{"title": {"Mapping"}}},
		{"input without value", `<form><input name="doi"></form>`, url.Values{"doi": {""}}},
		{"unnamed input skipped", `<form><input value="x"><input name="" value="y"></form>`, url.Values{}},
		{"textarea text", `<form><textarea name="comment">fits well</textarea></form>`, url.Values{"comment": {"fits well"}}},
		{
			"selected option",
			`<form><select name="status"><option value="U">U</option><option value="A" selected>A</option></select></form>`,
			url.Values{"status": {"A"}},
		},
		{
			"first option without selection",
			`<form><select name="status"><option value="U">U</option><option value="A">A</option></select></form>`,
			url.Values{"status": {"U"}},
		},
		{"select without options", `<form><select name="status"></select></form>`, url.Values{"status": {""}}},
		{
			"later field wins",
			`<form><input name="id" value="1"><input name="id" value="2"></form>`,
			url.Values{"id": {"2"}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			document, err := goquery.NewDocumentFromReader(strings.NewReader(testCase.html))
			if err != nil {
				t.Fatalf("parse html: %v", err)
			}
			got := formValues(document.Find("form"))
			if got.Encode() != testCase.want.Encode() {
				t.Fatalf("formValues() = %v, want %v", got, testCase.want)
			}
		})
	}
}
