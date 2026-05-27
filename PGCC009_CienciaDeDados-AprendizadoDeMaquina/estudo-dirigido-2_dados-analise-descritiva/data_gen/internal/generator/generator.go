package generator

import (
	"fmt"
	"math"
	"math/rand/v2"
	"sort"
	"strconv"
	"strings"

	"PGCC009_CienciaDeDados-AprendizadoDeMaquina/estudo-dirigido-2_dados-analise-descritiva/data_gen/internal/randutil"
	"PGCC009_CienciaDeDados-AprendizadoDeMaquina/estudo-dirigido-2_dados-analise-descritiva/data_gen/internal/spdata"
)

func Header() []string {
	return []string{
		"id", "valor_total", "area_util", "quartos", "vagas",
		"valor_condominio", "suites", "banheiros", "piscina", "academia",
		"quadra", "link", "bairro", "qtd_dados_bairro", "media_idh",
		"expectativa_vida", "renda_percapita", "estacao_prox", "linha_prox",
		"dist", "lat", "lon",
	}
}

type Generator struct {
	rng     *rand.Rand
	profile profile
	network map[string][]string
	lines   []string
	bairros []string
}

func New(rng *rand.Rand) (*Generator, error) {
	parsed, err := parseProfile(profileJSON)
	if err != nil {
		return nil, err
	}
	network := spdata.MetroNetwork()
	lines := make([]string, 0, len(network))
	for line := range network {
		lines = append(lines, line)
	}
	sort.Strings(lines)
	return &Generator{rng: rng, profile: parsed, network: network, lines: lines, bairros: spdata.Bairros()}, nil
}

func (gen *Generator) Row(id int) []string {
	spec := gen.profile
	quartos := randutil.Weighted(gen.rng, spec.BedroomWeights) + 1

	areaCenter := math.Log(float64(quartos)*spec.Area.PerBedroom + spec.Area.Base)
	area := int(randutil.LogNormal(gen.rng, areaCenter, spec.Area.Scale, spec.Area.Min, spec.Area.Max))

	maxSuites := min(quartos, spec.MaxSuites)
	suites := randutil.Weighted(gen.rng, spec.SuiteWeights[:maxSuites+1])

	banheiros := randutil.Weighted(gen.rng, spec.BathroomWeights) + 1

	vagas := randutil.Weighted(gen.rng, spec.ParkingWeights)

	condo := int(gen.logNormal(spec.Condo))

	piscina, academia, quadra := gen.amenities()

	pricePerSqMeter := gen.logNormal(spec.PricePerSqMeter)
	valorTotal := max(int(pricePerSqMeter*float64(area)), spec.MinTotalPrice)

	bairro := gen.bairros[gen.rng.IntN(len(gen.bairros))]
	qtdDados := spec.DistrictSamples.Min + gen.rng.IntN(spec.DistrictSamples.Span)

	idh := gen.hdi(pricePerSqMeter)
	vida := randutil.Norm(
		gen.rng,
		spec.LifeExpectancy.Center,
		spec.LifeExpectancy.Scale,
		spec.LifeExpectancy.Min,
		spec.LifeExpectancy.Max,
	)
	renda := gen.logNormal(spec.Income)

	linha, estacao := gen.metroStop()
	dist := gen.logNormal(spec.StationDistance)

	lat := spec.Latitude.Origin - gen.rng.Float64()*spec.Latitude.Span
	lon := spec.Longitude.Origin - gen.rng.Float64()*spec.Longitude.Span

	bairroSlug := strings.ToLower(strings.ReplaceAll(bairro, " ", "-"))
	link := fmt.Sprintf(
		"https://www.vivareal.com.br/imovel/apartamento-%d-quartos-%s-sao-paulo-%dm2-venda-RS%d-id-%d/",
		quartos,
		bairroSlug,
		area,
		valorTotal,
		id,
	)

	return []string{
		strconv.Itoa(id),
		strconv.Itoa(valorTotal),
		strconv.Itoa(area),
		strconv.Itoa(quartos),
		strconv.Itoa(vagas),
		strconv.Itoa(condo),
		strconv.Itoa(suites),
		strconv.Itoa(banheiros),
		strconv.Itoa(piscina),
		strconv.Itoa(academia),
		strconv.Itoa(quadra),
		link,
		bairro,
		strconv.Itoa(qtdDados),
		randutil.FormatBR(idh),
		randutil.FormatBR(vida),
		randutil.FormatBR(renda),
		estacao,
		linha,
		randutil.FormatBR(dist),
		randutil.FormatBR(lat),
		randutil.FormatBR(lon),
	}
}

func (gen *Generator) logNormal(spec spread) float64 {
	return randutil.LogNormal(gen.rng, spec.Center, spec.Scale, spec.Min, spec.Max)
}

func (gen *Generator) hdi(pricePerSqMeter float64) float64 {
	price := gen.profile.PricePerSqMeter
	spec := gen.profile.HDI
	center := spec.Floor + (pricePerSqMeter-price.Min)/(price.Max-price.Min)*spec.Span
	return randutil.Norm(gen.rng, center, spec.Scale, spec.Min, spec.Max)
}

func (gen *Generator) amenities() (piscina, academia, quadra int) {
	rates := gen.profile.AmenityRates
	if gen.rng.Float64() < rates.Pool {
		piscina = 1
	}
	if gen.rng.Float64() < rates.Gym {
		academia = 1
	}
	if gen.rng.Float64() < rates.Court {
		quadra = 1
	}
	return
}

func (gen *Generator) metroStop() (linha, estacao string) {
	linha = gen.lines[gen.rng.IntN(len(gen.lines))]
	stations := gen.network[linha]
	estacao = stations[gen.rng.IntN(len(stations))]
	return
}
