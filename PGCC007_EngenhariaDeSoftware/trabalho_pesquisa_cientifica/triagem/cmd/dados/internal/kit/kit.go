package kit

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
)

var ErrUsage = errors.New("usage")

type Mode int

const (
	ModePlan Mode = iota
	ModeApply
)

type Streams struct {
	Out io.Writer
	Err io.Writer
}

type Command struct {
	Name  string
	Usage string
	Flags func(*flag.FlagSet)
	Run   func(ctx context.Context, mode Mode, out io.Writer) error
}

func Main(ctx context.Context, args []string, streams Streams, commands ...Command) int {
	if len(args) == 0 {
		printUsage(streams.Err, commands)
		return 2
	}
	command, found := lookup(commands, args[0])
	if !found {
		printUsage(streams.Err, commands)
		return 2
	}
	mode, err := parseMode(command, args[1:], streams.Err)
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}
	if err != nil {
		return 2
	}
	if err = command.Run(ctx, mode, streams.Out); err != nil {
		sayf(streams.Err, "failed: %v\n", err)
		return exitCode(err)
	}
	return 0
}

func lookup(commands []Command, name string) (Command, bool) {
	for _, command := range commands {
		if command.Name == name {
			return command, true
		}
	}
	return Command{}, false
}

func parseMode(command Command, args []string, errOut io.Writer) (Mode, error) {
	set := flag.NewFlagSet(command.Name, flag.ContinueOnError)
	set.SetOutput(errOut)
	apply := set.Bool("apply", false, "write the planned files")
	dryRun := set.Bool("dry-run", false, "print the plan without writing")
	if command.Flags != nil {
		command.Flags(set)
	}
	if err := set.Parse(args); err != nil {
		return ModePlan, fmt.Errorf("parse flags: %w", err)
	}
	if set.NArg() > 0 {
		sayf(errOut, "usage: unexpected arguments, count=%d\n", set.NArg())
		return ModePlan, ErrUsage
	}
	if *apply && *dryRun {
		sayf(errOut, "usage: --apply and --dry-run are exclusive\n")
		return ModePlan, ErrUsage
	}
	if *apply {
		return ModeApply, nil
	}
	return ModePlan, nil
}

func exitCode(err error) int {
	if errors.Is(err, ErrUsage) {
		return 2
	}
	return 1
}

func printUsage(out io.Writer, commands []Command) {
	sayf(out, "usage: dados <command> [flags] [--apply]\n")
	for _, command := range commands {
		sayf(out, "  %-10s %s\n", command.Name, command.Usage)
	}
}

func PrintCounts(out io.Writer, counts map[string]int) {
	pairs := make([]string, 0, len(counts))
	for _, key := range slices.Sorted(maps.Keys(counts)) {
		pairs = append(pairs, fmt.Sprintf("%s=%d", key, counts[key]))
	}
	sayf(out, "%s\n", strings.Join(pairs, " "))
}

func sayf(out io.Writer, format string, args ...any) {
	_, _ = fmt.Fprintf(out, format, args...)
}
