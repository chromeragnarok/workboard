package fsstore

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
)

var ticketIDPattern = regexp.MustCompile(`^T-(\d+)$`)

func NextTicketID(root string) (string, error) {
	ticketDirs, err := ListTicketDirs(root)
	if err != nil {
		return "", err
	}

	maxID := 0
	for _, ticketDir := range ticketDirs {
		matches := ticketIDPattern.FindStringSubmatch(filepath.Base(ticketDir))
		if len(matches) != 2 {
			continue
		}

		number, err := strconv.Atoi(matches[1])
		if err != nil {
			continue
		}
		if number > maxID {
			maxID = number
		}
	}

	return fmt.Sprintf("T-%04d", maxID+1), nil
}

func CreateTicket(root string, ticketID string, files map[string][]byte) (string, error) {
	ticketDir := filepath.Join(root, "tickets", ticketID)
	if _, err := os.Stat(ticketDir); err == nil {
		return "", fmt.Errorf("ticket %s already exists", ticketID)
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("stat ticket directory: %w", err)
	}

	for _, dir := range []string{ticketDir, filepath.Join(ticketDir, "claims"), filepath.Join(ticketDir, "events")} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", fmt.Errorf("create %s: %w", dir, err)
		}
	}

	for relPath, contents := range files {
		if err := writeFileAtomically(filepath.Join(ticketDir, relPath), contents, 0o644); err != nil {
			return "", fmt.Errorf("write %s: %w", relPath, err)
		}
	}

	return ticketDir, nil
}

func TicketMarkdownPath(root string, ticketID string) string {
	return filepath.Join(root, "tickets", ticketID, "ticket.md")
}

func TicketExists(root string, ticketID string) (bool, error) {
	_, err := os.Stat(TicketMarkdownPath(root, ticketID))
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, fmt.Errorf("stat ticket %s: %w", ticketID, err)
}

func ReadTicketMarkdown(root string, ticketID string) ([]byte, error) {
	data, err := os.ReadFile(TicketMarkdownPath(root, ticketID))
	if err != nil {
		return nil, fmt.Errorf("read ticket %s: %w", ticketID, err)
	}
	return data, nil
}

func WriteTicketMarkdown(root string, ticketID string, data []byte) error {
	if err := writeFileAtomically(TicketMarkdownPath(root, ticketID), data, 0o644); err != nil {
		return fmt.Errorf("write ticket %s: %w", ticketID, err)
	}
	return nil
}
