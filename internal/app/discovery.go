package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/chromeragnarok/workboard/internal/fsstore"
	"github.com/chromeragnarok/workboard/internal/model"
	"github.com/chromeragnarok/workboard/internal/parser"
)

type projectedBoard struct {
	generatedAt  time.Time
	project      model.ProjectConfig
	tickets      []*projectedTicket
	ticketsByID  map[string]*projectedTicket
	priorityRank map[string]int
}

type projectedTicket struct {
	ID             string           `json:"id"`
	Title          string           `json:"title"`
	Status         string           `json:"status"`
	Priority       string           `json:"priority"`
	Dependencies   []string         `json:"dependencies"`
	Parent         string           `json:"parent"`
	Children       []string         `json:"children"`
	Ready          bool             `json:"ready"`
	BlockedReasons []string         `json:"blocked_reasons"`
	ActiveClaims   []projectedClaim `json:"active_claims"`
	WinningClaim   *projectedClaim  `json:"winning_claim"`
	Contested      bool             `json:"contested"`
	UpdatedAt      string           `json:"updated_at"`
	LastActivityAt string           `json:"last_activity_at"`

	Summary          string                `json:"-"`
	BlockedBy        []string              `json:"-"`
	DependencyStates []projectedDependency `json:"-"`
	RecentEvents     []projectedEvent      `json:"-"`
	DocPaths         projectedDocPaths     `json:"-"`
	updatedAtTime    time.Time             `json:"-"`
}

type projectedDependency struct {
	TicketID  string
	Status    string
	Satisfied bool
}

type projectedEvent struct {
	Timestamp string
	ActorID   string
	ActorType string
	Kind      string
	Summary   string
}

type projectedDocPaths struct {
	Ticket string
	Spec   string
	Plan   string
	Result string
}

type projectedClaim struct {
	TicketID   string   `json:"ticket_id"`
	ClaimID    string   `json:"claim_id"`
	ActorID    string   `json:"actor_id"`
	ActorType  string   `json:"actor_type"`
	AcquiredAt string   `json:"acquired_at"`
	ExpiresAt  string   `json:"expires_at"`
	Intent     []string `json:"intent"`
	Status     string   `json:"status"`
	Winning    bool     `json:"winning"`
	Contested  bool     `json:"contested"`
}

type ticketsByStatusIndex struct {
	GeneratedAt string                       `json:"generated_at"`
	Statuses    map[string][]projectedTicket `json:"statuses"`
}

type openClaimsIndex struct {
	GeneratedAt string           `json:"generated_at"`
	Claims      []projectedClaim `json:"claims"`
}

type agentPicklistIndex struct {
	GeneratedAt         string                 `json:"generated_at"`
	ReadyUnclaimed      []agentPicklistTicket  `json:"ready_unclaimed"`
	BlockedNeedingHuman []agentBlockedPicklist `json:"blocked_needing_human"`
}

type agentPicklistTicket struct {
	ID       string `json:"id"`
	Priority string `json:"priority"`
	Title    string `json:"title"`
}

type agentBlockedPicklist struct {
	ID     string `json:"id"`
	Reason string `json:"reason"`
}

const derivedFilesCount = 6

func runIndex(root string, stdout io.Writer, stderr io.Writer) error {
	_ = stderr

	absRoot, err := resolveBoardRoot(root)
	if err != nil {
		return err
	}

	board, err := projectBoard(absRoot, time.Now().UTC())
	if err != nil {
		return err
	}

	if _, err := writeAllDerivedState(absRoot, board); err != nil {
		return err
	}

	fmt.Fprintf(stdout, "rebuilt discovery indexes at %s\n", absRoot)
	return nil
}

func writeAllDerivedState(root string, board *projectedBoard) (int, error) {
	files, err := derivedFilePayloads(board)
	if err != nil {
		return 0, err
	}

	for _, file := range files {
		if err := fsstore.WriteDerivedFile(root, file.relPath, file.data); err != nil {
			return 0, err
		}
	}

	return len(files), nil
}

func refreshDerivedStateIfStale(root string, board *projectedBoard) (int, error) {
	files, err := derivedFilePayloads(board)
	if err != nil {
		return 0, err
	}

	stale := false
	for _, file := range files {
		actual, err := os.ReadFile(filepath.Join(root, file.relPath))
		if err != nil {
			if os.IsNotExist(err) {
				stale = true
				break
			}
			return 0, fmt.Errorf("read %s: %w", file.relPath, err)
		}
		fileStale, err := derivedFilePayloadIsStale(file.relPath, actual, file.data)
		if err != nil {
			return 0, fmt.Errorf("compare %s: %w", file.relPath, err)
		}
		if fileStale {
			stale = true
			break
		}
	}

	if !stale {
		return 0, nil
	}

	for _, file := range files {
		if err := fsstore.WriteDerivedFile(root, file.relPath, file.data); err != nil {
			return 0, err
		}
	}

	return len(files), nil
}

type derivedFilePayload struct {
	relPath string
	data    []byte
}

func derivedFilePayloads(board *projectedBoard) ([]derivedFilePayload, error) {
	files := make([]derivedFilePayload, 0, derivedFilesCount)

	ticketsByStatusPath := filepath.Join("indexes", "tickets_by_status.json")
	ticketsByStatusData, err := marshalDerivedJSON(buildTicketsByStatusIndex(board), ticketsByStatusPath)
	if err != nil {
		return nil, err
	}
	files = append(files, derivedFilePayload{relPath: ticketsByStatusPath, data: ticketsByStatusData})

	openClaimsPath := filepath.Join("indexes", "open_claims.json")
	openClaimsData, err := marshalDerivedJSON(buildOpenClaimsIndex(board), openClaimsPath)
	if err != nil {
		return nil, err
	}
	files = append(files, derivedFilePayload{relPath: openClaimsPath, data: openClaimsData})

	agentPicklistPath := filepath.Join("indexes", "agent_picklist.json")
	agentPicklistData, err := marshalDerivedJSON(buildAgentPicklistIndex(board), agentPicklistPath)
	if err != nil {
		return nil, err
	}
	files = append(files, derivedFilePayload{relPath: agentPicklistPath, data: agentPicklistData})

	queues := buildQueueContents(board)
	files = append(files, derivedFilePayload{relPath: filepath.Join("queues", "ready.txt"), data: queues.ready})
	files = append(files, derivedFilePayload{relPath: filepath.Join("queues", "blocked.txt"), data: queues.blocked})
	files = append(files, derivedFilePayload{relPath: filepath.Join("queues", "in_progress.txt"), data: queues.inProgress})

	return files, nil
}

func derivedFilePayloadIsStale(relPath string, actual []byte, expected []byte) (bool, error) {
	if filepath.Ext(relPath) != ".json" {
		return !bytes.Equal(actual, expected), nil
	}

	normalizedActual, err := normalizeDerivedJSONForComparison(actual)
	if err != nil {
		// Invalid JSON on disk should be treated as stale so reconcile repairs it.
		return true, nil
	}
	normalizedExpected, err := normalizeDerivedJSONForComparison(expected)
	if err != nil {
		return false, err
	}

	return !bytes.Equal(normalizedActual, normalizedExpected), nil
}

func normalizeDerivedJSONForComparison(data []byte) ([]byte, error) {
	payload := make(map[string]any)
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, err
	}

	delete(payload, "generated_at")

	normalized, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return normalized, nil
}

func runShow(root string, ticketID string, stdout io.Writer, stderr io.Writer) error {
	_ = stderr

	absRoot, err := resolveBoardRoot(root)
	if err != nil {
		return err
	}

	board, err := projectBoard(absRoot, time.Now().UTC())
	if err != nil {
		return err
	}

	ticket, ok := board.ticketsByID[ticketID]
	if !ok {
		return fmt.Errorf("ticket %q does not exist", ticketID)
	}

	fmt.Fprint(stdout, renderTicket(*ticket))
	return nil
}

func projectBoard(root string, now time.Time) (*projectedBoard, error) {
	project, err := loadProjectConfig(root)
	if err != nil {
		return nil, err
	}

	ticketDirs, err := fsstore.ListTicketDirs(root)
	if err != nil {
		return nil, err
	}

	board := &projectedBoard{
		generatedAt:  now,
		project:      project,
		tickets:      make([]*projectedTicket, 0, len(ticketDirs)),
		ticketsByID:  make(map[string]*projectedTicket, len(ticketDirs)),
		priorityRank: make(map[string]int, len(project.Priorities)),
	}
	for idx, priority := range project.Priorities {
		board.priorityRank[priority] = idx
	}

	for _, ticketDir := range ticketDirs {
		ticket, err := loadProjectedTicket(root, ticketDir)
		if err != nil {
			return nil, err
		}
		board.tickets = append(board.tickets, ticket)
		board.ticketsByID[ticket.ID] = ticket
	}

	for _, ticket := range board.tickets {
		if err := loadProjectedClaims(root, ticket, now); err != nil {
			return nil, err
		}
		if err := loadProjectedEvents(root, ticket); err != nil {
			return nil, err
		}
	}

	for _, ticket := range board.tickets {
		if err := finalizeProjectedTicket(ticket, board); err != nil {
			return nil, err
		}
	}

	sort.Slice(board.tickets, func(i, j int) bool {
		return board.tickets[i].ID < board.tickets[j].ID
	})

	return board, nil
}

func loadProjectedTicket(root string, ticketDir string) (*projectedTicket, error) {
	data, err := os.ReadFile(filepath.Join(root, ticketDir, "ticket.md"))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", filepath.Join(ticketDir, "ticket.md"), err)
	}

	document, err := parser.ParseTicket(data)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", filepath.Join(ticketDir, "ticket.md"), err)
	}

	updatedAt, err := parser.ParseUTCTimestamp(document.Frontmatter.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("parse ticket %s updated_at: %w", document.Frontmatter.ID, err)
	}

	return &projectedTicket{
		ID:           document.Frontmatter.ID,
		Title:        document.Frontmatter.Title,
		Status:       document.Frontmatter.Status,
		Priority:     document.Frontmatter.Priority,
		Dependencies: append([]string(nil), document.Frontmatter.Dependencies...),
		Parent:       strings.TrimSpace(document.Frontmatter.Parent),
		Children:     append([]string(nil), document.Frontmatter.Children...),
		UpdatedAt:    document.Frontmatter.UpdatedAt,
		Summary:      document.Summary,
		BlockedBy:    append([]string(nil), document.Frontmatter.BlockedBy...),
		DocPaths: projectedDocPaths{
			Ticket: "ticket.md",
			Spec:   normalizeTicketRefForDisplay(document.Frontmatter.Spec),
			Plan:   normalizeTicketRefForDisplay(document.Frontmatter.Plan),
			Result: normalizeTicketRefForDisplay(document.Frontmatter.Result),
		},
		updatedAtTime: updatedAt,
	}, nil
}

func loadProjectedClaims(root string, ticket *projectedTicket, now time.Time) error {
	records, err := fsstore.ListClaims(root, ticket.ID)
	if err != nil {
		return err
	}

	activeClaims := make([]projectedClaim, 0, len(records))
	implementIndexes := make([]int, 0, len(records))
	var winnerIndex int
	var winnerAcquiredAt time.Time
	var winnerClaimID string

	for _, record := range records {
		if strings.TrimSpace(record.Claim.Status) != "active" {
			continue
		}

		expiresAt, err := parser.ParseUTCTimestamp(record.Claim.ExpiresAt)
		if err != nil {
			return fmt.Errorf("parse claim %s expires_at: %w", record.Claim.ClaimID, err)
		}
		if !expiresAt.After(now) {
			continue
		}

		acquiredAt, err := parser.ParseUTCTimestamp(record.Claim.AcquiredAt)
		if err != nil {
			return fmt.Errorf("parse claim %s acquired_at: %w", record.Claim.ClaimID, err)
		}

		activeClaims = append(activeClaims, projectedClaim{
			TicketID:   ticket.ID,
			ClaimID:    record.Claim.ClaimID,
			ActorID:    record.Claim.ActorID,
			ActorType:  record.Claim.ActorType,
			AcquiredAt: record.Claim.AcquiredAt,
			ExpiresAt:  record.Claim.ExpiresAt,
			Intent:     append([]string(nil), record.Claim.Intent...),
			Status:     record.Claim.Status,
		})

		idx := len(activeClaims) - 1
		if hasIntent(record.Claim.Intent, "implement") {
			implementIndexes = append(implementIndexes, idx)
			if len(implementIndexes) == 1 || acquiredAt.Before(winnerAcquiredAt) || (acquiredAt.Equal(winnerAcquiredAt) && record.Claim.ActorID < activeClaims[winnerIndex].ActorID) {
				winnerIndex = idx
				winnerAcquiredAt = acquiredAt
				winnerClaimID = record.Claim.ClaimID
			}
		}
	}

	sort.Slice(activeClaims, func(i, j int) bool {
		left, leftErr := parser.ParseUTCTimestamp(activeClaims[i].AcquiredAt)
		right, rightErr := parser.ParseUTCTimestamp(activeClaims[j].AcquiredAt)
		if leftErr == nil && rightErr == nil {
			if left.Equal(right) {
				return activeClaims[i].ActorID < activeClaims[j].ActorID
			}
			return left.Before(right)
		}
		return activeClaims[i].ActorID < activeClaims[j].ActorID
	})

	winnerActorID := ""
	if len(implementIndexes) > 0 {
		var updatedWinner *projectedClaim
		for idx := range activeClaims {
			if activeClaims[idx].ClaimID == winnerClaimID {
				activeClaims[idx].Winning = true
				updatedWinner = &activeClaims[idx]
				break
			}
		}
		if updatedWinner != nil {
			winnerActorID = updatedWinner.ActorID
			ticket.WinningClaim = updatedWinner
		}
	}

	ticket.Contested = len(implementIndexes) > 1
	if ticket.Contested {
		for idx := range activeClaims {
			if hasIntent(activeClaims[idx].Intent, "implement") {
				activeClaims[idx].Contested = true
			}
		}
	}

	if winnerActorID != "" {
		for idx := range activeClaims {
			if activeClaims[idx].ActorID == winnerActorID && activeClaims[idx].Winning {
				ticket.WinningClaim = &activeClaims[idx]
				break
			}
		}
	}

	ticket.ActiveClaims = activeClaims
	return nil
}

func loadProjectedEvents(root string, ticket *projectedTicket) error {
	records, err := fsstore.ListEvents(root, ticket.ID)
	if err != nil {
		return err
	}

	events := make([]projectedEvent, 0, len(records))
	for _, record := range records {
		if _, err := parser.ParseUTCTimestamp(record.Event.Timestamp); err != nil {
			return fmt.Errorf("parse event %s timestamp: %w", record.Event.EventID, err)
		}
		events = append(events, projectedEvent{
			Timestamp: record.Event.Timestamp,
			ActorID:   record.Event.Actor.ID,
			ActorType: record.Event.Actor.Type,
			Kind:      record.Event.Kind,
			Summary:   record.Event.Summary,
		})
	}

	sort.Slice(events, func(i, j int) bool {
		left, _ := parser.ParseUTCTimestamp(events[i].Timestamp)
		right, _ := parser.ParseUTCTimestamp(events[j].Timestamp)
		if left.Equal(right) {
			if events[i].Kind == events[j].Kind {
				return events[i].ActorID < events[j].ActorID
			}
			return events[i].Kind < events[j].Kind
		}
		return left.After(right)
	})

	if len(events) > 3 {
		events = events[:3]
	}
	ticket.RecentEvents = events
	return nil
}

func finalizeProjectedTicket(ticket *projectedTicket, board *projectedBoard) error {
	dependencyStates := make([]projectedDependency, 0, len(ticket.Dependencies))
	blockedReasons := make([]string, 0)

	for _, dependencyID := range ticket.Dependencies {
		dependency, ok := board.ticketsByID[dependencyID]
		if !ok {
			return fmt.Errorf("ticket %s depends on missing ticket %s", ticket.ID, dependencyID)
		}

		satisfied := dependency.Status == "done"
		dependencyStates = append(dependencyStates, projectedDependency{
			TicketID:  dependencyID,
			Status:    dependency.Status,
			Satisfied: satisfied,
		})
		if !satisfied {
			blockedReasons = appendUniqueString(blockedReasons, fmt.Sprintf("waiting on dependency %s", dependencyID))
		}
	}

	switch ticket.Status {
	case "done":
		blockedReasons = appendUniqueString(blockedReasons, "ticket is done")
	case "review":
		blockedReasons = appendUniqueString(blockedReasons, "ticket is in review")
	case "blocked":
		if len(ticket.BlockedBy) == 0 {
			blockedReasons = appendUniqueString(blockedReasons, "ticket status is blocked")
		}
		for _, blocker := range ticket.BlockedBy {
			trimmed := strings.TrimSpace(blocker)
			if trimmed != "" {
				blockedReasons = appendUniqueString(blockedReasons, "blocked by "+trimmed)
			}
		}
	case "in_progress":
		if ticket.WinningClaim == nil {
			blockedReasons = appendUniqueString(blockedReasons, "ticket status is in_progress")
		}
	}

	if ticket.WinningClaim != nil {
		blockedReasons = appendUniqueString(blockedReasons, fmt.Sprintf("active implementation claim held by %s", ticket.WinningClaim.ActorID))
	}

	ticket.DependencyStates = dependencyStates
	ticket.BlockedReasons = blockedReasons
	ticket.Ready = isActionableStatus(ticket.Status) && len(ticket.BlockedReasons) == 0
	ticket.LastActivityAt = latestActivityTime(ticket).Format(time.RFC3339)
	return nil
}

func latestActivityTime(ticket *projectedTicket) time.Time {
	latest := ticket.updatedAtTime
	for _, event := range ticket.RecentEvents {
		timestamp, err := parser.ParseUTCTimestamp(event.Timestamp)
		if err == nil && timestamp.After(latest) {
			latest = timestamp
		}
	}
	return latest
}

func writeTicketsByStatusIndex(root string, board *projectedBoard) error {
	return writeDerivedJSON(root, filepath.Join("indexes", "tickets_by_status.json"), buildTicketsByStatusIndex(board))
}

func buildTicketsByStatusIndex(board *projectedBoard) ticketsByStatusIndex {
	statuses := make(map[string][]projectedTicket, len(board.project.Statuses))
	for _, status := range board.project.Statuses {
		statuses[status] = make([]projectedTicket, 0)
	}

	for _, ticket := range board.tickets {
		statuses[ticket.Status] = append(statuses[ticket.Status], cloneProjectedTicket(ticket))
	}

	for status := range statuses {
		sortProjectedTickets(statuses[status], board.priorityRank)
	}

	return ticketsByStatusIndex{
		GeneratedAt: board.generatedAt.Format(time.RFC3339),
		Statuses:    statuses,
	}
}

func writeOpenClaimsIndex(root string, board *projectedBoard) error {
	return writeDerivedJSON(root, filepath.Join("indexes", "open_claims.json"), buildOpenClaimsIndex(board))
}

func buildOpenClaimsIndex(board *projectedBoard) openClaimsIndex {
	claims := make([]projectedClaim, 0)
	for _, ticket := range board.tickets {
		claims = append(claims, ticket.ActiveClaims...)
	}

	sort.Slice(claims, func(i, j int) bool {
		if claims[i].TicketID == claims[j].TicketID {
			left, leftErr := parser.ParseUTCTimestamp(claims[i].AcquiredAt)
			right, rightErr := parser.ParseUTCTimestamp(claims[j].AcquiredAt)
			if leftErr == nil && rightErr == nil {
				if left.Equal(right) {
					return claims[i].ActorID < claims[j].ActorID
				}
				return left.Before(right)
			}
			return claims[i].ActorID < claims[j].ActorID
		}
		return claims[i].TicketID < claims[j].TicketID
	})

	return openClaimsIndex{
		GeneratedAt: board.generatedAt.Format(time.RFC3339),
		Claims:      claims,
	}
}

func writeAgentPicklistIndex(root string, board *projectedBoard) error {
	return writeDerivedJSON(root, filepath.Join("indexes", "agent_picklist.json"), buildAgentPicklistIndex(board))
}

func buildAgentPicklistIndex(board *projectedBoard) agentPicklistIndex {
	readyUnclaimed := make([]agentPicklistTicket, 0)
	blockedNeedingHuman := make([]agentBlockedPicklist, 0)

	for _, ticket := range board.tickets {
		if ticket.Ready && ticket.WinningClaim == nil {
			readyUnclaimed = append(readyUnclaimed, agentPicklistTicket{
				ID:       ticket.ID,
				Priority: ticket.Priority,
				Title:    ticket.Title,
			})
		}

		if ticket.Status == "blocked" {
			reason := "ticket status is blocked"
			if len(ticket.BlockedReasons) > 0 {
				reason = ticket.BlockedReasons[0]
			}
			blockedNeedingHuman = append(blockedNeedingHuman, agentBlockedPicklist{
				ID:     ticket.ID,
				Reason: reason,
			})
		}
	}

	sort.Slice(readyUnclaimed, func(i, j int) bool {
		left := priorityIndex(board.priorityRank, readyUnclaimed[i].Priority)
		right := priorityIndex(board.priorityRank, readyUnclaimed[j].Priority)
		if left == right {
			return readyUnclaimed[i].ID < readyUnclaimed[j].ID
		}
		return left < right
	})
	sort.Slice(blockedNeedingHuman, func(i, j int) bool {
		return blockedNeedingHuman[i].ID < blockedNeedingHuman[j].ID
	})

	return agentPicklistIndex{
		GeneratedAt:         board.generatedAt.Format(time.RFC3339),
		ReadyUnclaimed:      readyUnclaimed,
		BlockedNeedingHuman: blockedNeedingHuman,
	}
}

func writeQueues(root string, board *projectedBoard) error {
	queues := buildQueueContents(board)
	if err := fsstore.WriteDerivedFile(root, filepath.Join("queues", "ready.txt"), queues.ready); err != nil {
		return err
	}
	if err := fsstore.WriteDerivedFile(root, filepath.Join("queues", "blocked.txt"), queues.blocked); err != nil {
		return err
	}
	if err := fsstore.WriteDerivedFile(root, filepath.Join("queues", "in_progress.txt"), queues.inProgress); err != nil {
		return err
	}

	return nil
}

type derivedQueueContents struct {
	ready      []byte
	blocked    []byte
	inProgress []byte
}

func buildQueueContents(board *projectedBoard) derivedQueueContents {
	readyLines := make([]string, 0)
	blockedLines := make([]string, 0)
	inProgressLines := make([]string, 0)

	for _, ticket := range board.tickets {
		if ticket.Ready && ticket.WinningClaim == nil {
			readyLines = append(readyLines, ticket.ID)
		}
		if ticket.WinningClaim != nil {
			inProgressLines = append(inProgressLines, fmt.Sprintf("%s\t%s", ticket.ID, ticket.WinningClaim.ActorID))
		}
		if isActionableStatus(ticket.Status) && !ticket.Ready && ticket.WinningClaim == nil && len(ticket.BlockedReasons) > 0 {
			blockedLines = append(blockedLines, fmt.Sprintf("%s\t%s", ticket.ID, ticket.BlockedReasons[0]))
		}
	}

	sort.Strings(readyLines)
	sort.Strings(blockedLines)
	sort.Strings(inProgressLines)

	return derivedQueueContents{
		ready:      lineOrEmpty(readyLines),
		blocked:    lineOrEmpty(blockedLines),
		inProgress: lineOrEmpty(inProgressLines),
	}
}

func renderTicket(ticket projectedTicket) string {
	lines := []string{
		"ticket: " + ticket.ID,
		"title: " + ticket.Title,
		"status: " + ticket.Status,
		"priority: " + ticket.Priority,
		"ready: " + yesNo(ticket.Ready),
		"updated_at: " + ticket.UpdatedAt,
		"last_activity_at: " + ticket.LastActivityAt,
	}

	if summary := strings.TrimSpace(strings.ReplaceAll(ticket.Summary, "\n", " ")); summary != "" {
		lines = append(lines, "summary: "+summary)
	}

	if len(ticket.DependencyStates) == 0 {
		lines = append(lines, "dependencies: none")
	} else {
		lines = append(lines, "dependencies:")
		for _, dependency := range ticket.DependencyStates {
			lines = append(lines, fmt.Sprintf("  - %s (%s)", dependency.TicketID, dependency.Status))
		}
	}

	if strings.TrimSpace(ticket.Parent) == "" {
		lines = append(lines, "parent: none")
	} else {
		lines = append(lines, "parent: "+ticket.Parent)
	}

	if len(ticket.Children) == 0 {
		lines = append(lines, "children: none")
	} else {
		lines = append(lines, "children:")
		for _, childID := range ticket.Children {
			lines = append(lines, "  - "+childID)
		}
	}

	if len(ticket.BlockedReasons) == 0 {
		lines = append(lines, "blocked reasons: none")
	} else {
		lines = append(lines, "blocked reasons:")
		for _, reason := range ticket.BlockedReasons {
			lines = append(lines, "  - "+reason)
		}
	}

	if ticket.WinningClaim == nil {
		lines = append(lines, "winning claim: none")
	} else {
		lines = append(lines, fmt.Sprintf("winning claim: %s (%s) until %s", ticket.WinningClaim.ActorID, ticket.WinningClaim.ActorType, ticket.WinningClaim.ExpiresAt))
	}
	lines = append(lines, "contested: "+yesNo(ticket.Contested))

	if len(ticket.ActiveClaims) == 0 {
		lines = append(lines, "active claims: none")
	} else {
		lines = append(lines, "active claims:")
		for _, claim := range ticket.ActiveClaims {
			label := ""
			if claim.Winning {
				label = " [winning]"
			}
			lines = append(lines, fmt.Sprintf("  - %s (%s)%s intents=%s expires=%s", claim.ActorID, claim.ActorType, label, strings.Join(claim.Intent, ","), claim.ExpiresAt))
		}
	}

	lines = append(lines,
		"docs:",
		"  - "+ticket.DocPaths.Ticket,
		"  - "+ticket.DocPaths.Spec,
		"  - "+ticket.DocPaths.Plan,
		"  - "+ticket.DocPaths.Result,
	)

	if len(ticket.RecentEvents) == 0 {
		lines = append(lines, "recent events: none")
	} else {
		lines = append(lines, "recent events:")
		for _, event := range ticket.RecentEvents {
			lines = append(lines, fmt.Sprintf("  - %s %s by %s: %s", event.Timestamp, event.Kind, event.ActorID, event.Summary))
		}
	}

	return strings.Join(lines, "\n") + "\n"
}

func writeDerivedJSON(root string, relPath string, value any) error {
	data, err := marshalDerivedJSON(value, relPath)
	if err != nil {
		return err
	}
	return fsstore.WriteDerivedFile(root, relPath, data)
}

func marshalDerivedJSON(value any, relPath string) ([]byte, error) {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal %s: %w", relPath, err)
	}
	data = append(data, '\n')
	return data, nil
}

func lineOrEmpty(lines []string) []byte {
	if len(lines) == 0 {
		return []byte{}
	}
	return []byte(strings.Join(lines, "\n") + "\n")
}

func cloneProjectedTicket(ticket *projectedTicket) projectedTicket {
	cloned := *ticket
	cloned.Dependencies = append([]string(nil), ticket.Dependencies...)
	cloned.BlockedReasons = append([]string(nil), ticket.BlockedReasons...)
	cloned.ActiveClaims = append([]projectedClaim(nil), ticket.ActiveClaims...)
	if ticket.WinningClaim != nil {
		copyClaim := *ticket.WinningClaim
		cloned.WinningClaim = &copyClaim
	}
	return cloned
}

func sortProjectedTickets(tickets []projectedTicket, priorityRank map[string]int) {
	sort.Slice(tickets, func(i, j int) bool {
		left := priorityIndex(priorityRank, tickets[i].Priority)
		right := priorityIndex(priorityRank, tickets[j].Priority)
		if left == right {
			return tickets[i].ID < tickets[j].ID
		}
		return left < right
	})
}

func priorityIndex(priorityRank map[string]int, priority string) int {
	if idx, ok := priorityRank[priority]; ok {
		return idx
	}
	return len(priorityRank) + 1
}

func yesNo(value bool) string {
	if value {
		return "yes"
	}
	return "no"
}

func appendUniqueString(values []string, value string) []string {
	for _, existing := range values {
		if existing == value {
			return values
		}
	}
	return append(values, value)
}

func isActionableStatus(status string) bool {
	return status == "backlog" || status == "ready"
}

func normalizeTicketRefForDisplay(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return ""
	}

	normalized := strings.ReplaceAll(trimmed, "\\", "/")
	cleaned := path.Clean(normalized)
	return strings.TrimPrefix(cleaned, "./")
}
