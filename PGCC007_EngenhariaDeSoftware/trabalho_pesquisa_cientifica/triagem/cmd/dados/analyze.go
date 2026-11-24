package main

import (
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/busca"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/categorizacao"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/funil"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/kit"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/triagem"
)

func analyzeCommand() kit.Command {
	return stageCommand(
		"analisar",
		"write the analysis tables of every stage from its normalized data",
		busca.Analyze,
		triagem.Analyze,
		categorizacao.Analyze,
		funil.Analyze,
	)
}
