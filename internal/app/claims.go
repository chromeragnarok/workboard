package app

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/chromeragnarok/workboard/internal/fsstore"
	"github.com/chromeragnarok/workboard/internal/model"
	"github.com/chromeragnarok/workboard/internal/parser"
)

func runClaim(root string, ticketID string, actorID string, actorType string, ttlMinutes int, intents []string, stdout io.Writer, stderr io.Writer) error {
	_ = stderr

	absRoot, err := resolveBoardRoot(root)
	if err != nil {
		return err
	}

	project, err := loadProjectConfig(absRoot)
	if err != nil {
		return err
	}
	if err := ensureTicketExists(absRoot, ticketID); err != nil {
		return err
	}

	if actorType == "" {
		actorType = "agent"
	}
	if ttlMinutes == 0 {
		ttlMinutes = project.ClaimPolicy.DefaultTTLMinutes
	}
	if ttlMinutes <= 0 {
		return fmt.Errorf("claim ttl must be greater than 0")
	}

	intents = normalizedIntents(intents)
	now := time.Now().UTC()

	claimID, err := fsstore.NewOpaqueID("claim", now)
	if err != nil {
		return err
	}

	claim := model.Claim{
		Version:    1,
		ClaimID:    claimID,
		TicketID:   ticketID,
		ActorID:    actorID,
		ActorType:  actorType,
		AcquiredAt: now.Format(time.RFC3339),
		ExpiresAt:  now.Add(time.Duration(ttlMinutes) * time.Minute).Format(time.RFC3339),
		Intent:     intents,
		Status:     "active",
	}
	if _, err := fsstore.WriteClaim(absRoot, ticketID, actorID, claim); err != nil {
		return err
	}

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
		Kind:    "claim-acquired",
		Summary: fmt.Sprintf("%s acquired a claim on %s", actorID, ticketID),
		Payload: map[string]any{
			"claim_id": claimID,
			"status":   "active",
		},
	}
	if _, err := fsstore.AppendEvent(absRoot, ticketID, actorID, event.Kind, event); err != nil {
		return err
	}

	records, err := fsstore.ListClaims(absRoot, ticketID)
	if err != nil {
		return err
	}

	winner, ok, err := winningImplementationClaim(records, now)
	if err != nil {
		return err
	}
	if ok && winner.ActorID != actorID {
		return fmt.Errorf("claim recorded but not winning; winning implementation claim is held by %s", winner.ActorID)
	}

	fmt.Fprintf(stdout, "claimed ticket %s for %s\n", ticketID, actorID)
	return nil
}

func runRelease(root string, ticketID string, actorID string, stdout io.Writer, stderr io.Writer) error {
	_ = stderr

	absRoot, err := resolveBoardRoot(root)
	if err != nil {
		return err
	}
	if err := ensureTicketExists(absRoot, ticketID); err != nil {
		return err
	}

	now := time.Now().UTC()
	records, err := fsstore.ListClaims(absRoot, ticketID)
	if err != nil {
		return err
	}

	record, ok, err := findActiveClaimForActor(records, actorID, now)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("no active claim for actor %s on ticket %s", actorID, ticketID)
	}

	record.Claim.Status = "released"
	if err := fsstore.WriteClaimAtPath(record.Path, record.Claim); err != nil {
		return err
	}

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
			Type: record.Claim.ActorType,
		},
		Kind:    "claim-released",
		Summary: fmt.Sprintf("%s released a claim on %s", actorID, ticketID),
		Payload: map[string]any{
			"claim_id": record.Claim.ClaimID,
			"status":   "released",
		},
	}
	if _, err := fsstore.AppendEvent(absRoot, ticketID, actorID, event.Kind, event); err != nil {
		return err
	}

	fmt.Fprintf(stdout, "released claim on %s for %s\n", ticketID, actorID)
	return nil
}

func runRenew(root string, ticketID string, actorID string, ttlMinutes int, stdout io.Writer, stderr io.Writer) error {
	_ = stderr

	absRoot, err := resolveBoardRoot(root)
	if err != nil {
		return err
	}

	project, err := loadProjectConfig(absRoot)
	if err != nil {
		return err
	}
	if err := ensureTicketExists(absRoot, ticketID); err != nil {
		return err
	}

	if ttlMinutes == 0 {
		ttlMinutes = project.ClaimPolicy.DefaultTTLMinutes
	}
	if ttlMinutes <= 0 {
		return fmt.Errorf("claim ttl must be greater than 0")
	}

	now := time.Now().UTC()
	records, err := fsstore.ListClaims(absRoot, ticketID)
	if err != nil {
		return err
	}

	record, ok := findClaimForActor(records, actorID)
	if !ok || strings.TrimSpace(record.Claim.Status) != "active" {
		return fmt.Errorf("no active claim for actor %s on ticket %s", actorID, ticketID)
	}

	expiresAt, err := parser.ParseUTCTimestamp(record.Claim.ExpiresAt)
	if err != nil {
		return fmt.Errorf("parse claim %s expires_at: %w", record.Claim.ClaimID, err)
	}
	if !expiresAt.After(now) {
		return fmt.Errorf("claim for actor %s on ticket %s is expired", actorID, ticketID)
	}

	if hasIntent(record.Claim.Intent, "implement") {
		winner, winnerFound, err := winningImplementationClaim(records, now)
		if err != nil {
			return err
		}
		if winnerFound && winner.ActorID != actorID {
			return fmt.Errorf("claim cannot be renewed because winning implementation claim is held by %s", winner.ActorID)
		}
	}

	previousExpiresAt := record.Claim.ExpiresAt
	renewedUntil := now.Add(time.Duration(ttlMinutes) * time.Minute)
	if renewedUntil.After(expiresAt) {
		record.Claim.ExpiresAt = renewedUntil.Format(time.RFC3339)
	}

	if err := fsstore.WriteClaimAtPath(record.Path, record.Claim); err != nil {
		return err
	}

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
			Type: record.Claim.ActorType,
		},
		Kind:    "claim-renewed",
		Summary: fmt.Sprintf("%s renewed a claim on %s", actorID, ticketID),
		Payload: map[string]any{
			"claim_id":            record.Claim.ClaimID,
			"previous_expires_at": previousExpiresAt,
			"new_expires_at":      record.Claim.ExpiresAt,
		},
	}
	if _, err := fsstore.AppendEvent(absRoot, ticketID, actorID, event.Kind, event); err != nil {
		return err
	}

	fmt.Fprintf(stdout, "renewed claim on %s for %s\n", ticketID, actorID)
	return nil
}

func ensureTicketExists(root string, ticketID string) error {
	exists, err := fsstore.TicketExists(root, ticketID)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("ticket %q does not exist", ticketID)
	}
	return nil
}

func normalizedIntents(intents []string) []string {
	normalized := make([]string, 0, len(intents))
	for _, intent := range intents {
		trimmed := strings.TrimSpace(intent)
		if trimmed == "" {
			continue
		}
		normalized = append(normalized, trimmed)
	}
	if len(normalized) == 0 {
		return []string{"implement"}
	}
	return normalized
}

func winningImplementationClaim(records []fsstore.ClaimRecord, now time.Time) (model.Claim, bool, error) {
	var winner model.Claim
	var winnerAcquiredAt time.Time
	found := false

	for _, record := range records {
		if strings.TrimSpace(record.Claim.Status) != "active" || !hasIntent(record.Claim.Intent, "implement") {
			continue
		}

		expiresAt, err := parser.ParseUTCTimestamp(record.Claim.ExpiresAt)
		if err != nil {
			return model.Claim{}, false, fmt.Errorf("parse claim %s expires_at: %w", record.Claim.ClaimID, err)
		}
		if !expiresAt.After(now) {
			continue
		}

		acquiredAt, err := parser.ParseUTCTimestamp(record.Claim.AcquiredAt)
		if err != nil {
			return model.Claim{}, false, fmt.Errorf("parse claim %s acquired_at: %w", record.Claim.ClaimID, err)
		}

		if !found || acquiredAt.Before(winnerAcquiredAt) || (acquiredAt.Equal(winnerAcquiredAt) && record.Claim.ActorID < winner.ActorID) {
			winner = record.Claim
			winnerAcquiredAt = acquiredAt
			found = true
		}
	}

	return winner, found, nil
}

func findClaimForActor(records []fsstore.ClaimRecord, actorID string) (fsstore.ClaimRecord, bool) {
	for _, record := range records {
		if record.Claim.ActorID == actorID {
			return record, true
		}
	}
	return fsstore.ClaimRecord{}, false
}

func findActiveClaimForActor(records []fsstore.ClaimRecord, actorID string, now time.Time) (fsstore.ClaimRecord, bool, error) {
	var winner fsstore.ClaimRecord
	var winnerAcquiredAt time.Time
	found := false

	for _, record := range records {
		if record.Claim.ActorID != actorID || strings.TrimSpace(record.Claim.Status) != "active" {
			continue
		}

		expiresAt, err := parser.ParseUTCTimestamp(record.Claim.ExpiresAt)
		if err != nil {
			return fsstore.ClaimRecord{}, false, fmt.Errorf("parse claim %s expires_at: %w", record.Claim.ClaimID, err)
		}
		if !expiresAt.After(now) {
			continue
		}

		acquiredAt, err := parser.ParseUTCTimestamp(record.Claim.AcquiredAt)
		if err != nil {
			return fsstore.ClaimRecord{}, false, fmt.Errorf("parse claim %s acquired_at: %w", record.Claim.ClaimID, err)
		}

		if !found || acquiredAt.Before(winnerAcquiredAt) {
			winner = record
			winnerAcquiredAt = acquiredAt
			found = true
		}
	}

	return winner, found, nil
}

func hasIntent(intents []string, target string) bool {
	for _, intent := range intents {
		if strings.TrimSpace(intent) == target {
			return true
		}
	}
	return false
}
