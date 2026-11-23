package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/kit"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/cmd/dados/internal/table"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/spreadsheet"
)

var ErrExtract = errors.New("extract")

type extractOptions struct {
	xlsx   string
	outDir string
	sheets string
	names  string
}

func extractCommand() kit.Command {
	var options extractOptions
	return kit.Command{
		Name:  "extrair",
		Usage: "write each worksheet of an xlsx as a csv",
		Flags: func(set *flag.FlagSet) {
			set.StringVar(&options.xlsx, "xlsx", "", "workbook to read")
			set.StringVar(&options.outDir, "out", "", "directory for the csv files")
			set.StringVar(
				&options.sheets,
				"sheets",
				"",
				"comma separated sheet names (default all)",
			)
			set.StringVar(&options.names, "names", "", "sheet=file pairs, comma separated")
		},
		Run: func(_ context.Context, mode kit.Mode, out io.Writer) error {
			outputs, err := planExtract(options)
			if err != nil {
				return err
			}
			return execute(mode, out, outputs)
		},
	}
}

func planExtract(options extractOptions) (outputs []table.Output, err error) {
	if options.xlsx == "" || options.outDir == "" {
		return nil, fmt.Errorf("%w: -xlsx and -out are required", kit.ErrUsage)
	}
	fileNames, namesErr := parseNames(options.names)
	if namesErr != nil {
		return nil, namesErr
	}
	workbook, openErr := spreadsheet.Open(options.xlsx)
	if openErr != nil {
		return nil, fmt.Errorf("open workbook: %w", openErr)
	}
	defer func() { err = errors.Join(err, workbook.Close()) }()
	selected, selectErr := selectSheets(workbook, options.sheets)
	if selectErr != nil {
		return nil, selectErr
	}
	seen := map[string]bool{}
	for _, sheet := range selected {
		fileName := fileNames[sheet]
		if fileName == "" {
			fileName = safeName(sheet)
		}
		target := filepath.Join(options.outDir, fileName+".csv")
		if seen[target] {
			return nil, fmt.Errorf("%w: two sheets share one file", ErrExtract)
		}
		seen[target] = true
		rows, rowsErr := workbook.Sheet(sheet)
		if rowsErr != nil {
			return nil, fmt.Errorf("read sheet: %w", rowsErr)
		}
		outputs = append(outputs, table.Output{Path: target, Rows: table.Trim(rows)})
	}
	return outputs, nil
}

func selectSheets(workbook *spreadsheet.Workbook, list string) ([]string, error) {
	available, err := workbook.SheetNames()
	if err != nil {
		return nil, fmt.Errorf("list sheets: %w", err)
	}
	if list == "" {
		return available, nil
	}
	wanted := strings.Split(list, ",")
	for _, name := range wanted {
		if !slices.Contains(available, name) {
			return nil, fmt.Errorf("select sheet: %w", spreadsheet.ErrUnknownSheet)
		}
	}
	return wanted, nil
}

func parseNames(list string) (map[string]string, error) {
	names := map[string]string{}
	if list == "" {
		return names, nil
	}
	for pair := range strings.SplitSeq(list, ",") {
		sheet, fileName, isPair := strings.Cut(pair, "=")
		if !isPair || sheet == "" || !filepath.IsLocal(fileName) ||
			filepath.Base(fileName) != fileName {
			return nil, fmt.Errorf("%w: -names expects sheet=file pairs", kit.ErrUsage)
		}
		names[sheet] = fileName
	}
	return names, nil
}

func safeName(sheet string) string {
	return strings.Map(func(char rune) rune {
		if unicode.IsSpace(char) || char == '/' || char == '\\' {
			return '_'
		}
		return char
	}, sheet)
}
