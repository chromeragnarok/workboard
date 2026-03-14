package skills

import (
	"embed"
	"io/fs"
	"strings"
)

//go:embed using-workboard/**
var bundled embed.FS

type File struct {
	Path     string
	Contents []byte
}

func UsingWorkboardFiles() ([]File, error) {
	files := make([]File, 0)

	err := fs.WalkDir(bundled, "using-workboard", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}

		contents, err := bundled.ReadFile(path)
		if err != nil {
			return err
		}

		files = append(files, File{
			Path:     strings.TrimPrefix(path, "using-workboard/"),
			Contents: contents,
		})
		return nil
	})
	if err != nil {
		return nil, err
	}

	return files, nil
}
