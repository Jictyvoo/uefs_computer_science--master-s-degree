package duplas

import (
	"errors"
	"testing"
)

func TestFind(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		alias   string
		want    int
		wantErr error
	}{
		{"official name", "Elienaide e Diones", 1, nil},
		{"numbered label", "02 - Aid\u00ea, Matheus e Thiago", 2, nil},
		{"sheet name", "Giovanna_Michelle", 3, nil},
		{"ampersand form", "Thiago & Douglas", 4, nil},
		{"misspelled partner", "04 - Douglas e Tiago", 4, nil},
		{"slug", "05_daniel_joao", 5, nil},
		{"reversed sheet name", "Jeanderson_Eliseu", 6, nil},
		{"unnamed team sheet", "Equipe_Desconhecida1", 7, nil},
		{"surrounding space", "  Jaime e Lucas ", 7, nil},
		{"no pair", "Nenhuma (ID sem dupla)", 0, ErrUnknownPair},
		{"empty", "", 0, ErrUnknownPair},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := Find(testCase.alias)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Find() err = %v, want %v", err, testCase.wantErr)
			}
			if got.Number != testCase.want {
				t.Fatalf("Find() number = %d, want %d", got.Number, testCase.want)
			}
		})
	}
}

func TestAll(t *testing.T) {
	t.Parallel()

	pairs := All()
	if len(pairs) != 7 {
		t.Fatalf("All() = %d pairs, want 7", len(pairs))
	}
	for position, pair := range pairs {
		if pair.Number != position+1 || pair.Slug[:2] != pair.Prefix() {
			t.Fatalf("pair %d = %+v", position, pair)
		}
	}
}
