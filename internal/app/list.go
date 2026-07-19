package app

import (
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"time"
)

type listFilter struct {
	status       string
	priority     string
	unclaimed    bool
	dependsOn    string
	descendantOf string
}

func runList(root string, filter listFilter, format string, stdout io.Writer) error {
	absRoot, err := resolveBoardRoot(root)
	if err != nil {
		return err
	}

	board, err := projectBoard(absRoot, time.Now().UTC())
	if err != nil {
		return err
	}
	if err := validateListFilter(board, filter); err != nil {
		return err
	}

	tickets := filterProjectedTickets(board, filter)
	sort.Slice(tickets, func(i, j int) bool {
		left := priorityIndex(board.priorityRank, tickets[i].Priority)
		right := priorityIndex(board.priorityRank, tickets[j].Priority)
		if left == right {
			return tickets[i].ID < tickets[j].ID
		}
		return left < right
	})

	switch format {
	case "paths":
		for _, ticket := range tickets {
			fmt.Fprintln(stdout, filepath.Join(absRoot, "tickets", ticket.ID))
		}
		return nil
	default:
		return fmt.Errorf("unsupported list format %q", format)
	}
}

func validateListFilter(board *projectedBoard, filter listFilter) error {
	if filter.status != "" && !contains(board.project.Statuses, filter.status) {
		return fmt.Errorf("unknown status %q", filter.status)
	}
	if filter.priority != "" && !contains(board.project.Priorities, filter.priority) {
		return fmt.Errorf("unknown priority %q", filter.priority)
	}
	if filter.dependsOn != "" {
		if _, exists := board.ticketsByID[filter.dependsOn]; !exists {
			return fmt.Errorf("dependency ticket %q does not exist", filter.dependsOn)
		}
	}
	if filter.descendantOf != "" {
		if _, exists := board.ticketsByID[filter.descendantOf]; !exists {
			return fmt.Errorf("ancestor ticket %q does not exist", filter.descendantOf)
		}
	}
	return nil
}

func filterProjectedTickets(board *projectedBoard, filter listFilter) []*projectedTicket {
	tickets := make([]*projectedTicket, 0, len(board.tickets))
	for _, ticket := range board.tickets {
		if filter.status != "" && ticket.Status != filter.status {
			continue
		}
		if filter.priority != "" && ticket.Priority != filter.priority {
			continue
		}
		if filter.unclaimed && ticket.WinningClaim != nil {
			continue
		}
		if filter.dependsOn != "" && !contains(ticket.Dependencies, filter.dependsOn) {
			continue
		}
		if filter.descendantOf != "" && !isDescendantOf(ticket, filter.descendantOf, board.ticketsByID) {
			continue
		}
		tickets = append(tickets, ticket)
	}
	return tickets
}

func isDescendantOf(ticket *projectedTicket, ancestorID string, ticketsByID map[string]*projectedTicket) bool {
	seen := make(map[string]bool)
	parentID := ticket.Parent
	for parentID != "" && !seen[parentID] {
		if parentID == ancestorID {
			return true
		}
		seen[parentID] = true
		parent, exists := ticketsByID[parentID]
		if !exists {
			return false
		}
		parentID = parent.Parent
	}
	return false
}
