package concordance

import (
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/textkey"
)

type Pairing struct {
	Record           screening.Record
	Partner          screening.Article
	PartnerStatus    screening.Status
	PartnerCriterion screening.CriterionCode
	IsStatusAgreed   bool
	IsFullyAgreed    bool
}

type Agreement struct {
	Pairings  []Pairing
	Unmatched []screening.Record
	Kappa     float64
}

func (agreement Agreement) StatusAgreements() int {
	total := 0
	for _, pairing := range agreement.Pairings {
		if pairing.IsStatusAgreed {
			total++
		}
	}
	return total
}

func Compare(records []screening.Record, partner []screening.Article, criteria screening.Criteria) Agreement {
	byKey := make(map[string]screening.Article, len(partner))
	for _, article := range partner {
		if _, err := screening.ParseStatus(article.Status); err != nil {
			continue
		}
		byKey[matchKey(article.DOI, article.Title)] = article
	}

	agreement := Agreement{Pairings: []Pairing{}, Unmatched: []screening.Record{}}
	for _, record := range records {
		ours := record.Individual()
		article, isFound := byKey[matchKey(record.DOI, record.Title)]
		if ours.IsEmpty() || !isFound {
			agreement.Unmatched = append(agreement.Unmatched, record)
			continue
		}
		status, _ := screening.ParseStatus(article.Status)
		var code screening.CriterionCode
		criterion, err := criteria.ExclusionByLabel(article.ExclusionCriterion)
		if err == nil && status == screening.StatusRejected {
			code = criterion.Code
		}
		isStatusAgreed := status == ours.Status
		agreement.Pairings = append(agreement.Pairings, Pairing{
			Record:           record,
			Partner:          article,
			PartnerStatus:    status,
			PartnerCriterion: code,
			IsStatusAgreed:   isStatusAgreed,
			IsFullyAgreed:    isStatusAgreed && textkey.Equal(string(code), string(ours.Criterion)),
		})
	}
	agreement.Kappa = cohenKappa(agreement.Pairings)
	return agreement
}

func matchKey(doi, title string) string {
	if key := textkey.DOI(doi); key != "" {
		return "doi:" + key
	}
	return "title:" + textkey.Fold(title)
}

func cohenKappa(pairings []Pairing) float64 {
	if len(pairings) == 0 {
		return 0
	}
	var agreed, oursAccepted, theirsAccepted float64
	for _, pairing := range pairings {
		if pairing.IsStatusAgreed {
			agreed++
		}
		if pairing.Record.Individual().Status == screening.StatusAccepted {
			oursAccepted++
		}
		if pairing.PartnerStatus == screening.StatusAccepted {
			theirsAccepted++
		}
	}
	total := float64(len(pairings))
	observed := agreed / total
	expected := (oursAccepted*theirsAccepted + (total-oursAccepted)*(total-theirsAccepted)) / (total * total)
	if expected == 1 {
		return 1
	}
	return (observed - expected) / (1 - expected)
}
