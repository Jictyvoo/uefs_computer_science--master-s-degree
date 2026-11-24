package categorizacao

import (
	"strconv"
	"testing"
)

func trendFixture() []fixtureArticle {
	const (
		rising   = "05 - Software Testing"
		constant = "02 - Software Architecture"
	)
	var records []fixtureArticle
	add := func(year int, area string) {
		records = append(records, fixtureArticle{
			id: strconv.Itoa(len(records) + 1), pair: "1", pairName: "Elienaide e Diones", year: strconv.Itoa(year),
			docType: "Article", area: area, status: "x",
		})
	}
	for year := trendFirst; year <= trendLast; year++ {
		for range year - trendFirst + 1 {
			add(year, rising)
		}
		for range 10 {
			add(year, constant)
		}
	}
	add(trendLast, "17 - Mathematical Foundations")
	return records
}

func TestEvolutionTrends(t *testing.T) {
	t.Parallel()

	outputs, err := Analyze(writeCategorization(t, fixtureRows(trendFixture())))
	if err != nil {
		t.Fatalf("Analyze() = %v", err)
	}
	rows := outputRows(outputs, "evolucao_tendencia.csv")
	testCases := []struct {
		name          string
		area          string
		wantArticles  string
		wantKendall   string
		wantPeak      string
		wantTendency  string
		wantEarlyZero bool
	}{
		{"rising area", "05 - Software Testing", "66", "54", "2025", "\u25b2 Crescente", false},
		{"falling area", "02 - Software Architecture", "110", "-55", "2015", "\u25bc Decrescente", false},
		{"few articles", "17 - Mathematical Foundations", "1", "10", "2025", "Poucos artigos", true},
		{"no articles", "01 - Software Requirements", "0", "0", "\u2014", "Poucos artigos", true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			row := rowByKey(rows, testCase.area)
			if len(row) != 11 {
				t.Fatalf("row %q = %q, want 11 columns", testCase.area, row)
			}
			got := []string{row[1], row[7], row[9], row[10]}
			want := []string{testCase.wantArticles, testCase.wantKendall, testCase.wantPeak, testCase.wantTendency}
			for position := range got {
				if got[position] != want[position] {
					t.Fatalf("row %q = %q, want %q", testCase.area, got, want)
				}
			}
			if testCase.wantEarlyZero && row[2] != "0" {
				t.Fatalf("early share = %q, want 0", row[2])
			}
		})
	}
}

func TestClassify(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		window     int
		slope      float64
		regression float64
		kendall    float64
		want       string
	}{
		{"few articles", 9, 1, 0.001, 0.001, "Poucos artigos"},
		{"both tests rising", 10, 1, 0.04, 0.04, "\u25b2 Crescente"},
		{"both tests falling", 10, -1, 0.04, 0.04, "\u25bc Decrescente"},
		{"one test rising", 10, 1, 0.04, 0.5, "Ind\u00edcio de alta (s\u00f3 1 teste)"},
		{"one test falling", 10, -1, 0.5, 0.04, "Ind\u00edcio de queda (s\u00f3 1 teste)"},
		{"no test", 10, 1, 0.05, 0.05, "Est\u00e1vel"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := classify(testCase.window, testCase.slope, testCase.regression, testCase.kendall); got != testCase.want {
				t.Fatalf("classify() = %q, want %q", got, testCase.want)
			}
		})
	}
}
