package audit

import "testing"

func TestLanguageGuesserIsNonEnglish(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want bool
	}{
		{"english", "This study maps the state of the art in software testing and its tools.", false},
		{"portuguese", "Uma revisao sobre os metodos para testes de software com foco nas praticas da industria.", true},
		{"german", "Die Methode ist mit der Software und den Anforderungen von Kunden eng verbunden.", true},
		{"few foreign words", "La vie en rose: the story of a developer and the code.", false},
		{"empty", "", false},
	}
	guesser := newLanguageGuesser()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := guesser.isNonEnglish(testCase.text); got != testCase.want {
				t.Fatalf("isNonEnglish() = %v, want %v", got, testCase.want)
			}
		})
	}
}
