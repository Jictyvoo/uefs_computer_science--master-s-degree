package parsifal

import (
	"net/url"

	"github.com/PuerkitoBio/goquery"
)

func formValues(form *goquery.Selection) url.Values {
	values := url.Values{}
	for _, field := range form.Find("input[name], textarea[name], select[name]").EachIter() {
		name := field.AttrOr("name", "")
		if name == "" {
			continue
		}
		switch goquery.NodeName(field) {
		case "textarea":
			values.Set(name, field.Text())
		case "select":
			values.Set(name, selectedOption(field))
		default:
			values.Set(name, field.AttrOr("value", ""))
		}
	}
	return values
}

func selectedOption(field *goquery.Selection) string {
	options := field.Find("option")
	if selected := options.Filter("[selected]"); selected.Length() > 0 {
		options = selected
	}
	return options.First().AttrOr("value", "")
}
