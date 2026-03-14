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
)

func Run(args []string, stdout io.Writer, stderr io.Writer) int {
	command, err := cli.Parse(args)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	switch command.Name {
	case cli.CommandInit:
		if err := runInit(command.Path, stdout, stderr); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	case cli.CommandNew:
		if err := runNew(command.Path, command.Title, command.Priority, stdout, stderr); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	case cli.CommandSkill:
		if err := runSkill(stdout); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	case cli.CommandValidate:
		if err := runValidate(command.Path, stdout, stderr); err != nil {
			return 1
		}
		return 0
	default:
		fmt.Fprintf(stderr, "unknown command %q\n", command.Name)
		return 2
	}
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

func runNew(root string, title string, priority string, stdout io.Writer, stderr io.Writer) error {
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

	ticketID, err := fsstore.NextTicketID(absRoot)
	if err != nil {
		return err
	}

	timestamp := time.Now().UTC().Format(time.RFC3339)
	ticketDir, err := fsstore.CreateTicket(absRoot, ticketID, workboardtemplates.TicketFiles(workboardtemplates.TicketScaffoldData{
		TicketID:  ticketID,
		Title:     title,
		Priority:  priority,
		Requester: "human-requester",
		Timestamp: timestamp,
	}))
	if err != nil {
		return err
	}

	fmt.Fprintf(stdout, "created ticket %s at %s\n", ticketID, ticketDir)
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
