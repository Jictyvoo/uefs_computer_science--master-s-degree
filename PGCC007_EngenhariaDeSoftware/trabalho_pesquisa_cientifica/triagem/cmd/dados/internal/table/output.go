package table

import (
	"encoding/csv"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type Output struct {
	Path string
	Rows [][]string
}

func (output Output) DataRows() int {
	return max(len(output.Rows)-1, 0)
}

func WriteAll(outputs []Output) error {
	for _, output := range outputs {
		if err := write(output); err != nil {
			return err
		}
	}
	return nil
}

func write(output Output) error {
	dir := filepath.Dir(output.Path)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("create directory: %w", err)
	}
	file, err := os.CreateTemp(dir, ".dados-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	if err = fill(file, output.Rows); err != nil {
		return errors.Join(err, os.Remove(file.Name()))
	}
	if err = os.Rename(file.Name(), output.Path); err != nil {
		return errors.Join(fmt.Errorf("replace file: %w", err), os.Remove(file.Name()))
	}
	return nil
}

func fill(file *os.File, rows [][]string) (err error) {
	defer func() {
		if closeErr := file.Close(); closeErr != nil {
			err = errors.Join(err, fmt.Errorf("close file: %w", closeErr))
		}
	}()
	if err = csv.NewWriter(file).WriteAll(rows); err != nil {
		return fmt.Errorf("write csv: %w", err)
	}
	if err = file.Chmod(0o644); err != nil {
		return fmt.Errorf("set file mode: %w", err)
	}
	return nil
}

func Trim(rows [][]string) [][]string {
	width := 0
	last := 0
	for position, row := range rows {
		for column := len(row) - 1; column >= 0; column-- {
			if row[column] != "" {
				width = max(width, column+1)
				last = position + 1
				break
			}
		}
	}
	trimmed := make([][]string, 0, last)
	for _, row := range rows[:last] {
		padded := make([]string, width)
		copy(padded, row[:min(len(row), width)])
		trimmed = append(trimmed, padded)
	}
	return trimmed
}
