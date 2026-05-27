package spdata

import "testing"

func TestMetroNetwork(t *testing.T) {
	t.Parallel()

	network := MetroNetwork()
	if len(network) == 0 {
		t.Fatal("MetroNetwork() is empty")
	}
	for line, stations := range network {
		if line == "" || len(stations) == 0 {
			t.Fatalf("line %q has %d stations", line, len(stations))
		}
		seen := map[string]bool{}
		for _, station := range stations {
			if station == "" || seen[station] {
				t.Fatalf("line %q has an empty or repeated station %q", line, station)
			}
			seen[station] = true
		}
	}
}

func TestBairros(t *testing.T) {
	t.Parallel()

	bairros := Bairros()
	if len(bairros) == 0 {
		t.Fatal("Bairros() is empty")
	}
	seen := map[string]bool{}
	for _, bairro := range bairros {
		if bairro == "" || seen[bairro] {
			t.Fatalf("Bairros() has an empty or repeated entry %q", bairro)
		}
		seen[bairro] = true
	}
}
