package generator

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"

	"PGCC009_CienciaDeDados-AprendizadoDeMaquina/estudo-dirigido-6_ensemble-learning/data_gen/internal/randutil"
)

type Generator struct {
	rng     *rand.Rand
	profile profile
}

func drugs() []string {
	return []string{
		"Alcohol", "Amphet", "Amyl", "Benzos", "Caff", "Cannabis", "Choc",
		"Coke", "Crack", "Ecstasy", "Heroin", "Ketamine", "Legalh", "LSD",
		"Meth", "Mushrooms", "Nicotine", "Semer", "VSA",
	}
}

func Header() []string {
	return slices.Concat([]string{
		"ID", "Age", "Gender", "Education", "Country", "Ethnicity",
		"Nscore", "Escore", "Oscore", "Ascore", "Cscore", "Impulsive", "SS",
	}, drugs())
}

func New(rng *rand.Rand) (*Generator, error) {
	parsed, err := parseProfile(profileJSON)
	if err != nil {
		return nil, err
	}
	return &Generator{rng: rng, profile: parsed}, nil
}

func (gen *Generator) Row(id int) []string {
	const (
		traitBound     = 3.5
		behaviourBound = 3.0
	)

	age := gen.pick(gen.profile.Age)
	gender := gen.profile.Gender[gen.rng.IntN(len(gen.profile.Gender))]
	education := gen.pick(gen.profile.Education)
	country := gen.pick(gen.profile.Country)
	ethnicity := gen.pick(gen.profile.Ethnicity)

	nscore := randutil.Norm(gen.rng, 0, 1, -traitBound, traitBound)
	escore := randutil.Norm(gen.rng, 0, 1, -traitBound, traitBound)
	oscore := randutil.Norm(gen.rng, 0, 1, -traitBound, traitBound)
	ascore := randutil.Norm(gen.rng, 0, 1, -traitBound, traitBound)
	cscore := randutil.Norm(gen.rng, 0, 1, -traitBound, traitBound)
	impulsive := randutil.Norm(gen.rng, 0, 1, -behaviourBound, behaviourBound)
	ss := randutil.Norm(gen.rng, 0, 1, -behaviourBound, behaviourBound)

	row := []string{
		strconv.Itoa(id),
		randutil.FormatUS(age),
		randutil.FormatUS(gender),
		randutil.FormatUS(education),
		randutil.FormatUS(country),
		randutil.FormatUS(ethnicity),
		randutil.FormatUS(nscore),
		randutil.FormatUS(escore),
		randutil.FormatUS(oscore),
		randutil.FormatUS(ascore),
		randutil.FormatUS(cscore),
		randutil.FormatUS(impulsive),
		randutil.FormatUS(ss),
	}

	for _, drug := range drugs() {
		level := randutil.Weighted(gen.rng, gen.profile.DrugLevels[drug])
		row = append(row, fmt.Sprintf("CL%d", level))
	}

	return row
}

func (gen *Generator) pick(cat category) float64 {
	return randutil.Discrete(gen.rng, cat.Values, cat.Weights)
}
