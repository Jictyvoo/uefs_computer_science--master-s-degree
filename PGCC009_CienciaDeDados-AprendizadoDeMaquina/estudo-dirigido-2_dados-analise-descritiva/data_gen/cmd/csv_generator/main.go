package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"time"

	"PGCC009_CienciaDeDados-AprendizadoDeMaquina/estudo-dirigido-2_dados-analise-descritiva/data_gen/internal/generator"
)

func main() {
	count := flag.Int("n", 1000, "Number of records to generate")
	output := flag.String("output", "dados_reduzidos.csv", "Output CSV file path")
	seed := flag.Int64("seed", time.Now().UnixNano(), "Random seed (default: current time)")
	flag.Parse()

	if *count <= 0 {
		log.Fatal("-n must be a positive integer")
	}

	gen, err := generator.New(rand.New(rand.NewPCG(uint64(*seed), 0)))
	if err != nil {
		log.Fatalf("create generator: %v", err)
	}

	file, err := os.Create(*output)
	if err != nil {
		log.Fatalf("create output: %v", err)
	}

	writer := csv.NewWriter(file)
	writer.Comma = ';'

	if err = writer.Write(generator.Header()); err != nil {
		log.Fatalf("write header: %v", err)
	}

	for id := 1; id <= *count; id++ {
		if err = writer.Write(gen.Row(id)); err != nil {
			log.Fatalf("write row %d: %v", id, err)
		}
	}

	writer.Flush()
	if err = writer.Error(); err != nil {
		log.Fatalf("flush: %v", err)
	}
	if err = file.Close(); err != nil {
		log.Fatalf("close output: %v", err)
	}

	fmt.Printf("generated %d records -> %s\n", *count, *output)
}
