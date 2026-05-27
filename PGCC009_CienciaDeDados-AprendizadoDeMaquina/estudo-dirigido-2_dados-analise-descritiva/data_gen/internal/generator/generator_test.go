package generator

import (
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"
)

func newGenerator(tb testing.TB, seed uint64) *Generator {
	tb.Helper()
	gen, err := New(rand.New(rand.NewPCG(seed, 0)))
	if err != nil {
		tb.Fatalf("New() = %v", err)
	}
	return gen
}

func TestNew(t *testing.T) {
	t.Parallel()

	gen := newGenerator(t, 1)
	if !slices.IsSorted(gen.lines) || len(gen.lines) != len(gen.network) {
		t.Fatalf("New() lines = %v, want every metro line sorted", gen.lines)
	}
	if len(gen.bairros) == 0 {
		t.Fatal("New() has no bairros")
	}
}

func TestRow(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		id   int
		seed uint64
	}{
		{"first row", 1, 1},
		{"large id", 98765, 42},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			gen := newGenerator(t, testCase.seed)
			row := gen.Row(testCase.id)
			if len(row) != len(Header()) {
				t.Fatalf("Row() has %d columns, want %d", len(row), len(Header()))
			}
			cells := map[string]string{}
			for idx, column := range Header() {
				cells[column] = row[idx]
			}
			if cells["id"] != strconv.Itoa(testCase.id) {
				t.Fatalf("Row() id = %q, want %d", cells["id"], testCase.id)
			}
			assertInt(t, cells["quartos"], 1, len(gen.profile.BedroomWeights))
			assertInt(t, cells["suites"], 0, gen.profile.MaxSuites)
			assertInt(t, cells["valor_total"], gen.profile.MinTotalPrice, math.MaxInt)
			if !slices.Contains(gen.bairros, cells["bairro"]) {
				t.Fatalf("Row() bairro = %q is unknown", cells["bairro"])
			}
			if !slices.Contains(gen.network[cells["linha_prox"]], cells["estacao_prox"]) {
				t.Fatalf("Row() station %q is not on line %q", cells["estacao_prox"], cells["linha_prox"])
			}
			if !strings.HasSuffix(cells["link"], "-id-"+cells["id"]+"/") {
				t.Fatalf("Row() link = %q", cells["link"])
			}
			for _, amenity := range []string{"piscina", "academia", "quadra"} {
				assertInt(t, cells[amenity], 0, 1)
			}
			hdi, err := strconv.ParseFloat(strings.Replace(cells["media_idh"], ",", ".", 1), 64)
			if err != nil || hdi < gen.profile.HDI.Min || hdi > gen.profile.HDI.Max {
				t.Fatalf("Row() media_idh = %q, err %v", cells["media_idh"], err)
			}
			again := newGenerator(t, testCase.seed).Row(testCase.id)
			if !slices.Equal(row, again) {
				t.Fatalf("Row() with the same seed = %v, want %v", again, row)
			}
		})
	}
}

func assertInt(tb testing.TB, cell string, lower, upper int) {
	tb.Helper()
	value, err := strconv.Atoi(cell)
	if err != nil {
		tb.Fatalf("parse %q: %v", cell, err)
	}
	if value < lower || value > upper {
		tb.Fatalf("value %d is outside [%d, %d]", value, lower, upper)
	}
}
