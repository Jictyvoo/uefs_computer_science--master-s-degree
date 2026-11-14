package decisionstore

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
)

var ErrLocked = errors.New(
	"row is locked by another session; remove its .lock file in the decisions directory if none is running",
)

func (store Store) lockPath(row int) string {
	return filepath.Join(store.dir, strconv.Itoa(row)+".lock")
}

func (store Store) Lock(row int) (func() error, error) {
	path := store.lockPath(row)
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return nil, ErrLocked
	}
	if err != nil {
		return nil, fmt.Errorf("create lock: %w", err)
	}
	if err = file.Close(); err != nil {
		return nil, errors.Join(fmt.Errorf("close lock: %w", err), os.Remove(path))
	}
	return func() error {
		if removeErr := os.Remove(path); removeErr != nil {
			return fmt.Errorf("release lock: %w", removeErr)
		}
		return nil
	}, nil
}
