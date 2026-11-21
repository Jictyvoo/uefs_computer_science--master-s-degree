package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

var ErrInvalidName = errors.New("name must be one plain path element other than an output name")

type workspace string

type tableRow struct {
	number int
	values []string
}

func checkName(name string) error {
	reserved := []string{".", sourceHeuristic, "comparacao", "concordancia", "categorizacao"}
	if strings.ContainsAny(name, `/\`) || strings.Contains(name, "..") || slices.Contains(reserved, name) {
		return ErrInvalidName
	}
	return nil
}

func (dir workspace) textPath(row int) string {
	return filepath.Join(string(dir), "texto", fmt.Sprintf("%04d.txt", row))
}

func (dir workspace) formDir() string {
	return filepath.Join(string(dir), "fichas")
}

func (dir workspace) formPath(row int) string {
	return filepath.Join(dir.formDir(), fmt.Sprintf("%04d.md", row))
}

func (dir workspace) answerPath(name string, row int) string {
	return filepath.Join(string(dir), "respostas", name, fmt.Sprintf("%04d.txt", row))
}

func (dir workspace) readForm(row int) (string, error) {
	text, err := os.ReadFile(dir.formPath(row))
	if err != nil {
		return "", fmt.Errorf("read form: %w", err)
	}
	return string(text), nil
}

func (dir workspace) writeAnswer(name string, row int, answer []byte) error {
	if err := os.WriteFile(dir.answerPath(name, row), answer, 0o600); err != nil {
		return fmt.Errorf("write answer: %w", err)
	}
	return nil
}

func (dir workspace) csvPath(name string) string {
	return filepath.Join(string(dir), name+".csv")
}

func (dir workspace) formRows() ([]int, error) {
	entries, err := os.ReadDir(dir.formDir())
	if err != nil {
		return nil, fmt.Errorf("list forms: %w", err)
	}
	var rows []int
	for _, entry := range entries {
		row, convErr := strconv.Atoi(strings.TrimSuffix(entry.Name(), ".md"))
		if convErr == nil && !entry.IsDir() {
			rows = append(rows, row)
		}
	}
	return rows, nil
}

func writeCSV(path string, rows [][]string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return fmt.Errorf("create csv directory: %w", err)
	}
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create csv: %w", err)
	}
	if err = csv.NewWriter(file).WriteAll(rows); err != nil {
		return errors.Join(fmt.Errorf("write csv: %w", err), file.Close())
	}
	if err = file.Close(); err != nil {
		return fmt.Errorf("close csv: %w", err)
	}
	return nil
}

func readCSV(path string) (rows [][]string, err error) {
	var file *os.File
	file, err = os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open csv: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()
	if rows, err = csv.NewReader(file).ReadAll(); err != nil {
		return nil, fmt.Errorf("read csv: %w", err)
	}
	return rows, nil
}

func readTable(path string, columns ...string) ([]tableRow, error) {
	rows, err := readCSV(path)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("read table header: %w", ErrMissingColumn)
	}
	indexes := make([]int, 0, len(columns)+1)
	for _, column := range append([]string{"row"}, columns...) {
		index := slices.Index(rows[0], column)
		if index == -1 {
			return nil, fmt.Errorf("find column: %w", ErrMissingColumn)
		}
		indexes = append(indexes, index)
	}
	table := make([]tableRow, 0, len(rows)-1)
	for _, row := range rows[1:] {
		number, convErr := strconv.Atoi(row[indexes[0]])
		if convErr != nil {
			return nil, fmt.Errorf("parse row number: %w", convErr)
		}
		values := make([]string, 0, len(columns))
		for _, index := range indexes[1:] {
			values = append(values, row[index])
		}
		table = append(table, tableRow{number: number, values: values})
	}
	return table, nil
}
