package audit

import (
	"strings"
	"unicode"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/textkey"
)

type languageGuesser struct {
	english map[string]bool
	foreign map[string]bool
}

func newLanguageGuesser() languageGuesser {
	toSet := func(words string) map[string]bool {
		set := make(map[string]bool)
		for _, word := range strings.Fields(words) {
			set[word] = true
		}
		return set
	}
	return languageGuesser{
		english: toSet("the and of to in is for with this that are on we an by as from which these"),
		foreign: toSet("da do dos das que para com uma um os nao sao el la los las del con una por " +
			"der die das und ist mit von zu ein eine nicht den dem les des une est pour avec dans du"),
	}
}

func (guesser languageGuesser) isNonEnglish(text string) bool {
	words := strings.FieldsFunc(textkey.Fold(text), func(char rune) bool { return !unicode.IsLetter(char) })
	englishHits, foreignHits := 0, 0
	for _, word := range words {
		switch {
		case guesser.english[word]:
			englishHits++
		case guesser.foreign[word]:
			foreignHits++
		}
	}
	const minForeignHits = 3
	return foreignHits >= minForeignHits && foreignHits > englishHits
}
