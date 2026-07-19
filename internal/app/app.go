package app

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/chromeragnarok/workboard/internal/cli"
	"github.com/chromeragnarok/workboard/internal/fsstore"
	"github.com/chromeragnarok/workboard/internal/model"
	"github.com/chromeragnarok/workboard/internal/parser"
	workboardtemplates "github.com/chromeragnarok/workboard/internal/templates"
	"github.com/chromeragnarok/workboard/internal/validate"
	workboardversion "github.com/chromeragnarok/workboard/internal/version"
)

func Run(args []string, stdout io.Writer, stderr io.Writer) int {
	return RunWithResolvedVersionAndIO(args, os.Stdin, stdout, stderr, workboardversion.Current())
}

func RunWithIO(args []string, stdin io.Reader, stdout io.Writer, stderr io.Writer) int {
	return RunWithResolvedVersionAndIO(args, stdin, stdout, stderr, workboardversion.Current())
}

func RunWithResolvedVersion(args []string, stdout io.Writer, stderr io.Writer, resolvedVersion string) int {
	return RunWithResolvedVersionAndIO(args, os.Stdin, stdout, stderr, resolvedVersion)
}

func RunWithResolvedVersionAndIO(args []string, stdin io.Reader, stdout io.Writer, stderr io.Writer, resolvedVersion string) int {
	command, err := cli.Parse(args)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	switch command.Name {
	case cli.CommandClaim:
		actorID, err := resolveActorID(command.ActorID)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if err := runClaim(command.Path, command.TicketID, actorID, command.ActorType, command.TTLMinutes, command.Intents, stdout, stderr); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	case cli.CommandDoctor:
		exitCode, err := runDoctor(command.Path, stdout, stderr)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return exitCode
	case cli.CommandEvent:
		actorID, err := resolveActorID(command.ActorID)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if err := runEvent(command.Path, command.TicketID, actorID, command.ActorType, command.EventKind, command.Summary, command.PayloadEntries, stdout, stderr); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	case cli.CommandInit:
		if err := runInit(command.Path, stdout, stderr); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	case cli.CommandEdit:
		if err := runEdit(command.Path, command.TicketID, command.Dependencies, command.ParentTicketID, command.ClearParent, stdout, stderr); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	case cli.CommandHelp:
		printHelp(stdout, resolvedVersion)
		return 0
	case cli.CommandIndex:
		if err := runIndex(command.Path, stdout, stderr); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	case cli.CommandList:
		if err := runList(command.Path, listFilter{
			status:       command.ListStatus,
			priority:     command.ListPriority,
			unclaimed:    command.ListUnclaimed,
			dependsOn:    command.ListDependsOn,
			descendantOf: command.ListDescendantOf,
		}, command.ListFormat, stdout); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	case cli.CommandNew:
		if err := runNew(command.Path, command.Title, command.Priority, command.Dependencies, command.ParentTicketID, stdout, stderr); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	case cli.CommandReconcile:
		if err := runReconcile(command.Path, stdout, stderr); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	case cli.CommandRenew:
		actorID, err := resolveActorID(command.ActorID)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if err := runRenew(command.Path, command.TicketID, actorID, command.TTLMinutes, stdout, stderr); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	case cli.CommandRelease:
		actorID, err := resolveActorID(command.ActorID)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if err := runRelease(command.Path, command.TicketID, actorID, stdout, stderr); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	case cli.CommandShow:
		if err := runShow(command.Path, command.TicketID, stdout, stderr); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	case cli.CommandSkill:
		if err := runSkill(stdin, stdout); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	case cli.CommandValidate:
		if err := runValidate(command.Path, stdout, stderr); err != nil {
			return 1
		}
		return 0
	case cli.CommandVersion:
		fmt.Fprintln(stdout, resolvedVersion)
		return 0
	default:
		fmt.Fprintf(stderr, "unknown command %q\n", command.Name)
		return 2
	}
}

func printHelp(stdout io.Writer, resolvedVersion string) {
	fmt.Fprintln(stdout, resolvedVersion)
	fmt.Fprintln(stdout)
	fmt.Fprintln(stdout, cli.HelpText())
}

func runInit(root string, stdout io.Writer, stderr io.Writer) error {
	absRoot, err := resolveBoardRoot(root)
	if err != nil {
		return err
	}

	files, err := workboardtemplates.ScaffoldFiles(filepath.Base(absRoot))
	if err != nil {
		return err
	}

	if err := fsstore.InitBoard(absRoot, files); err != nil {
		return err
	}

	fmt.Fprintf(stdout, "initialized workboard at %s\n", absRoot)
	return nil
}

func runValidate(root string, stdout io.Writer, stderr io.Writer) error {
	resolvedRoot, err := resolveBoardRoot(root)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return err
	}

	problems, err := validate.Root(resolvedRoot)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return err
	}
	if len(problems) == 0 {
		fmt.Fprintln(stdout, "validation ok")
		return nil
	}

	sort.Slice(problems, func(i, j int) bool {
		if problems[i].Path == problems[j].Path {
			return problems[i].Message < problems[j].Message
		}
		return problems[i].Path < problems[j].Path
	})

	for _, problem := range problems {
		fmt.Fprintf(stderr, "%s: %s\n", problem.Path, problem.Message)
	}
	return fmt.Errorf("validation failed")
}

func runNew(root string, title string, priority string, dependencies []string, parentTicketID string, stdout io.Writer, stderr io.Writer) error {
	absRoot, err := resolveBoardRoot(root)
	if err != nil {
		return err
	}

	project, err := loadProjectConfig(absRoot)
	if err != nil {
		return err
	}

	if priority == "" {
		priority = "P2"
	}
	if !contains(project.Priorities, priority) {
		return fmt.Errorf("unknown priority %q", priority)
	}

	tickets, err := loadTicketFrontmatters(absRoot)
	if err != nil {
		return err
	}

	ticketID, err := fsstore.NextTicketID(absRoot)
	if err != nil {
		return err
	}

	dependencies = model.NormalizeDependencies(dependencies)
	if err := validateDependencies(ticketID, dependencies, tickets); err != nil {
		return err
	}
	parentTicketID = strings.TrimSpace(parentTicketID)
	if err := validateParent(ticketID, parentTicketID, tickets); err != nil {
		return err
	}

	graph := dependencyGraph(tickets)
	graph[ticketID] = dependencies
	if err := validateDependencyGraph(graph); err != nil {
		return err
	}

	timestamp := time.Now().UTC().Format(time.RFC3339)
	ticketDir, err := fsstore.CreateTicket(absRoot, ticketID, workboardtemplates.TicketFiles(workboardtemplates.TicketScaffoldData{
		TicketID:     ticketID,
		Title:        title,
		Priority:     priority,
		Requester:    "human-requester",
		Timestamp:    timestamp,
		Dependencies: dependencies,
		Parent:       parentTicketID,
	}))
	if err != nil {
		return err
	}
	if err := syncParentChildren(absRoot, tickets, ticketID, "", parentTicketID, timestamp); err != nil {
		return err
	}

	fmt.Fprintf(stdout, "created ticket %s at %s\n", ticketID, ticketDir)
	return nil
}

func runEdit(root string, ticketID string, dependencies []string, parentTicketID string, clearParent bool, stdout io.Writer, stderr io.Writer) error {
	absRoot, err := resolveBoardRoot(root)
	if err != nil {
		return err
	}

	tickets, err := loadTicketFrontmatters(absRoot)
	if err != nil {
		return err
	}

	frontmatter, exists := tickets[ticketID]
	if !exists {
		return fmt.Errorf("ticket %q does not exist", ticketID)
	}

	dependencies = model.NormalizeDependencies(dependencies)
	if err := validateDependencies(ticketID, dependencies, tickets); err != nil {
		return err
	}
	parentTicketID = strings.TrimSpace(parentTicketID)
	nextParentID := strings.TrimSpace(frontmatter.Parent)
	if clearParent {
		nextParentID = ""
	} else if parentTicketID != "" {
		nextParentID = parentTicketID
	}
	if err := validateParent(ticketID, nextParentID, tickets); err != nil {
		return err
	}

	graph := dependencyGraph(tickets)
	graph[ticketID] = dependencies
	if err := validateDependencyGraph(graph); err != nil {
		return err
	}

	body, err := loadTicketBody(absRoot, ticketID)
	if err != nil {
		return err
	}

	timestamp := time.Now().UTC().Format(time.RFC3339)
	previousParentID := strings.TrimSpace(frontmatter.Parent)
	frontmatter.Dependencies = dependencies
	frontmatter.Parent = nextParentID
	frontmatter.UpdatedAt = timestamp
	if err := fsstore.WriteTicketMarkdown(absRoot, ticketID, workboardtemplates.RenderTicketMarkdown(frontmatter, body)); err != nil {
		return err
	}
	tickets[ticketID] = frontmatter
	if err := syncParentChildren(absRoot, tickets, ticketID, previousParentID, nextParentID, timestamp); err != nil {
		return err
	}

	fmt.Fprintf(stdout, "updated ticket %s at %s\n", ticketID, fsstore.TicketMarkdownPath(absRoot, ticketID))
	return nil
}

func loadProjectConfig(root string) (model.ProjectConfig, error) {
	data, err := os.ReadFile(filepath.Join(root, "project.yaml"))
	if err != nil {
		return model.ProjectConfig{}, fmt.Errorf("read project config: %w", err)
	}

	var project model.ProjectConfig
	if err := parser.UnmarshalYAMLStrict(data, &project); err != nil {
		return model.ProjectConfig{}, fmt.Errorf("parse project config: %w", err)
	}

	return project, nil
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func resolveBoardRoot(root string) (string, error) {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("resolve path: %w", err)
	}

	redirectPath := filepath.Join(absRoot, ".workboard")
	data, err := os.ReadFile(redirectPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return absRoot, nil
		}
		return "", fmt.Errorf("read %s: %w", redirectPath, err)
	}

	target := strings.TrimSpace(string(data))
	if target == "" {
		return "", fmt.Errorf(".workboard must not be empty")
	}
	if strings.ContainsAny(target, "\r\n") {
		return "", fmt.Errorf(".workboard must contain exactly one path")
	}

	if filepath.IsAbs(target) {
		return filepath.Clean(target), nil
	}
	return filepath.Clean(filepath.Join(absRoot, target)), nil
}

func loadTicketFrontmatters(root string) (map[string]model.TicketFrontmatter, error) {
	ticketDirs, err := fsstore.ListTicketDirs(root)
	if err != nil {
		return nil, err
	}

	tickets := make(map[string]model.TicketFrontmatter, len(ticketDirs))
	for _, ticketDir := range ticketDirs {
		data, err := os.ReadFile(filepath.Join(root, ticketDir, "ticket.md"))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", filepath.Join(ticketDir, "ticket.md"), err)
		}

		ticket, err := parser.ParseTicket(data)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", filepath.Join(ticketDir, "ticket.md"), err)
		}

		if _, exists := tickets[ticket.Frontmatter.ID]; exists {
			return nil, fmt.Errorf("duplicate ticket id %q", ticket.Frontmatter.ID)
		}
		tickets[ticket.Frontmatter.ID] = ticket.Frontmatter
	}

	return tickets, nil
}

func loadTicketBody(root string, ticketID string) (string, error) {
	data, err := fsstore.ReadTicketMarkdown(root, ticketID)
	if err != nil {
		return "", err
	}

	_, body, err := parser.SplitFrontmatter(data)
	if err != nil {
		return "", fmt.Errorf("parse ticket %s frontmatter: %w", ticketID, err)
	}
	return body, nil
}

func validateDependencies(ticketID string, dependencies []string, tickets map[string]model.TicketFrontmatter) error {
	for _, dependency := range dependencies {
		if _, exists := tickets[dependency]; !exists {
			return fmt.Errorf("dependency ticket %q does not exist", dependency)
		}
	}

	return nil
}

func validateParent(ticketID string, parentTicketID string, tickets map[string]model.TicketFrontmatter) error {
	if parentTicketID == "" {
		return nil
	}
	if _, exists := tickets[parentTicketID]; !exists {
		return fmt.Errorf("parent ticket %q does not exist", parentTicketID)
	}

	graph := parentGraph(tickets)
	graph[ticketID] = parentTicketID
	cyclicTickets := model.TicketsInParentCycles(graph)
	if len(cyclicTickets) > 0 {
		return fmt.Errorf("parent cycle detected involving %s", cyclicTickets[0])
	}

	return nil
}

func dependencyGraph(tickets map[string]model.TicketFrontmatter) map[string][]string {
	graph := make(map[string][]string, len(tickets))
	for ticketID, ticket := range tickets {
		graph[ticketID] = model.NormalizeDependencies(ticket.Dependencies)
	}
	return graph
}

func validateDependencyGraph(graph map[string][]string) error {
	cyclicTickets := model.TicketsInDependencyCycles(graph)
	if len(cyclicTickets) > 0 {
		return fmt.Errorf("dependency cycle detected involving %s", cyclicTickets[0])
	}
	return nil
}

func parentGraph(tickets map[string]model.TicketFrontmatter) map[string]string {
	graph := make(map[string]string, len(tickets))
	for ticketID, ticket := range tickets {
		graph[ticketID] = strings.TrimSpace(ticket.Parent)
	}
	return graph
}

func syncParentChildren(root string, tickets map[string]model.TicketFrontmatter, childID string, previousParentID string, nextParentID string, timestamp string) error {
	if previousParentID == nextParentID {
		return nil
	}
	if previousParentID != "" {
		if err := updateParentChildren(root, tickets, previousParentID, childID, false, timestamp); err != nil {
			return err
		}
	}
	if nextParentID != "" {
		if err := updateParentChildren(root, tickets, nextParentID, childID, true, timestamp); err != nil {
			return err
		}
	}
	return nil
}

func updateParentChildren(root string, tickets map[string]model.TicketFrontmatter, parentTicketID string, childID string, add bool, timestamp string) error {
	parent, exists := tickets[parentTicketID]
	if !exists {
		return fmt.Errorf("parent ticket %q does not exist", parentTicketID)
	}

	body, err := loadTicketBody(root, parentTicketID)
	if err != nil {
		return err
	}

	if add {
		parent.Children = model.NormalizeChildren(append(parent.Children, childID))
	} else {
		children := make([]string, 0, len(parent.Children))
		for _, currentChildID := range parent.Children {
			if strings.TrimSpace(currentChildID) == childID {
				continue
			}
			children = append(children, currentChildID)
		}
		parent.Children = model.NormalizeChildren(children)
	}
	parent.UpdatedAt = timestamp

	if err := fsstore.WriteTicketMarkdown(root, parentTicketID, workboardtemplates.RenderTicketMarkdown(parent, body)); err != nil {
		return err
	}
	tickets[parentTicketID] = parent
	return nil
}
