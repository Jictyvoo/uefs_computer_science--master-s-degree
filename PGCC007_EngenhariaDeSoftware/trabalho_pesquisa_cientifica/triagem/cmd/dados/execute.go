package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/kit"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/table"
)

func execute(mode kit.Mode, out io.Writer, outputs []table.Output) error {
	rows := 0
	for _, output := range outputs {
		rows += output.DataRows()
		if _, err := fmt.Fprintf(
			out,
			"file=%s rows=%d\n",
			output.Path,
			output.DataRows(),
		); err != nil {
			return fmt.Errorf("print plan: %w", err)
		}
	}
	overwrite := existingTargets(outputs)
	written := 0
	if mode == kit.ModeApply {
		if err := table.WriteAll(outputs); err != nil {
			return fmt.Errorf("apply: %w", err)
		}
		written = len(outputs)
	}
	kit.PrintCounts(out, map[string]int{
		"files": len(outputs), "overwrite": overwrite, "rows": rows, "written": written,
	})
	return nil
}

func existingTargets(outputs []table.Output) int {
	count := 0
	for _, output := range outputs {
		if _, err := os.Stat(output.Path); err == nil {
			count++
		}
	}
	return count
}

type planner func(root string) ([]table.Output, error)

func stageCommand(name, usage string, planners ...planner) kit.Command {
	var root string
	return kit.Command{
		Name:  name,
		Usage: usage,
		Flags: func(set *flag.FlagSet) {
			set.StringVar(&root, "dados", "", "data directory with the stage folders")
		},
		Run: func(_ context.Context, mode kit.Mode, out io.Writer) error {
			outputs, err := planStages(root, planners)
			if err != nil {
				return err
			}
			return execute(mode, out, outputs)
		},
	}
}

func planStages(root string, planners []planner) ([]table.Output, error) {
	if root == "" {
		return nil, fmt.Errorf("%w: -dados is required", kit.ErrUsage)
	}
	var outputs []table.Output
	for _, plan := range planners {
		stage, err := plan(root)
		if err != nil {
			return nil, err
		}
		outputs = append(outputs, stage...)
	}
	return outputs, nil
}
