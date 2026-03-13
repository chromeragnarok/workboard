package fsstore

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func ListYAMLFiles(root string, relativeDir string) ([]string, error) {
	dirPath := filepath.Join(root, relativeDir)
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", relativeDir, err)
	}

	files := make([]string, 0)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".yaml") {
			continue
		}
		files = append(files, filepath.Join(relativeDir, entry.Name()))
	}
	sort.Strings(files)
	return files, nil
}

func ListTicketDirs(root string) ([]string, error) {
	ticketsDir := filepath.Join(root, "tickets")
	entries, err := os.ReadDir(ticketsDir)
	if err != nil {
		return nil, fmt.Errorf("read tickets: %w", err)
	}

	dirs := make([]string, 0)
	for _, entry := range entries {
		if entry.IsDir() {
			dirs = append(dirs, filepath.Join("tickets", entry.Name()))
		}
	}
	sort.Strings(dirs)
	return dirs, nil
}
