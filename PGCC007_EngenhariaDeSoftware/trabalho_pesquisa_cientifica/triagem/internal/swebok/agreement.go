package swebok

type Categorization struct {
	Principal int
	Secondary int
}

type Agreement struct {
	Compared      int
	SamePrincipal int
	WithinAreas   int
	Kappa         float64
}

func Agree(reference, candidate []Categorization) Agreement {
	var agreement Agreement
	referenceCounts := map[int]float64{}
	candidateCounts := map[int]float64{}
	for index := range min(len(reference), len(candidate)) {
		expected, got := reference[index], candidate[index]
		if expected.Principal == 0 || got.Principal == 0 {
			continue
		}
		agreement.Compared++
		referenceCounts[expected.Principal]++
		candidateCounts[got.Principal]++
		if got.Principal == expected.Principal {
			agreement.SamePrincipal++
		}
		if got.Principal == expected.Principal || got.Principal == expected.Secondary {
			agreement.WithinAreas++
		}
	}
	agreement.Kappa = kappa(agreement, referenceCounts, candidateCounts)
	return agreement
}

func kappa(agreement Agreement, referenceCounts, candidateCounts map[int]float64) float64 {
	if agreement.Compared == 0 {
		return 0
	}
	total := float64(agreement.Compared)
	var expected float64
	for area, count := range referenceCounts {
		expected += count * candidateCounts[area]
	}
	expected /= total * total
	if expected == 1 {
		return 1
	}
	return (float64(agreement.SamePrincipal)/total - expected) / (1 - expected)
}
