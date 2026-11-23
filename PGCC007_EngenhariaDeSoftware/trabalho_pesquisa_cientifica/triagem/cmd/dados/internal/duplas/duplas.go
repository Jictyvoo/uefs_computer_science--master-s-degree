package duplas

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

var ErrUnknownPair = errors.New("unknown pair")

type Pair struct {
	Number  int
	Slug    string
	Name    string
	Aliases []string
}

func (pair Pair) Prefix() string {
	return fmt.Sprintf("%02d", pair.Number)
}

func All() []Pair {
	pairs := []Pair{
		{Slug: "01_elienaide_diones", Name: "Elienaide e Diones", Aliases: []string{
			"01 - Elienaide e Diones", "Diones_Elienaide", "Dione",
		}},
		{Slug: "02_aide_matheus_thiago", Name: "Aid\u00ea, Matheus e Thiago", Aliases: []string{
			"02 - Aid\u00ea, Matheus e Thiago",
		}},
		{Slug: "03_giovanna_michelle", Name: "Giovanna e Michelle", Aliases: []string{
			"03 - Giovanna e Michelle", "Giovanna_Michelle", "Giovanna & Michelle",
		}},
		{Slug: "04_douglas_thiago", Name: "Douglas e Thiago", Aliases: []string{
			"04 - Douglas e Tiago", "Douglas e Tiago", "Thiago_Douglas", "Thiago & Douglas",
		}},
		{Slug: "05_daniel_joao", Name: "Daniel e Jo\u00e3o", Aliases: []string{
			"05 - Daniel e Jo\u00e3o",
		}},
		{Slug: "06_eliseu_jeanderson", Name: "Eliseu e Jeanderson", Aliases: []string{
			"06 - Eliseu e Jeanderson", "Jeanderson_Eliseu",
		}},
		{Slug: "07_jaime_lucas", Name: "Jaime e Lucas", Aliases: []string{
			"07 - Jaime e Lucas", "Equipe_Desconhecida1",
		}},
	}
	for position := range pairs {
		pairs[position].Number = position + 1
	}
	return pairs
}

func Find(alias string) (Pair, error) {
	cleaned := strings.TrimSpace(alias)
	for _, pair := range All() {
		if cleaned == pair.Name || cleaned == pair.Slug || slices.Contains(pair.Aliases, cleaned) {
			return pair, nil
		}
	}
	return Pair{}, ErrUnknownPair
}
