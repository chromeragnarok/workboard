package fsstore

import (
	"fmt"
	"path/filepath"
)

func WriteDerivedFile(root string, relPath string, data []byte) error {
	if err := writeFileAtomically(filepath.Join(root, relPath), data, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", relPath, err)
	}
	return nil
}
