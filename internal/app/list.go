package app

import (
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"
	"text/tabwriter"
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

	return renderTicketList(stdout, absRoot, tickets, format)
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

type listJSONOutput struct {
	Tickets []listJSONTicket `json:"tickets"`
}

type listJSONTicket struct {
	ID                string   `json:"id"`
	Title             string   `json:"title"`
	Status            string   `json:"status"`
	Priority          string   `json:"priority"`
	Ready             bool     `json:"ready"`
	BlockedReasons    []string `json:"blocked_reasons"`
	Dependencies      []string `json:"dependencies"`
	Parent            string   `json:"parent"`
	Children          []string `json:"children"`
	WinningClaimActor string   `json:"winning_claim_actor"`
	Contested         bool     `json:"contested"`
	Path              string   `json:"path"`
}

func renderTicketList(stdout io.Writer, root string, tickets []*projectedTicket, format string) error {
	switch format {
	case "table":
		return renderTicketListTable(stdout, tickets)
	case "json":
		return renderTicketListJSON(stdout, root, tickets)
	case "paths":
		return renderTicketListPaths(stdout, root, tickets, "\n")
	case "paths0":
		return renderTicketListPaths(stdout, root, tickets, "\x00")
	default:
		return fmt.Errorf("unsupported list format %q", format)
	}
}

func renderTicketListTable(stdout io.Writer, tickets []*projectedTicket) error {
	writer := tabwriter.NewWriter(stdout, 0, 4, 2, ' ', 0)
	if _, err := fmt.Fprintln(writer, "ID\tSTATUS\tPRIORITY\tREADY\tCLAIM\tTITLE"); err != nil {
		return err
	}
	for _, ticket := range tickets {
		claimActor := "-"
		if ticket.WinningClaim != nil {
			claimActor = ticket.WinningClaim.ActorID
		}
		if _, err := fmt.Fprintf(writer, "%s\t%s\t%s\t%s\t%s\t%s\n",
			ticket.ID,
			ticket.Status,
			ticket.Priority,
			yesNo(ticket.Ready),
			singleLineListValue(claimActor),
			singleLineListValue(ticket.Title),
		); err != nil {
			return err
		}
	}
	return writer.Flush()
}

func renderTicketListJSON(stdout io.Writer, root string, tickets []*projectedTicket) error {
	items := make([]listJSONTicket, 0, len(tickets))
	for _, ticket := range tickets {
		claimActor := ""
		if ticket.WinningClaim != nil {
			claimActor = ticket.WinningClaim.ActorID
		}
		items = append(items, listJSONTicket{
			ID:                ticket.ID,
			Title:             ticket.Title,
			Status:            ticket.Status,
			Priority:          ticket.Priority,
			Ready:             ticket.Ready,
			BlockedReasons:    append([]string{}, ticket.BlockedReasons...),
			Dependencies:      append([]string{}, ticket.Dependencies...),
			Parent:            ticket.Parent,
			Children:          append([]string{}, ticket.Children...),
			WinningClaimActor: claimActor,
			Contested:         ticket.Contested,
			Path:              filepath.Join(root, "tickets", ticket.ID),
		})
	}

	encoder := json.NewEncoder(stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(listJSONOutput{Tickets: items})
}

func renderTicketListPaths(stdout io.Writer, root string, tickets []*projectedTicket, separator string) error {
	for _, ticket := range tickets {
		if _, err := io.WriteString(stdout, filepath.Join(root, "tickets", ticket.ID)+separator); err != nil {
			return err
		}
	}
	return nil
}

func singleLineListValue(value string) string {
	return strings.Join(strings.Fields(value), " ")
}
