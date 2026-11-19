package swebok

import "testing"

func TestAgree(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		reference []Categorization
		candidate []Categorization
		want      Agreement
	}{
		{
			name:      "perfect agreement",
			reference: []Categorization{{Principal: 1}, {Principal: 2}},
			candidate: []Categorization{{Principal: 1}, {Principal: 2}},
			want:      Agreement{Compared: 2, SamePrincipal: 2, WithinAreas: 2, Kappa: 1},
		},
		{
			name:      "secondary counts as within",
			reference: []Categorization{{Principal: 1, Secondary: 2}, {Principal: 2}},
			candidate: []Categorization{{Principal: 2}, {Principal: 2}},
			want:      Agreement{Compared: 2, SamePrincipal: 1, WithinAreas: 2, Kappa: 0},
		},
		{
			name:      "skips uncategorized and extra rows",
			reference: []Categorization{{Principal: 0}, {Principal: 3}, {Principal: 4}},
			candidate: []Categorization{{Principal: 5}, {Principal: 3}},
			want:      Agreement{Compared: 1, SamePrincipal: 1, WithinAreas: 1, Kappa: 1},
		},
		{
			name:      "nothing to compare",
			reference: []Categorization{{Principal: 1}},
			candidate: []Categorization{{}},
			want:      Agreement{},
		},
		{
			name:      "chance level disagreement",
			reference: []Categorization{{Principal: 1}, {Principal: 2}},
			candidate: []Categorization{{Principal: 2}, {Principal: 1}},
			want:      Agreement{Compared: 2, Kappa: -1},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := Agree(testCase.reference, testCase.candidate)
			if got != testCase.want {
				t.Fatalf("Agree() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
