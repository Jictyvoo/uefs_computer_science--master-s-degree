package table

import "testing"

func TestFloat(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		input float64
		want  string
	}{
		{"zero", 0, "0"},
		{"whole", 3, "3"},
		{"ten significant digits", 1.0 / 3.0, "0.3333333333"},
		{"small keeps digits", 0.00014346134, "0.00014346134"},
		{"negative", -5.711099449123, "-5.711099449"},
		{"float noise", 0.23809523809523808, "0.2380952381"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := Float(testCase.input); got != testCase.want {
				t.Fatalf("Float(%v) = %q, want %q", testCase.input, got, testCase.want)
			}
		})
	}
}

func TestRatio(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		part  int
		whole int
		want  string
	}{
		{"share", 1, 4, "0.25"},
		{"full", 5, 5, "1"},
		{"empty whole", 3, 0, "0"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := Ratio(testCase.part, testCase.whole); got != testCase.want {
				t.Fatalf("Ratio(%d, %d) = %q, want %q", testCase.part, testCase.whole, got, testCase.want)
			}
		})
	}
}
