package parser

import (
	"fmt"
	"strings"
)

func SplitFrontmatter(data []byte) ([]byte, string, error) {
	text := normalizeNewlines(string(data))
	lines := strings.Split(text, "\n")
	if len(lines) == 0 || lines[0] != "---" {
		return nil, "", fmt.Errorf("missing opening frontmatter delimiter")
	}

	for idx := 1; idx < len(lines); idx++ {
		if lines[idx] == "---" {
			frontmatter := strings.Join(lines[1:idx], "\n")
			body := strings.Join(lines[idx+1:], "\n")
			return []byte(frontmatter), body, nil
		}
	}

	return nil, "", fmt.Errorf("missing closing frontmatter delimiter")
}

func normalizeNewlines(text string) string {
	return strings.ReplaceAll(text, "\r\n", "\n")
}
