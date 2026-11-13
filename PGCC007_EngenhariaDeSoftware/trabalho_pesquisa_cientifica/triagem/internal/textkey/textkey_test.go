package textkey

import "testing"

func TestFold(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		input string
		want  string
	}{
		{"lower case", "Mapping STUDY", "mapping study"},
		{"accents removed", "Revisão Sistemática de Educação", "revisao sistematica de educacao"},
		{"upper case accents", "NÃO É ESTUDO", "nao e estudo"},
		{"combining marks", "João", "joao"},
		{"every vowel group", "àèìòù ñýÿå", "aeiou nyya"},
		{"spaces collapsed", "  multiple \t spaces\n here ", "multiple spaces here"},
		{"punctuation kept", "Non-English: paper!", "non-english: paper!"},
		{"empty", "   ", ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := Fold(testCase.input); got != testCase.want {
				t.Fatalf("Fold(%q) = %q, want %q", testCase.input, got, testCase.want)
			}
		})
	}
}

func TestEqual(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		left, right string
		want        bool
	}{
		{"same text", "accepted", "accepted", true},
		{"case and spaces", " Accepted ", "ACCEPTED", true},
		{"accents", "Não", "nao", true},
		{"different words", "accepted", "rejected", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := Equal(testCase.left, testCase.right); got != testCase.want {
				t.Fatalf("Equal(%q, %q) = %v, want %v", testCase.left, testCase.right, got, testCase.want)
			}
		})
	}
}

func TestWords(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		input string
		want  string
	}{
		{"punctuation split", "(Automated) Literature-Analysis: Threats!", "automated literature analysis threats"},
		{"accents removed", "Revisão Sistemática 2", "revisao sistematica 2"},
		{"only punctuation", "--!", ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := Words(testCase.input); got != testCase.want {
				t.Fatalf("Words(%q) = %q, want %q", testCase.input, got, testCase.want)
			}
		})
	}
}

func TestCompact(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		input string
		want  string
	}{
		{"punctuation and case", "(Automated) Literature-Analysis: Threats!", "automatedliteratureanalysisthreats"},
		{"accents removed", "Revisão Sistemática 2", "revisaosistematica2"},
		{"empty", "", ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := Compact(testCase.input); got != testCase.want {
				t.Fatalf("Compact(%q) = %q, want %q", testCase.input, got, testCase.want)
			}
		})
	}
}

func TestDOI(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		input string
		want  string
	}{
		{"already clean", "10.1007/s11219-015-9301-7", "10.1007/s11219-015-9301-7"},
		{"upper case", "10.1109/COMPSAC61105.2024.00096", "10.1109/compsac61105.2024.00096"},
		{"https prefix", "https://doi.org/10.1145/3350768.3352571", "10.1145/3350768.3352571"},
		{"http prefix", "http://doi.org/10.1/a", "10.1/a"},
		{"https dx prefix", "https://dx.doi.org/10.1/b", "10.1/b"},
		{"dx prefix", "http://dx.doi.org/10.1/ABC", "10.1/abc"},
		{"doi label", " DOI:10.1/x ", "10.1/x"},
		{"doi label with space", "doi: 10.1/y", "10.1/y"},
		{"empty", "  ", ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := DOI(testCase.input); got != testCase.want {
				t.Fatalf("DOI(%q) = %q, want %q", testCase.input, got, testCase.want)
			}
		})
	}
}

func TestSpaces(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		input string
		want  string
	}{
		{"collapsed", "  A   Study\n of\tTests ", "A Study of Tests"},
		{"case and accents kept", "Revisão", "Revisão"},
		{"empty", " ", ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := Spaces(testCase.input); got != testCase.want {
				t.Fatalf("Spaces(%q) = %q, want %q", testCase.input, got, testCase.want)
			}
		})
	}
}
