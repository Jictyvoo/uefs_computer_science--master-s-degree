package triagem

import (
	"cmp"
	"fmt"
	"path/filepath"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/duplas"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/table"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/textkey"
)

func decisionHeader() []string {
	return []string{
		"dupla", "linha", "parsifal_id", "doi", "titulo", "status", "criterio", "justificativa",
		"status_original", "criterio_original",
	}
}

func pendingHeader() []string {
	return []string{"dupla", "linha", "parsifal_id", "doi", "titulo", "tipo", "detalhe"}
}

func acceptedHeader() []string {
	return []string{"doi", "titulo", "dupla"}
}

func Normalize(root string) ([]table.Output, error) {
	dir := sourceDir(root)
	screened := [][]string{decisionHeader()}
	pending := [][]string{pendingHeader()}
	for _, pair := range duplas.All() {
		decided, err := decisions(dir, pair)
		if err != nil {
			return nil, err
		}
		decidedRows := map[string]struct{}{}
		for _, entry := range decided {
			screened = append(screened, entry.cells)
			decidedRows[entry.cells[1]] = struct{}{}
		}
		open, err := pendencies(dir, pair, decidedRows)
		if err != nil {
			return nil, err
		}
		pending = append(pending, open...)
	}
	accepted, err := acceptedRows(dir)
	if err != nil {
		return nil, err
	}
	out := filepath.Join(root, Stage, "normalizado")
	return []table.Output{
		{Path: filepath.Join(out, "triagem.csv"), Rows: screened},
		{Path: filepath.Join(out, "pendencias.csv"), Rows: pending},
		{Path: filepath.Join(out, "aceitos.csv"), Rows: accepted},
	}, nil
}

func pendencies(dir string, pair duplas.Pair, decided map[string]struct{}) ([][]string, error) {
	var rows [][]string
	waiting, err := readOptional(filepath.Join(dir, pair.Slug+"_pendentes.csv"))
	if err != nil {
		return nil, fmt.Errorf("read pending: %w", err)
	}
	for _, record := range waiting.Records {
		if _, isDecided := decided[record["row"]]; isDecided {
			continue
		}
		rows = append(rows, []string{
			pair.Name,
			record["row"],
			"",
			textkey.DOI(record["doi"]),
			textkey.Spaces(record["title"]),
			"pendente",
			cmp.Or(record["motivo"], "sem decis\u00e3o registrada"),
		})
	}
	conflicts, err := readOptional(filepath.Join(dir, pair.Slug+"_conflitos.csv"))
	if err != nil {
		return nil, fmt.Errorf("read conflicts: %w", err)
	}
	for _, record := range conflicts.Records {
		rows = append(rows, []string{
			pair.Name,
			record["row"],
			record["parsifal_id"],
			"",
			textkey.Spaces(record["title"]),
			"conflito",
			"parsifal: " + record["parsifal_atual"] + "; planilha: " + record["planilha"],
		})
	}
	return rows, nil
}

func acceptedRows(dir string) ([][]string, error) {
	source, err := table.Read(filepath.Join(dir, "aceitos_consolidados.csv"))
	if err != nil {
		return nil, fmt.Errorf("read accepted list: %w", err)
	}
	if err = source.Require("title", "doi", "equipe"); err != nil {
		return nil, fmt.Errorf("check accepted list: %w", err)
	}
	rows := [][]string{acceptedHeader()}
	for position, record := range source.Records {
		pair, findErr := duplas.Find(record["equipe"])
		if findErr != nil {
			return nil, fmt.Errorf("accepted row %d: %w", position+1, findErr)
		}
		rows = append(rows, []string{textkey.DOI(record["doi"]), textkey.Spaces(record["title"]), pair.Name})
	}
	return rows, nil
}
