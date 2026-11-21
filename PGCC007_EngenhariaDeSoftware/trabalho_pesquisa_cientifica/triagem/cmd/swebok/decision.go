package main

import (
	"strings"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/swebok"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/textkey"
)

const (
	decisionApproved = "aprovado"
	decisionRejected = "rejeitado"
	decisionPending  = "pendente"
)

type opinion struct {
	area        swebok.Categorization
	observation string
}

func (current opinion) isOutsideSE() bool {
	return current.observation == observationOutsideSE
}

type decision struct {
	status string
	reason string
	area   swebok.Categorization
}

func decide(first, second opinion, status pdfStatus) decision {
	switch {
	case first.isOutsideSE() && second.isOutsideSE():
		return decision{
			status: decisionRejected,
			reason: "revisores concordam que n\u00e3o \u00e9 da engenharia de software",
		}
	case first.area.Principal == 0 || first.area.Principal != second.area.Principal:
		return decision{status: decisionPending, reason: "revisores divergem na KA principal"}
	case status != pdfFound:
		return decision{
			status: decisionPending, reason: "revisores concordam, mas sem o artigo completo",
		}
	}
	area := swebok.Categorization{Principal: first.area.Principal}
	if first.area.Secondary == second.area.Secondary {
		area.Secondary = first.area.Secondary
	}
	return decision{
		status: decisionApproved, reason: "revisores concordam com o artigo completo", area: area,
	}
}

type parties struct {
	own     string
	partner string
}

func compareWithPartner(names parties, own decision, partner swebok.Categorization) string {
	switch {
	case own.status == decisionPending:
		return names.own + " pendente"
	case own.status == decisionRejected && partner.Principal == 0:
		return "ambos rejeitam"
	case own.status == decisionRejected:
		return "s\u00f3 " + names.own + " rejeita"
	case partner.Principal == 0:
		return "s\u00f3 " + names.partner + " rejeita"
	case partner.Principal == own.area.Principal:
		return "mesma KA principal"
	}
	return "KA principal diferente"
}

func columnName(name string) string {
	return strings.Map(func(char rune) rune {
		if char == '_' || (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') {
			return char
		}
		return '_'
	}, textkey.Fold(name))
}
