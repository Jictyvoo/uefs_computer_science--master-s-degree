package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type workspace string

func (dir workspace) textPath(row int) string {
	return filepath.Join(string(dir), "texto", fmt.Sprintf("%04d.txt", row))
}

func (dir workspace) formDir() string {
	return filepath.Join(string(dir), "fichas")
}

func (dir workspace) formPath(row int) string {
	return filepath.Join(dir.formDir(), fmt.Sprintf("%04d.md", row))
}

func (dir workspace) csvPath(name string) string {
	return filepath.Join(string(dir), name+".csv")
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
