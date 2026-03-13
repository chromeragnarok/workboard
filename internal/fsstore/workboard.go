package fsstore

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

var scaffoldDirs = []string{
	"agents",
	"tickets",
	"indexes",
	"queues",
	"templates",
}

type ConflictError struct {
	Paths []string
}

func (e *ConflictError) Error() string {
	return fmt.Sprintf("refusing to overwrite existing files: %s", strings.Join(e.Paths, ", "))
}

func InitBoard(root string, files map[string][]byte) error {
	conflicts, err := findConflicts(root, files)
	if err != nil {
		return err
	}
	if len(conflicts) > 0 {
		return &ConflictError{Paths: conflicts}
	}

	if err := os.MkdirAll(root, 0o755); err != nil {
		return fmt.Errorf("create root directory: %w", err)
	}

	for _, dir := range scaffoldDirs {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			return fmt.Errorf("create %s: %w", dir, err)
		}
	}

	for relPath, contents := range files {
		if err := writeFileAtomically(filepath.Join(root, relPath), contents, 0o644); err != nil {
			return fmt.Errorf("write %s: %w", relPath, err)
		}
	}

	return nil
}

func findConflicts(root string, files map[string][]byte) ([]string, error) {
	conflicts := make([]string, 0)
	for relPath := range files {
		absPath := filepath.Join(root, relPath)
		_, err := os.Stat(absPath)
		if err == nil {
			conflicts = append(conflicts, relPath)
			continue
		}
		if !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("stat %s: %w", relPath, err)
		}
	}
	sort.Strings(conflicts)
	return conflicts, nil
}

func writeFileAtomically(path string, contents []byte, perm os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	tempFile, err := os.CreateTemp(filepath.Dir(path), ".workboard-*")
	if err != nil {
		return err
	}

	tempName := tempFile.Name()
	defer os.Remove(tempName)

	if _, err := tempFile.Write(contents); err != nil {
		tempFile.Close()
		return err
	}
	if err := tempFile.Chmod(perm); err != nil {
		tempFile.Close()
		return err
	}
	if err := tempFile.Close(); err != nil {
		return err
	}

	return os.Rename(tempName, path)
}
