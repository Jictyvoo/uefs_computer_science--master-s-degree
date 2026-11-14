package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening"
	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening/concordance"
)

var ErrIncompleteConfig = errors.New("config needs spreadsheet, decisions_dir, output_dir and reviewers")

type config struct {
	Spreadsheet  string                `json:"spreadsheet"`
	Rows         screening.RowRange    `json:"rows"`
	DecisionsDir string                `json:"decisions_dir"`
	OutputDir    string                `json:"output_dir"`
	Criteria     screening.Criteria    `json:"criteria"`
	Reviewers    concordance.Reviewers `json:"reviewers"`
}

func loadConfig(path string) (config, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return config{}, fmt.Errorf("read config: %w", err)
	}
	var loaded config
	if err = json.Unmarshal(content, &loaded); err != nil {
		return config{}, fmt.Errorf("decode config: %w", err)
	}
	if loaded.Spreadsheet == "" || loaded.DecisionsDir == "" || loaded.OutputDir == "" ||
		loaded.Reviewers.Own == "" || loaded.Reviewers.Partner == "" {
		return config{}, ErrIncompleteConfig
	}
	if err = errors.Join(loaded.Rows.Validate(), loaded.Criteria.Validate()); err != nil {
		return config{}, fmt.Errorf("validate config: %w", err)
	}
	base := filepath.Dir(path)
	loaded.Spreadsheet = resolve(base, loaded.Spreadsheet)
	loaded.DecisionsDir = resolve(base, loaded.DecisionsDir)
	loaded.OutputDir = resolve(base, loaded.OutputDir)
	return loaded, nil
}

func resolve(base, path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(base, path)
}
