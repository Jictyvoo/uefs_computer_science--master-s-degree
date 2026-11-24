package main

import (
	"context"
	"os"
	"os/signal"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/kit"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := kit.Main(ctx, os.Args[1:], kit.Streams{Out: os.Stdout, Err: os.Stderr}, commands()...)
	stop()
	os.Exit(code)
}

func commands() []kit.Command {
	return []kit.Command{extractCommand(), normalizeCommand(), analyzeCommand()}
}
