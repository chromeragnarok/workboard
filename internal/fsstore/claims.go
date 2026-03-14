package fsstore

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/chromeragnarok/workboard/internal/model"
	"github.com/chromeragnarok/workboard/internal/parser"
)

type ClaimRecord struct {
	Path  string
	Claim model.Claim
}

func ListClaims(root string, ticketID string) ([]ClaimRecord, error) {
	paths, err := ListYAMLFiles(root, filepath.Join("tickets", ticketID, "claims"))
	if err != nil {
		return nil, err
	}

	records := make([]ClaimRecord, 0, len(paths))
	for _, relPath := range paths {
		absPath := filepath.Join(root, relPath)
		data, err := os.ReadFile(absPath)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", relPath, err)
		}

		var claim model.Claim
		if err := parser.UnmarshalYAMLStrict(data, &claim); err != nil {
			return nil, fmt.Errorf("parse %s: %w", relPath, err)
		}

		records = append(records, ClaimRecord{
			Path:  absPath,
			Claim: claim,
		})
	}

	sort.Slice(records, func(i, j int) bool {
		return records[i].Path < records[j].Path
	})

	return records, nil
}

func WriteClaim(root string, ticketID string, actorID string, claim model.Claim) (string, error) {
	path := filepath.Join(root, "tickets", ticketID, "claims", sanitizedPathSegment(actorID)+".yaml")
	if err := WriteClaimAtPath(path, claim); err != nil {
		return "", err
	}
	return path, nil
}

func WriteClaimAtPath(path string, claim model.Claim) error {
	data, err := parser.MarshalYAML(claim)
	if err != nil {
		return fmt.Errorf("marshal claim: %w", err)
	}
	if err := writeFileAtomically(path, data, 0o644); err != nil {
		return fmt.Errorf("write claim: %w", err)
	}
	return nil
}

func sanitizedPathSegment(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "item"
	}

	var builder strings.Builder
	for _, r := range trimmed {
		switch {
		case r >= 'a' && r <= 'z':
			builder.WriteRune(r)
		case r >= 'A' && r <= 'Z':
			builder.WriteRune(r)
		case r >= '0' && r <= '9':
			builder.WriteRune(r)
		case r == '.', r == '-', r == '_':
			builder.WriteRune(r)
		default:
			builder.WriteByte('-')
		}
	}

	sanitized := builder.String()
	if sanitized == "" || sanitized == "." || sanitized == ".." {
		return "item"
	}
	return sanitized
}
