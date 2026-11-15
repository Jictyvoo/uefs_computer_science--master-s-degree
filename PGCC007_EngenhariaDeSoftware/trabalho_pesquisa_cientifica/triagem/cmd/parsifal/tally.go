package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strconv"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/parsifal"
)

type tally struct {
	counts map[parsifal.Result]int
	rows   [][]string
}

func newTally() *tally {
	return &tally{
		counts: map[parsifal.Result]int{},
		rows:   [][]string{{"line", "article_id", "title", "result", "before", "after", "error"}},
	}
}

func (board *tally) add(writer io.Writer, outcome parsifal.Outcome) error {
	problem := ""
	if outcome.Err != nil {
		problem = outcome.Err.Error()
	}
	board.counts[outcome.Result]++
	board.rows = append(board.rows, []string{
		strconv.Itoa(outcome.Line), string(outcome.ArticleID), outcome.Title, string(outcome.Result),
		outcome.Before, outcome.After, problem,
	})
	if outcome.Result == parsifal.ResultUnchanged {
		return nil
	}
	if _, err := fmt.Fprintf(writer, "line %d\t%s\t%s\t%s -> %s\t%s %s\n", outcome.Line, outcome.Result,
		outcome.ArticleID, outcome.Before, outcome.After, outcome.Title, problem); err != nil {
		return fmt.Errorf("write output: %w", err)
	}
	return nil
}

func (board *tally) summarize(writer io.Writer) error {
	for _, result := range slices.Sorted(maps.Keys(board.counts)) {
		if _, err := fmt.Fprintf(writer, "%-13s %d\n", result, board.counts[result]); err != nil {
			return fmt.Errorf("write summary: %w", err)
		}
	}
	return nil
}

func (board *tally) writeReport(path string) error {
	if path == "" {
		return nil
	}
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create report: %w", err)
	}
	sheet := csv.NewWriter(file)
	if err = sheet.WriteAll(board.rows); err != nil {
		return errors.Join(fmt.Errorf("write report: %w", err), file.Close())
	}
	if err = file.Close(); err != nil {
		return fmt.Errorf("close report: %w", err)
	}
	return nil
}
