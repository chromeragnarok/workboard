package fsstore

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/chromeragnarok/workboard/internal/model"
	"github.com/chromeragnarok/workboard/internal/parser"
)

func AppendEvent(root string, ticketID string, actorID string, kind string, event model.Event) (string, error) {
	baseFilename := fmt.Sprintf(
		"%s__%s__%s.yaml",
		eventFilenameTimestamp(mustParseTimestamp(event.Timestamp)),
		sanitizedPathSegment(actorID),
		sanitizedPathSegment(kind),
	)
	path, err := nextAvailableEventPath(filepath.Join(root, "tickets", ticketID, "events", baseFilename))
	if err != nil {
		return "", err
	}
	data, err := parser.MarshalYAML(event)
	if err != nil {
		return "", fmt.Errorf("marshal event: %w", err)
	}
	if err := writeFileAtomically(path, data, 0o644); err != nil {
		return "", fmt.Errorf("write event: %w", err)
	}
	return path, nil
}

func NewOpaqueID(prefix string, now time.Time) (string, error) {
	randomBytes := make([]byte, 8)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", fmt.Errorf("generate %s id: %w", prefix, err)
	}

	return fmt.Sprintf("%s_%s_%s", prefix, now.UTC().Format("20060102150405"), hex.EncodeToString(randomBytes)), nil
}

func eventFilenameTimestamp(now time.Time) string {
	return now.UTC().Format("2006-01-02T15-04-05Z")
}

func mustParseTimestamp(value string) time.Time {
	parsed, err := parser.ParseUTCTimestamp(value)
	if err != nil {
		panic(err)
	}
	return parsed
}

func nextAvailableEventPath(basePath string) (string, error) {
	if _, err := os.Stat(basePath); err == nil {
		ext := filepath.Ext(basePath)
		base := strings.TrimSuffix(basePath, ext)
		for idx := 2; ; idx++ {
			candidate := fmt.Sprintf("%s__%d%s", base, idx, ext)
			if _, err := os.Stat(candidate); os.IsNotExist(err) {
				return candidate, nil
			} else if err != nil {
				return "", err
			}
		}
	} else if !os.IsNotExist(err) {
		return "", err
	}

	return basePath, nil
}
