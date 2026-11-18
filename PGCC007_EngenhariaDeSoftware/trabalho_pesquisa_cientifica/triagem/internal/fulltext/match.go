package fulltext

import (
	"strings"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/textkey"
)

func MentionsTitle(text, title string) bool {
	const (
		headLength   = 5000
		minWordRunes = 4
		minShare     = 0.6
	)
	head := textkey.Words(strings.ReplaceAll(text[:min(len(text), headLength)], "-\n", ""))
	present := map[string]bool{}
	for _, word := range strings.Fields(head) {
		present[word] = true
	}
	total, found := 0, 0
	for _, word := range strings.Fields(textkey.Words(title)) {
		if len([]rune(word)) < minWordRunes {
			continue
		}
		total++
		if present[word] {
			found++
		}
	}
	return total == 0 || float64(found) >= minShare*float64(total)
}
