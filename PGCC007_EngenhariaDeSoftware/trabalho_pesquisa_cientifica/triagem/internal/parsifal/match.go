package parsifal

import "PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/textkey"

type Target struct {
	Decision   Decision
	Candidates []Study
}

func Match(decisions []Decision, studies []Study) []Target {
	byID := make(map[ArticleID]Study, len(studies))
	byTitle := make(map[string][]Study, len(studies))
	for _, study := range studies {
		byID[study.ID] = study
		byTitle[fold(study.Title)] = append(byTitle[fold(study.Title)], study)
	}
	targets := make([]Target, 0, len(decisions))
	for _, decision := range decisions {
		target := Target{Decision: decision}
		if decision.ArticleID == "" {
			target.Candidates = preferOriginals(byTitle[fold(decision.Title)], decision.Status)
		} else if study, isFound := byID[decision.ArticleID]; isFound {
			target.Candidates = []Study{study}
		}
		targets = append(targets, target)
	}
	return targets
}

func preferOriginals(candidates []Study, status Status) []Study {
	if len(candidates) < 2 || status == StatusDuplicated {
		return candidates
	}
	var originals []Study
	for _, study := range candidates {
		if study.Status != StatusDuplicated {
			originals = append(originals, study)
		}
	}
	if len(originals) == 0 {
		return candidates
	}
	return originals
}

func sameDOI(left, right string) bool {
	return textkey.DOI(left) == textkey.DOI(right)
}
