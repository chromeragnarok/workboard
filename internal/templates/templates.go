package templates

import (
	"bytes"
	"embed"
	"fmt"
	"path/filepath"
)

//go:embed assets/*
var assets embed.FS

var scaffoldTemplateNames = []string{
	"ticket.md",
	"spec.md",
	"plan.md",
	"result.md",
	"agent.yaml",
}

func ScaffoldFiles(projectID string) (map[string][]byte, error) {
	projectTemplate, err := assets.ReadFile("assets/project.yaml")
	if err != nil {
		return nil, fmt.Errorf("read project template: %w", err)
	}

	files := map[string][]byte{
		"project.yaml": bytes.ReplaceAll(projectTemplate, []byte("{{PROJECT_ID}}"), []byte(projectID)),
	}

	for _, name := range scaffoldTemplateNames {
		data, err := assets.ReadFile("assets/" + name)
		if err != nil {
			return nil, fmt.Errorf("read %s template: %w", name, err)
		}
		files[filepath.Join("templates", name)] = data
	}

	return files, nil
}
