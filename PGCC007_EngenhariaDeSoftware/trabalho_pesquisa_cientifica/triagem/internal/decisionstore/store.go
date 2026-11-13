package decisionstore

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"PGCC007_EngenhariaDeSoftware/trabalho_pesquisa_cientifica/triagem/internal/screening"
)

var (
	ErrNotFound     = errors.New("decision not found")
	ErrLegacyRecord = errors.New("decision file has keys this version does not know and needs migration")
)

type Store struct {
	dir string
}

func New(dir string) (Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Store{}, fmt.Errorf("create decisions dir: %w", err)
	}
	return Store{dir: dir}, nil
}

func (store Store) path(row int) string {
	return filepath.Join(store.dir, strconv.Itoa(row)+".json")
}

func (store Store) Load(row int) (screening.Record, error) {
	content, err := os.ReadFile(store.path(row))
	if errors.Is(err, fs.ErrNotExist) {
		return screening.Record{}, ErrNotFound
	}
	if err != nil {
		return screening.Record{}, fmt.Errorf("read decision: %w", err)
	}
	var record screening.Record
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&record); err != nil {
		if json.Unmarshal(content, &screening.Record{}) == nil {
			return screening.Record{}, fmt.Errorf("decode decision %s: %w: %w", store.path(row), ErrLegacyRecord, err)
		}
		return screening.Record{}, fmt.Errorf("decode decision: %w", err)
	}
	return record, nil
}

func (store Store) Save(record screening.Record) (err error) {
	var content []byte
	if content, err = json.MarshalIndent(record, "", "  "); err != nil {
		return fmt.Errorf("encode decision: %w", err)
	}
	var staging *os.File
	if staging, err = os.CreateTemp(store.dir, ".decision-*"); err != nil {
		return fmt.Errorf("create temp decision: %w", err)
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, os.Remove(staging.Name()))
		}
	}()
	if _, err = staging.Write(append(content, '\n')); err != nil {
		return errors.Join(fmt.Errorf("write decision: %w", err), staging.Close())
	}
	if err = staging.Close(); err != nil {
		return fmt.Errorf("close decision: %w", err)
	}
	if err = os.Rename(staging.Name(), store.path(record.Row)); err != nil {
		return fmt.Errorf("move decision: %w", err)
	}
	return nil
}

func (store Store) All() ([]screening.Record, error) {
	entries, err := os.ReadDir(store.dir)
	if err != nil {
		return nil, fmt.Errorf("list decisions: %w", err)
	}
	records := make([]screening.Record, 0, len(entries))
	for _, entry := range entries {
		name, isJSON := strings.CutSuffix(entry.Name(), ".json")
		row, convErr := strconv.Atoi(name)
		if !isJSON || convErr != nil {
			continue
		}
		record, loadErr := store.Load(row)
		if loadErr != nil {
			return nil, loadErr
		}
		records = append(records, record)
	}
	slices.SortFunc(records, func(left, right screening.Record) int { return left.Row - right.Row })
	return records, nil
}
