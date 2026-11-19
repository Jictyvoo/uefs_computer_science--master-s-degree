package swebok

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/textkey"
)

var (
	ErrUnknownKA      = errors.New("unknown swebok knowledge area")
	ErrInvalidCatalog = errors.New("invalid swebok catalog")
)

//go:embed catalog.json
var catalogSource []byte

type Signal struct {
	Pattern string  `json:"pattern"`
	Weight  float64 `json:"weight"`
	matcher *regexp.Regexp
}

type KA struct {
	Number  int      `json:"number"`
	Name    string   `json:"name"`
	Scope   string   `json:"scope"`
	Topics  []string `json:"topics"`
	Signals []Signal `json:"signals"`
}

func (ka KA) Label() string {
	return fmt.Sprintf("%02d - %s", ka.Number, ka.Name)
}

type Catalog struct {
	areas []KA
}

func Load() (Catalog, error) {
	return parseCatalog(catalogSource)
}

func parseCatalog(source []byte) (Catalog, error) {
	var areas []KA
	if err := json.Unmarshal(source, &areas); err != nil {
		return Catalog{}, fmt.Errorf("decode catalog: %w", err)
	}
	if len(areas) == 0 {
		return Catalog{}, fmt.Errorf("%w: no knowledge areas", ErrInvalidCatalog)
	}
	for position := range areas {
		if areas[position].Number != position+1 || areas[position].Name == "" {
			return Catalog{}, fmt.Errorf("%w: areas must be numbered in order", ErrInvalidCatalog)
		}
		for index, signal := range areas[position].Signals {
			matcher, err := regexp.Compile("(?i)" + signal.Pattern)
			if err != nil {
				return Catalog{}, fmt.Errorf("compile signal: %w", errors.Join(ErrInvalidCatalog, err))
			}
			areas[position].Signals[index].matcher = matcher
		}
	}
	return Catalog{areas: areas}, nil
}

func (catalog Catalog) Areas() []KA {
	return catalog.areas
}

func (catalog Catalog) Lookup(reference string) (KA, error) {
	cleaned := strings.TrimSpace(reference)
	number, name, hasSeparator := strings.Cut(cleaned, " - ")
	for _, area := range catalog.areas {
		isNumber := isSameNumber(number, area.Number)
		if hasSeparator && isNumber && textkey.Equal(name, area.Name) {
			return area, nil
		}
		if !hasSeparator && (isNumber || textkey.Equal(cleaned, area.Name)) {
			return area, nil
		}
	}
	return KA{}, ErrUnknownKA
}

func isSameNumber(text string, number int) bool {
	parsed, err := strconv.Atoi(strings.TrimSpace(text))
	return err == nil && parsed == number
}
