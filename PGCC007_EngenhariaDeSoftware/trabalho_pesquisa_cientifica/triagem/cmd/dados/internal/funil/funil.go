package funil

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strconv"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/busca"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/categorizacao"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/duplas"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/table"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/triagem"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/textkey"
)

func Analyze(root string) ([]table.Output, error) {
	search, err := readStage(root, busca.Stage, "busca.csv", "base", "doi", "titulo")
	if err != nil {
		return nil, err
	}
	screened, err := readStage(root, triagem.Stage, "triagem.csv", "dupla", "status")
	if err != nil {
		return nil, err
	}
	accepted, err := readStage(root, triagem.Stage, "aceitos.csv", "dupla")
	if err != nil {
		return nil, err
	}
	categorized, err := readStage(root, categorizacao.Stage, "categorizacao.csv", "ka_principal")
	if err != nil {
		return nil, err
	}
	rows := [][]string{{"etapa", "descricao", "quantidade"}}
	rows = append(rows, searchRows(search.Records)...)
	screenedRows, err := screeningRows(screened.Records, accepted.Records)
	if err != nil {
		return nil, err
	}
	rows = append(rows, screenedRows...)
	rows = append(rows, categorizationRows(categorized.Records)...)
	path := filepath.Join(root, categorizacao.Stage, "analises", "funil.csv")
	return []table.Output{{Path: path, Rows: rows}}, nil
}

func readStage(root, stage, name string, columns ...string) (table.Table, error) {
	source, err := table.Read(filepath.Join(root, stage, "normalizado", name))
	if err != nil {
		return table.Table{}, fmt.Errorf("read %s: %w", stage, err)
	}
	if err = source.Require(columns...); err != nil {
		return table.Table{}, fmt.Errorf("check %s: %w", stage, err)
	}
	return source, nil
}

func funnelRow(stage, description string, quantity int) []string {
	return []string{stage, description, strconv.Itoa(quantity)}
}

func searchRows(records []table.Record) [][]string {
	perBase := map[string]int{}
	dois, titles := map[string]struct{}{}, map[string]struct{}{}
	for _, record := range records {
		perBase[record["base"]]++
		if doi := textkey.DOI(record["doi"]); doi != "" {
			dois[doi] = struct{}{}
		}
		if title := textkey.Compact(record["titulo"]); title != "" {
			titles[title] = struct{}{}
		}
	}
	rows := [][]string{}
	for _, base := range slices.Sorted(maps.Keys(perBase)) {
		rows = append(rows, funnelRow("busca", "Entradas em "+base, perBase[base]))
	}
	return append(rows,
		funnelRow("busca", "Entradas nas quatro bases", len(records)),
		funnelRow("busca", "DOIs \u00fanicos", len(dois)),
		funnelRow("busca", "T\u00edtulos \u00fanicos", len(titles)),
	)
}

func screeningRows(screened, accepted []table.Record) ([][]string, error) {
	perPair := map[int]int{}
	approved := 0
	for _, record := range screened {
		pair, err := duplas.Find(record["dupla"])
		if err != nil {
			return nil, fmt.Errorf("find pair: %w", err)
		}
		perPair[pair.Number]++
		if record["status"] == "Accepted" {
			approved++
		}
	}
	rows := [][]string{}
	for _, pair := range duplas.All() {
		rows = append(rows, funnelRow("triagem", "Linhas triadas pela dupla "+pair.Name, perPair[pair.Number]))
	}
	return append(rows,
		funnelRow("triagem", "Linhas triadas pelas sete duplas", len(screened)),
		funnelRow("triagem", "Aceitos na triagem", approved),
		funnelRow("triagem", "Aceitos na lista consolidada", len(accepted)),
	), nil
}

func categorizationRows(records []table.Record) [][]string {
	with := 0
	for _, record := range records {
		if record["ka_principal"] != "" {
			with++
		}
	}
	return [][]string{
		funnelRow("categorizacao", "Artigos categorizados", len(records)),
		funnelRow("categorizacao", "Com KA principal", with),
	}
}
