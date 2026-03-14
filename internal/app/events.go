package app

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/chromeragnarok/workboard/internal/fsstore"
	"github.com/chromeragnarok/workboard/internal/model"
)

func runEvent(root string, ticketID string, actorID string, actorType string, kind string, summary string, payloadEntries []string, stdout io.Writer, stderr io.Writer) error {
	_ = stderr

	absRoot, err := resolveBoardRoot(root)
	if err != nil {
		return err
	}
	if err := ensureTicketExists(absRoot, ticketID); err != nil {
		return err
	}

	if actorType == "" {
		actorType = "agent"
	}

	payload, err := parseEventPayloadEntries(payloadEntries)
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	eventID, err := fsstore.NewOpaqueID("evt", now)
	if err != nil {
		return err
	}

	event := model.Event{
		Version:   1,
		EventID:   eventID,
		TicketID:  ticketID,
		Timestamp: now.Format(time.RFC3339),
		Actor: model.EventActor{
			ID:   actorID,
			Type: actorType,
		},
		Kind:    kind,
		Summary: summary,
		Payload: payload,
	}

	if _, err := fsstore.AppendEvent(absRoot, ticketID, actorID, event.Kind, event); err != nil {
		return err
	}

	fmt.Fprintf(stdout, "recorded event on %s for %s\n", ticketID, actorID)
	return nil
}

func parseEventPayloadEntries(entries []string) (map[string]any, error) {
	payload := make(map[string]any, len(entries))
	for _, entry := range entries {
		rawKey, value, ok := strings.Cut(entry, "=")
		key := strings.TrimSpace(rawKey)
		if !ok || key == "" {
			return nil, fmt.Errorf("invalid payload entry %q", entry)
		}
		if _, exists := payload[key]; exists {
			return nil, fmt.Errorf("duplicate payload key %q", key)
		}
		payload[key] = value
	}
	return payload, nil
}
