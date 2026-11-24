package categorizacao

import (
	"maps"
	"slices"
	"testing"
)

func TestNewGrid(t *testing.T) {
	t.Parallel()

	const (
		requirements = "01 - Software Requirements"
		unlisted     = "99 - Unlisted Area"
	)
	testCases := []struct {
		name         string
		articles     []fixtureArticle
		wantYears    []int
		wantAll      map[int]int
		wantWithArea map[int]int
		wantRows     map[string]map[int]int
	}{
		{
			name: "years fill the gaps and undated articles are ignored",
			articles: []fixtureArticle{
				{id: "1", year: "2018", area: requirements},
				{id: "2", year: "2020", area: OutOfScope},
				{id: "3", year: "2020"},
				{id: "4", area: requirements},
			},
			wantYears:    []int{2018, 2019, 2020},
			wantAll:      map[int]int{2018: 1, 2020: 2},
			wantWithArea: map[int]int{2018: 1, 2020: 1},
			wantRows:     map[string]map[int]int{requirements: {2018: 1}, OutOfScope: {2020: 1}},
		},
		{
			name:         "area outside the rows counts only as classified",
			articles:     []fixtureArticle{{id: "1", year: "2019", area: unlisted}},
			wantYears:    []int{2019},
			wantAll:      map[int]int{2019: 1},
			wantWithArea: map[int]int{2019: 1},
			wantRows:     map[string]map[int]int{requirements: {}, OutOfScope: {}},
		},
		{
			name:         "no articles",
			wantAll:      map[int]int{},
			wantWithArea: map[int]int{},
			wantRows:     map[string]map[int]int{requirements: {}, OutOfScope: {}},
		},
	}
	areas := []string{requirements}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			board := newGrid(areas, loadFixture(t, testCase.articles))
			if !slices.Equal(board.years, testCase.wantYears) {
				t.Fatalf("years = %v, want %v", board.years, testCase.wantYears)
			}
			if !maps.Equal(board.all, testCase.wantAll) {
				t.Fatalf("all = %v, want %v", board.all, testCase.wantAll)
			}
			if !maps.Equal(board.withArea, testCase.wantWithArea) {
				t.Fatalf("withArea = %v, want %v", board.withArea, testCase.wantWithArea)
			}
			if len(board.counts) != len(testCase.wantRows) {
				t.Fatalf("rows = %d, want %d", len(board.counts), len(testCase.wantRows))
			}
			for area, want := range testCase.wantRows {
				if !maps.Equal(board.counts[area], want) {
					t.Fatalf("counts[%q] = %v, want %v", area, board.counts[area], want)
				}
			}
		})
	}
}

func TestFraction(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		part  int
		whole int
		want  float64
	}{
		{"share", 1, 4, 0.25},
		{"whole", 3, 3, 1},
		{"empty whole", 5, 0, 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := fraction(testCase.part, testCase.whole); got != testCase.want {
				t.Fatalf("fraction() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func fixtureGrid(t *testing.T) grid {
	t.Helper()
	return newGrid([]string{"01 - Software Requirements", "05 - Software Testing"}, loadFixture(t, fixtureArticles()))
}

func TestGridShare(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		area string
		year int
		want float64
	}{
		{"year with the area", "01 - Software Requirements", 2018, 1},
		{"year without the area", "01 - Software Requirements", 2019, 0},
		{"year without classified articles", "01 - Software Requirements", 2020, 0},
		{"area outside the rows", "99 - Unlisted Area", 2018, 0},
	}
	board := fixtureGrid(t)
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := board.share(testCase.area, testCase.year); got != testCase.want {
				t.Fatalf("share() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestGridSums(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		from         int
		to           int
		wantArea     int
		wantWithArea int
	}{
		{"every year", 2018, 2020, 2, 4},
		{"one year", 2019, 2019, 0, 2},
		{"years outside the grid", 2030, 2031, 0, 0},
	}
	board := fixtureGrid(t)
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := board.sumOver("01 - Software Requirements", testCase.from, testCase.to); got != testCase.wantArea {
				t.Fatalf("sumOver() = %d, want %d", got, testCase.wantArea)
			}
			if got := board.sumWithArea(testCase.from, testCase.to); got != testCase.wantWithArea {
				t.Fatalf("sumWithArea() = %d, want %d", got, testCase.wantWithArea)
			}
		})
	}
}

func TestGridYearHeader(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		board grid
		first string
		want  []string
	}{
		{"fixture years", fixtureGrid(t), "ka", []string{"ka", "2018", "2019", "2020"}},
		{"no years", newGrid(nil, nil), "ka", []string{"ka"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := testCase.board.yearHeader(testCase.first); !slices.Equal(got, testCase.want) {
				t.Fatalf("yearHeader() = %v, want %v", got, testCase.want)
			}
		})
	}
}
