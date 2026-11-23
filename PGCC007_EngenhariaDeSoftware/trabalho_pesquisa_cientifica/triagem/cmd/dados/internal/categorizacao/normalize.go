package categorizacao

import (
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"strconv"
	"strings"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/duplas"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/table"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/swebok"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/textkey"
)

const (
	Stage      = "02-categorizacao-swebok"
	OutOfScope = "Fora do escopo da Engenharia de Software"
)

var ErrBadNumber = errors.New("value is not a whole number")

func sourceColumns() []string {
	return []string{
		"ID", "Dupla", "T\u00edtulo", "Ano", "Tipo de documento", "DOI", "URL", "KA principal", "KA secund\u00e1ria",
		"Situa\u00e7\u00e3o", "Coment\u00e1rio da dupla", "2\u00aa classifica\u00e7\u00e3o (outra dupla)",
		"2\u00aa classifica\u00e7\u00e3o bate?",
	}
}

func normalizedHeader() []string {
	return []string{
		"id", "dupla_numero", "dupla", "titulo", "ano", "tipo_documento", "doi", "url", "ka_principal",
		"ka_secundaria", "situacao", "comentario", "segunda_dupla", "segunda_ka", "segunda_bate",
	}
}

func Normalize(root string) ([]table.Output, error) {
	catalog, err := swebok.Load()
	if err != nil {
		return nil, fmt.Errorf("load catalog: %w", err)
	}
	source, err := table.Read(filepath.Join(root, Stage, "fontes", "consolidado.csv"))
	if err != nil {
		return nil, fmt.Errorf("read consolidated table: %w", err)
	}
	if err = source.Require(sourceColumns()...); err != nil {
		return nil, fmt.Errorf("check consolidated table: %w", err)
	}
	rows := [][]string{normalizedHeader()}
	for _, record := range source.Records {
		row, rowErr := articleRow(catalog, record)
		if rowErr != nil {
			return nil, rowErr
		}
		rows = append(rows, row)
	}
	path := filepath.Join(root, Stage, "normalizado", "categorizacao.csv")
	return []table.Output{{Path: path, Rows: rows}}, nil
}

func wholeNumber(text string) (string, error) {
	const bitSize = 64
	cleaned := strings.TrimSpace(text)
	if cleaned == "" {
		return "", nil
	}
	value, err := strconv.ParseFloat(cleaned, bitSize)
	if err != nil || value != math.Trunc(value) {
		return "", ErrBadNumber
	}
	return strconv.FormatFloat(value, 'f', 0, bitSize), nil
}

func areaLabel(catalog swebok.Catalog, text string) (string, error) {
	cleaned := strings.TrimSpace(text)
	if cleaned == "" || cleaned == OutOfScope {
		return cleaned, nil
	}
	area, err := catalog.Lookup(cleaned)
	if err != nil {
		return "", fmt.Errorf("look up area: %w", err)
	}
	return area.Label(), nil
}

type pairRef struct {
	number string
	name   string
}

func pairColumns(text string) (pairRef, error) {
	cleaned := strings.TrimSpace(text)
	if cleaned == "" || strings.HasPrefix(cleaned, "Nenhuma") {
		return pairRef{}, nil
	}
	pair, err := duplas.Find(cleaned)
	if err != nil {
		return pairRef{}, fmt.Errorf("find pair: %w", err)
	}
	return pairRef{number: strconv.Itoa(pair.Number), name: pair.Name}, nil
}

type opinion struct {
	pair string
	area string
}

func secondOpinion(catalog swebok.Catalog, text string) (opinion, error) {
	cleaned := strings.TrimSpace(text)
	if cleaned == "" {
		return opinion{}, nil
	}
	label, areaText, _ := strings.Cut(cleaned, ": ")
	ref, err := pairColumns(label)
	if err != nil {
		return opinion{}, err
	}
	area, err := areaLabel(catalog, areaText)
	if err != nil {
		return opinion{}, err
	}
	return opinion{pair: ref.name, area: area}, nil
}

func articleRow(catalog swebok.Catalog, record table.Record) ([]string, error) {
	id, err := wholeNumber(record["ID"])
	if err != nil {
		return nil, fmt.Errorf("article id: %w", err)
	}
	year, err := wholeNumber(record["Ano"])
	if err != nil {
		return nil, fmt.Errorf("article %s year: %w", id, err)
	}
	ref, err := pairColumns(record["Dupla"])
	if err != nil {
		return nil, fmt.Errorf("article %s: %w", id, err)
	}
	principal, err := areaLabel(catalog, record["KA principal"])
	if err != nil {
		return nil, fmt.Errorf("article %s principal: %w", id, err)
	}
	secondary, err := areaLabel(catalog, record["KA secund\u00e1ria"])
	if err != nil {
		return nil, fmt.Errorf("article %s secondary: %w", id, err)
	}
	other, err := secondOpinion(catalog, record["2\u00aa classifica\u00e7\u00e3o (outra dupla)"])
	if err != nil {
		return nil, fmt.Errorf("article %s second opinion: %w", id, err)
	}
	return []string{
		id, ref.number, ref.name,
		textkey.Spaces(record["T\u00edtulo"]), year,
		record["Tipo de documento"],
		textkey.DOI(record["DOI"]),
		record["URL"],
		principal, secondary,
		record["Situa\u00e7\u00e3o"],
		record["Coment\u00e1rio da dupla"],
		other.pair, other.area,
		record["2\u00aa classifica\u00e7\u00e3o bate?"],
	}, nil
}
