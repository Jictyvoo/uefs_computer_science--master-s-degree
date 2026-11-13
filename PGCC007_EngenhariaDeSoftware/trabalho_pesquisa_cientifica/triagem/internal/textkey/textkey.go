package textkey

import (
	"strings"
	"unicode"
)

func Fold(raw string) string {
	return strings.Join(strings.Fields(strings.Map(foldRune, raw)), " ")
}

func Equal(left, right string) bool {
	return Fold(left) == Fold(right)
}

func Words(raw string) string {
	return strings.Join(strings.FieldsFunc(Fold(raw), isSeparator), " ")
}

func Compact(raw string) string {
	return strings.Join(strings.FieldsFunc(Fold(raw), isSeparator), "")
}

func DOI(raw string) string {
	value := Fold(raw)
	for _, prefix := range []string{
		"https://doi.org/", "http://doi.org/", "https://dx.doi.org/", "http://dx.doi.org/", "doi:",
	} {
		value = strings.TrimPrefix(value, prefix)
	}
	return strings.TrimSpace(value)
}

func Spaces(raw string) string {
	return strings.Join(strings.Fields(raw), " ")
}

func isSeparator(char rune) bool {
	return !unicode.IsLetter(char) && !unicode.IsDigit(char)
}

func foldRune(char rune) rune {
	if unicode.Is(unicode.Mn, char) {
		return -1
	}
	lower := unicode.ToLower(char)
	switch lower {
	case 'à', 'á', 'â', 'ã', 'ä', 'å':
		return 'a'
	case 'ç':
		return 'c'
	case 'è', 'é', 'ê', 'ë':
		return 'e'
	case 'ì', 'í', 'î', 'ï':
		return 'i'
	case 'ñ':
		return 'n'
	case 'ò', 'ó', 'ô', 'õ', 'ö':
		return 'o'
	case 'ù', 'ú', 'û', 'ü':
		return 'u'
	case 'ý', 'ÿ':
		return 'y'
	}
	return lower
}
