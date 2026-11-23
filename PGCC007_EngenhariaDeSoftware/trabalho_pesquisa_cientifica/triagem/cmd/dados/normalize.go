package main

import (
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/busca"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/categorizacao"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/kit"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/triagem"
)

func normalizeCommand() kit.Command {
	return stageCommand(
		"normalizar",
		"write the normalized tables of every stage from its sources",
		busca.Normalize,
		triagem.Normalize,
		categorizacao.Normalize,
	)
}
