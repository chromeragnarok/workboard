package app_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/chromeragnarok/workboard/internal/app"
	"github.com/chromeragnarok/workboard/internal/model"
	"github.com/chromeragnarok/workboard/internal/parser"
)

func TestInitCreatesScaffold(t *testing.T) {
	root := t.TempDir()

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := app.Run([]string{"init", root}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected init to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	expectedDirs := []string{
		"agents",
		"tickets",
		"indexes",
		"queues",
		"templates",
	}

	for _, rel := range expectedDirs {
		info, err := os.Stat(filepath.Join(root, rel))
		if err != nil {
			t.Fatalf("expected %s to exist: %v", rel, err)
		}
		if !info.IsDir() {
			t.Fatalf("expected %s to be a directory", rel)
		}
	}

	expectedFiles := []string{
		"project.yaml",
		filepath.Join("templates", "ticket.md"),
		filepath.Join("templates", "spec.md"),
		filepath.Join("templates", "plan.md"),
		filepath.Join("templates", "result.md"),
		filepath.Join("templates", "agent.yaml"),
	}

	for _, rel := range expectedFiles {
		if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
			t.Fatalf("expected %s to exist: %v", rel, err)
		}
	}

	projectConfig, err := os.ReadFile(filepath.Join(root, "project.yaml"))
	if err != nil {
		t.Fatalf("read project.yaml: %v", err)
	}

	projectText := string(projectConfig)
	for _, expected := range []string{"backlog", "ready", "in_progress", "review", "blocked", "done", "P0", "P1", "P2", "P3"} {
		if !strings.Contains(projectText, expected) {
			t.Fatalf("expected project.yaml to contain %q", expected)
		}
	}
}

func TestInitRefusesToOverwriteCanonicalFiles(t *testing.T) {
	root := t.TempDir()

	projectPath := filepath.Join(root, "project.yaml")
	if err := os.WriteFile(projectPath, []byte("keep: true\n"), 0o644); err != nil {
		t.Fatalf("seed project.yaml: %v", err)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := app.Run([]string{"init", root}, &stdout, &stderr)
	if exitCode == 0 {
		t.Fatalf("expected init to fail when canonical files already exist")
	}

	contents, err := os.ReadFile(projectPath)
	if err != nil {
		t.Fatalf("read project.yaml: %v", err)
	}
	if string(contents) != "keep: true\n" {
		t.Fatalf("expected project.yaml contents to be preserved, got %q", string(contents))
	}
}

func TestNewCreatesFirstTicketScaffold(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := app.Run([]string{"new", root, "Add passwordless email login"}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected new to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	ticketDir := filepath.Join(root, "tickets", "T-0001")
	for _, rel := range []string{"ticket.md", "spec.md", "plan.md", "result.md"} {
		if _, err := os.Stat(filepath.Join(ticketDir, rel)); err != nil {
			t.Fatalf("expected %s to exist: %v", rel, err)
		}
	}
	for _, rel := range []string{"claims", "events"} {
		info, err := os.Stat(filepath.Join(ticketDir, rel))
		if err != nil {
			t.Fatalf("expected %s to exist: %v", rel, err)
		}
		if !info.IsDir() {
			t.Fatalf("expected %s to be a directory", rel)
		}
	}

	ticketData, err := os.ReadFile(filepath.Join(ticketDir, "ticket.md"))
	if err != nil {
		t.Fatalf("read ticket.md: %v", err)
	}

	ticket, err := parser.ParseTicket(ticketData)
	if err != nil {
		t.Fatalf("parse ticket.md: %v", err)
	}

	if ticket.Frontmatter.ID != "T-0001" {
		t.Fatalf("expected first ticket id to be T-0001, got %q", ticket.Frontmatter.ID)
	}
	if ticket.Frontmatter.Title != "Add passwordless email login" {
		t.Fatalf("expected ticket title to be preserved, got %q", ticket.Frontmatter.Title)
	}
	if ticket.Frontmatter.Status != "backlog" {
		t.Fatalf("expected default status backlog, got %q", ticket.Frontmatter.Status)
	}
	if ticket.Frontmatter.Priority != "P2" {
		t.Fatalf("expected default priority P2, got %q", ticket.Frontmatter.Priority)
	}
	if ticket.Frontmatter.Requester != "human-requester" {
		t.Fatalf("expected default requester human-requester, got %q", ticket.Frontmatter.Requester)
	}
	if _, err := parser.ParseUTCTimestamp(ticket.Frontmatter.CreatedAt); err != nil {
		t.Fatalf("expected created_at to be RFC3339 UTC: %v", err)
	}
	if _, err := parser.ParseUTCTimestamp(ticket.Frontmatter.UpdatedAt); err != nil {
		t.Fatalf("expected updated_at to be RFC3339 UTC: %v", err)
	}

	if !strings.Contains(stdout.String(), "T-0001") {
		t.Fatalf("expected success output to mention T-0001, got %q", stdout.String())
	}
}

func TestNewIncrementsTicketIDs(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}

	if code := app.Run([]string{"new", root, "First ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected first new to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Second ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected second new to succeed, got %d", code)
	}

	secondTicketData, err := os.ReadFile(filepath.Join(root, "tickets", "T-0002", "ticket.md"))
	if err != nil {
		t.Fatalf("read T-0002 ticket.md: %v", err)
	}

	secondTicket, err := parser.ParseTicket(secondTicketData)
	if err != nil {
		t.Fatalf("parse T-0002 ticket.md: %v", err)
	}

	if secondTicket.Frontmatter.ID != "T-0002" {
		t.Fatalf("expected second ticket id to be T-0002, got %q", secondTicket.Frontmatter.ID)
	}
	if secondTicket.Frontmatter.Title != "Second ticket" {
		t.Fatalf("expected second ticket title to be preserved, got %q", secondTicket.Frontmatter.Title)
	}
}

func TestNewHonorsPriorityOverrideAndCreatedTicketValidates(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}

	if code := app.Run([]string{"new", root, "Ship the CLI", "--priority", "P1"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}

	ticketData, err := os.ReadFile(filepath.Join(root, "tickets", "T-0001", "ticket.md"))
	if err != nil {
		t.Fatalf("read ticket.md: %v", err)
	}

	ticket, err := parser.ParseTicket(ticketData)
	if err != nil {
		t.Fatalf("parse ticket.md: %v", err)
	}
	if ticket.Frontmatter.Priority != "P1" {
		t.Fatalf("expected overridden priority P1, got %q", ticket.Frontmatter.Priority)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"validate", root}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected validate to accept created ticket, got exit code %d stderr=%q", exitCode, stderr.String())
	}
}

func TestNewWritesNormalizedDependencies(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}

	for _, title := range []string{"First dependency", "Second dependency"} {
		if code := app.Run([]string{"new", root, title}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
			t.Fatalf("expected dependency ticket creation to succeed, got %d", code)
		}
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{
		"new",
		root,
		"Blocked ticket",
		"--depends-on", "T-0002",
		"--depends-on", "T-0001",
		"--depends-on", "T-0002",
	}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected new with dependencies to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	ticket := mustParseTicket(t, filepath.Join(root, "tickets", "T-0003", "ticket.md"))
	if got, want := strings.Join(ticket.Frontmatter.Dependencies, ","), "T-0001,T-0002"; got != want {
		t.Fatalf("expected normalized dependencies %q, got %q", want, got)
	}
}

func TestNewRejectsMissingDependency(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"new", root, "Blocked ticket", "--depends-on", "T-9999"}, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("expected new to fail for missing dependency, got exit code %d", exitCode)
	}
	if !strings.Contains(stderr.String(), `dependency ticket "T-9999" does not exist`) {
		t.Fatalf("expected missing dependency error, got %q", stderr.String())
	}
	if _, err := os.Stat(filepath.Join(root, "tickets", "T-0001")); !os.IsNotExist(err) {
		t.Fatalf("expected ticket directory not to be created, stat err=%v", err)
	}
}

func TestNewRejectsDependencyCycle(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "First ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected first ticket creation to succeed, got %d", code)
	}

	replaceInFile(t, filepath.Join(root, "tickets", "T-0001", "ticket.md"), "dependencies: []", "dependencies: [T-0002]")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"new", root, "Second ticket", "--depends-on", "T-0001"}, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("expected new to fail for dependency cycle, got exit code %d", exitCode)
	}
	if !strings.Contains(stderr.String(), "dependency cycle detected") {
		t.Fatalf("expected cycle error, got %q", stderr.String())
	}
	if _, err := os.Stat(filepath.Join(root, "tickets", "T-0002")); !os.IsNotExist(err) {
		t.Fatalf("expected cycle to prevent ticket creation, stat err=%v", err)
	}
}

func TestNewWritesParentAndUpdatesChildren(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Parent ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected parent ticket creation to succeed, got %d", code)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"new", root, "Child ticket", "--parent", "T-0001"}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected child ticket creation to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	child := mustParseTicket(t, filepath.Join(root, "tickets", "T-0002", "ticket.md"))
	if got, want := child.Frontmatter.Parent, "T-0001"; got != want {
		t.Fatalf("expected child parent %q, got %q", want, got)
	}

	parent := mustParseTicket(t, filepath.Join(root, "tickets", "T-0001", "ticket.md"))
	if got, want := strings.Join(parent.Frontmatter.Children, ","), "T-0002"; got != want {
		t.Fatalf("expected parent children %q, got %q", want, got)
	}
}

func TestNewRejectsMissingParent(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"new", root, "Child ticket", "--parent", "T-9999"}, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("expected new to fail for missing parent, got exit code %d", exitCode)
	}
	if !strings.Contains(stderr.String(), `parent ticket "T-9999" does not exist`) {
		t.Fatalf("expected missing parent error, got %q", stderr.String())
	}
	if _, err := os.Stat(filepath.Join(root, "tickets", "T-0001")); !os.IsNotExist(err) {
		t.Fatalf("expected ticket directory not to be created, stat err=%v", err)
	}
}

func TestEditReplacesDependenciesAndUpdatesTimestamp(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}

	for _, title := range []string{"First dependency", "Second dependency", "Target ticket"} {
		if code := app.Run([]string{"new", root, title}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
			t.Fatalf("expected ticket creation to succeed, got %d", code)
		}
	}

	targetPath := filepath.Join(root, "tickets", "T-0003", "ticket.md")
	replaceInFile(t, targetPath, "updated_at: "+mustParseTicket(t, targetPath).Frontmatter.UpdatedAt, "updated_at: 2026-03-12T18:00:00Z")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{
		"edit",
		root,
		"T-0003",
		"--depends-on", "T-0002",
		"--depends-on", "T-0001",
		"--depends-on", "T-0002",
	}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected edit to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	ticket := mustParseTicket(t, targetPath)
	if got, want := strings.Join(ticket.Frontmatter.Dependencies, ","), "T-0001,T-0002"; got != want {
		t.Fatalf("expected normalized dependencies %q, got %q", want, got)
	}
	if ticket.Frontmatter.UpdatedAt == "2026-03-12T18:00:00Z" {
		t.Fatalf("expected updated_at to change after edit")
	}
}

func TestEditRejectsMissingDependency(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Target ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected ticket creation to succeed, got %d", code)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"edit", root, "T-0001", "--depends-on", "T-9999"}, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("expected edit to fail for missing dependency, got exit code %d", exitCode)
	}
	if !strings.Contains(stderr.String(), `dependency ticket "T-9999" does not exist`) {
		t.Fatalf("expected missing dependency error, got %q", stderr.String())
	}

	ticket := mustParseTicket(t, filepath.Join(root, "tickets", "T-0001", "ticket.md"))
	if len(ticket.Frontmatter.Dependencies) != 0 {
		t.Fatalf("expected dependency list to remain unchanged, got %#v", ticket.Frontmatter.Dependencies)
	}
}

func TestEditReparentsChildAndUpdatesParentChildren(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}

	for _, title := range []string{"Original parent", "New parent", "Child ticket"} {
		if code := app.Run([]string{"new", root, title}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
			t.Fatalf("expected ticket creation to succeed, got %d", code)
		}
	}
	if code := app.Run([]string{"edit", root, "T-0003", "--parent", "T-0001"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected initial parent assignment to succeed, got %d", code)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"edit", root, "T-0003", "--parent", "T-0002"}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected reparent to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	child := mustParseTicket(t, filepath.Join(root, "tickets", "T-0003", "ticket.md"))
	if got, want := child.Frontmatter.Parent, "T-0002"; got != want {
		t.Fatalf("expected child parent %q, got %q", want, got)
	}

	originalParent := mustParseTicket(t, filepath.Join(root, "tickets", "T-0001", "ticket.md"))
	if len(originalParent.Frontmatter.Children) != 0 {
		t.Fatalf("expected original parent children to be cleared, got %#v", originalParent.Frontmatter.Children)
	}

	newParent := mustParseTicket(t, filepath.Join(root, "tickets", "T-0002", "ticket.md"))
	if got, want := strings.Join(newParent.Frontmatter.Children, ","), "T-0003"; got != want {
		t.Fatalf("expected new parent children %q, got %q", want, got)
	}
}

func TestEditClearParentRemovesChildFromParent(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}

	for _, title := range []string{"Parent ticket", "Child ticket"} {
		if code := app.Run([]string{"new", root, title}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
			t.Fatalf("expected ticket creation to succeed, got %d", code)
		}
	}
	if code := app.Run([]string{"edit", root, "T-0002", "--parent", "T-0001"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected initial parent assignment to succeed, got %d", code)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"edit", root, "T-0002", "--clear-parent"}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected clear parent to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	child := mustParseTicket(t, filepath.Join(root, "tickets", "T-0002", "ticket.md"))
	if child.Frontmatter.Parent != "" {
		t.Fatalf("expected child parent to be cleared, got %q", child.Frontmatter.Parent)
	}

	parent := mustParseTicket(t, filepath.Join(root, "tickets", "T-0001", "ticket.md"))
	if len(parent.Frontmatter.Children) != 0 {
		t.Fatalf("expected parent children to be cleared, got %#v", parent.Frontmatter.Children)
	}
}

func TestEditRejectsDependencyCycle(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}

	for _, title := range []string{"First ticket", "Second ticket", "Third ticket"} {
		if code := app.Run([]string{"new", root, title}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
			t.Fatalf("expected ticket creation to succeed, got %d", code)
		}
	}

	replaceInFile(t, filepath.Join(root, "tickets", "T-0001", "ticket.md"), "dependencies: []", "dependencies: [T-0002]")
	replaceInFile(t, filepath.Join(root, "tickets", "T-0002", "ticket.md"), "dependencies: []", "dependencies: [T-0003]")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"edit", root, "T-0003", "--depends-on", "T-0001"}, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("expected edit to fail for dependency cycle, got exit code %d", exitCode)
	}
	if !strings.Contains(stderr.String(), "dependency cycle detected") {
		t.Fatalf("expected cycle error, got %q", stderr.String())
	}

	ticket := mustParseTicket(t, filepath.Join(root, "tickets", "T-0003", "ticket.md"))
	if len(ticket.Frontmatter.Dependencies) != 0 {
		t.Fatalf("expected dependency list to remain unchanged, got %#v", ticket.Frontmatter.Dependencies)
	}
}

func TestEditRejectsParentCycle(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}

	for _, title := range []string{"Parent ticket", "Child ticket"} {
		if code := app.Run([]string{"new", root, title}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
			t.Fatalf("expected ticket creation to succeed, got %d", code)
		}
	}
	if code := app.Run([]string{"edit", root, "T-0002", "--parent", "T-0001"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected initial parent assignment to succeed, got %d", code)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"edit", root, "T-0001", "--parent", "T-0002"}, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("expected edit to fail for parent cycle, got exit code %d", exitCode)
	}
	if !strings.Contains(stderr.String(), "parent cycle detected") {
		t.Fatalf("expected parent cycle error, got %q", stderr.String())
	}

	parent := mustParseTicket(t, filepath.Join(root, "tickets", "T-0001", "ticket.md"))
	if parent.Frontmatter.Parent != "" {
		t.Fatalf("expected parent ticket to remain without a parent, got %q", parent.Frontmatter.Parent)
	}
}

func TestNewRejectsInvalidUsage(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := app.Run([]string{"new", "--priority", "P1"}, &stdout, &stderr)
	if exitCode != 2 {
		t.Fatalf("expected invalid new usage to return exit code 2, got %d", exitCode)
	}

	if !strings.Contains(stderr.String(), "usage: workboard new") {
		t.Fatalf("expected usage output for invalid new command, got %q", stderr.String())
	}
}

func TestHelpPrintsAvailableCommands(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := app.Run([]string{"help"}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected help to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	if stderr.Len() != 0 {
		t.Fatalf("expected help not to write stderr, got %q", stderr.String())
	}

	for _, command := range []string{"claim", "doctor", "edit", "event", "help", "index", "init", "list", "new", "renew", "release", "show", "skill", "validate"} {
		if !strings.Contains(stdout.String(), command) {
			t.Fatalf("expected help output to list %q, got %q", command, stdout.String())
		}
	}
}

func TestHelpPrintsRenewCommand(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := app.Run([]string{"help"}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected help to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	if !strings.Contains(stdout.String(), "renew") {
		t.Fatalf("expected help output to list renew, got %q", stdout.String())
	}
}

func TestHelpPrintsResolvedVersion(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := app.RunWithResolvedVersion([]string{"help"}, &stdout, &stderr, "workboard v1.2.3")
	if exitCode != 0 {
		t.Fatalf("expected help to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	if !strings.HasPrefix(stdout.String(), "workboard v1.2.3\n\nusage: workboard") {
		t.Fatalf("expected help to start with resolved version, got %q", stdout.String())
	}
}

func TestVersionPrintsResolvedVersion(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := app.RunWithResolvedVersion([]string{"version"}, &stdout, &stderr, "workboard v1.2.3")
	if exitCode != 0 {
		t.Fatalf("expected version to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	if strings.TrimSpace(stdout.String()) != "workboard v1.2.3" {
		t.Fatalf("expected version output to match resolved version, got %q", stdout.String())
	}
}

func TestVersionAliasPrintsResolvedVersion(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := app.RunWithResolvedVersion([]string{"--version"}, &stdout, &stderr, "workboard v1.2.3")
	if exitCode != 0 {
		t.Fatalf("expected --version to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	if strings.TrimSpace(stdout.String()) != "workboard v1.2.3" {
		t.Fatalf("expected alias output to match resolved version, got %q", stdout.String())
	}
}

func TestRunDoctorPrintsOkForHealthyIndexedBoard(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"index", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected index to succeed, got %d", code)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"doctor", root}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected doctor to succeed for healthy board, got exit code %d stderr=%q", exitCode, stderr.String())
	}
	if strings.TrimSpace(stdout.String()) != "doctor ok" {
		t.Fatalf("expected doctor ok output, got %q", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected doctor not to write stderr for healthy board, got %q", stderr.String())
	}
}

func TestRunDoctorReportsCanonicalValidationProblems(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Broken doctor target"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}
	if code := app.Run([]string{"index", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected index to succeed, got %d", code)
	}

	replaceInFile(t, filepath.Join(root, "tickets", "T-0001", "ticket.md"), "status: backlog", "status: no_such_status")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"doctor", root}, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("expected doctor to report findings with exit code 1, got %d stderr=%q", exitCode, stderr.String())
	}

	output := stdout.String()
	if !strings.Contains(output, "doctor found") {
		t.Fatalf("expected findings header, got %q", output)
	}
	if !strings.Contains(output, "error") {
		t.Fatalf("expected canonical problems to be rendered as errors, got %q", output)
	}
	if !strings.Contains(output, filepath.Join("tickets", "T-0001", "ticket.md")) {
		t.Fatalf("expected output to mention the broken ticket path, got %q", output)
	}
	if !strings.Contains(output, "workboard validate "+root) {
		t.Fatalf("expected validate follow-up suggestion, got %q", output)
	}
}

func TestRunDoctorUsesWorkboardRedirect(t *testing.T) {
	tempRoot := t.TempDir()
	projectRoot := filepath.Join(tempRoot, "project")
	boardRoot := filepath.Join(tempRoot, "board")
	mustMkdirAll(t, projectRoot)

	if code := app.Run([]string{"init", boardRoot}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"index", boardRoot}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected index to succeed, got %d", code)
	}

	relativeBoardPath, err := filepath.Rel(projectRoot, boardRoot)
	if err != nil {
		t.Fatalf("relative path: %v", err)
	}
	writeFile(t, filepath.Join(projectRoot, ".workboard"), relativeBoardPath+"\n")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"doctor", projectRoot}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected redirected doctor to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}
	if strings.TrimSpace(stdout.String()) != "doctor ok" {
		t.Fatalf("expected redirected doctor ok output, got %q", stdout.String())
	}
	if _, err := os.Stat(filepath.Join(projectRoot, "tickets")); !os.IsNotExist(err) {
		t.Fatalf("expected project root to remain non-board directory, stat err=%v", err)
	}
}

func TestRunDoctorReportsClaimHealthFindings(t *testing.T) {
	root := createDiscoveryFixture(t)
	if code := app.Run([]string{"index", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected index to succeed, got %d", code)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"doctor", root}, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("expected doctor to report claim-health findings with exit code 1, got %d stderr=%q", exitCode, stderr.String())
	}

	output := stdout.String()
	if !strings.Contains(output, "T-0004") || !strings.Contains(output, "contested") {
		t.Fatalf("expected contested claim finding for T-0004, got %q", output)
	}
	if !strings.Contains(output, "T-0005") || !strings.Contains(output, "expired") {
		t.Fatalf("expected expired active claim finding for T-0005, got %q", output)
	}
	if !strings.Contains(output, filepath.Join("tickets", "T-0004", "claims")) {
		t.Fatalf("expected claim inspection guidance in output, got %q", output)
	}
}

func TestRunDoctorReportsMissingDerivedFiles(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Derived target"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}
	if code := app.Run([]string{"index", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected index to succeed, got %d", code)
	}
	if err := os.Remove(filepath.Join(root, "queues", "ready.txt")); err != nil {
		t.Fatalf("remove derived file: %v", err)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"doctor", root}, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("expected doctor to report missing derived file with exit code 1, got %d stderr=%q", exitCode, stderr.String())
	}

	output := stdout.String()
	if !strings.Contains(output, "warning") {
		t.Fatalf("expected missing derived file to be a warning, got %q", output)
	}
	if !strings.Contains(output, filepath.Join("queues", "ready.txt")) {
		t.Fatalf("expected missing derived path in output, got %q", output)
	}
	if !strings.Contains(output, "workboard index "+root) {
		t.Fatalf("expected index follow-up suggestion, got %q", output)
	}
}

func TestRunDoctorReportsStaleDerivedFiles(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Derived target"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}
	if code := app.Run([]string{"index", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected index to succeed, got %d", code)
	}
	writeFile(t, filepath.Join(root, "queues", "ready.txt"), "T-9999\n")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"doctor", root}, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("expected doctor to report stale derived file with exit code 1, got %d stderr=%q", exitCode, stderr.String())
	}

	output := stdout.String()
	if !strings.Contains(output, "warning") {
		t.Fatalf("expected stale derived file to be a warning, got %q", output)
	}
	if !strings.Contains(output, filepath.Join("queues", "ready.txt")) {
		t.Fatalf("expected stale derived path in output, got %q", output)
	}
	if !strings.Contains(output, "stale") {
		t.Fatalf("expected stale derived wording in output, got %q", output)
	}
	if !strings.Contains(output, "workboard index "+root) {
		t.Fatalf("expected index follow-up suggestion, got %q", output)
	}
}

func TestRunReconcilePrintsAlreadyReconciledForHealthyIndexedBoard(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"index", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected index to succeed, got %d", code)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"reconcile", root}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected reconcile to succeed for healthy board, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	output := strings.TrimSpace(stdout.String())
	if !strings.Contains(output, "board already reconciled") {
		t.Fatalf("expected reconcile no-op output, got %q", output)
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected reconcile not to write stderr for healthy board, got %q", stderr.String())
	}
}

func TestRunReconcileIgnoresGeneratedAtDriftForHealthyDerivedJSON(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Generated-at drift target"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}
	if code := app.Run([]string{"index", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected index to succeed, got %d", code)
	}

	setGeneratedAt := func(path string) {
		raw := mustReadFile(t, path)
		payload := make(map[string]any)
		if err := json.Unmarshal([]byte(raw), &payload); err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		payload["generated_at"] = "2000-01-01T00:00:00Z"
		updated, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			t.Fatalf("marshal %s: %v", path, err)
		}
		updated = append(updated, '\n')
		writeFile(t, path, string(updated))
	}

	ticketsByStatusPath := filepath.Join(root, "indexes", "tickets_by_status.json")
	openClaimsPath := filepath.Join(root, "indexes", "open_claims.json")
	agentPicklistPath := filepath.Join(root, "indexes", "agent_picklist.json")
	setGeneratedAt(ticketsByStatusPath)
	setGeneratedAt(openClaimsPath)
	setGeneratedAt(agentPicklistPath)

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"reconcile", root}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected reconcile to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	output := strings.TrimSpace(stdout.String())
	if !strings.Contains(output, "board already reconciled") {
		t.Fatalf("expected no-op reconcile output despite generated_at drift, got %q", output)
	}
	if strings.Contains(output, "derived files rewritten:") {
		t.Fatalf("expected no rewrite summary for generated_at-only drift, got %q", output)
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected reconcile not to write stderr, got %q", stderr.String())
	}

	verifyGeneratedAt := func(path string) {
		raw := mustReadFile(t, path)
		payload := make(map[string]any)
		if err := json.Unmarshal([]byte(raw), &payload); err != nil {
			t.Fatalf("parse %s after reconcile: %v", path, err)
		}
		if got, _ := payload["generated_at"].(string); got != "2000-01-01T00:00:00Z" {
			t.Fatalf("expected generated_at to remain unchanged for %s, got %q", path, got)
		}
	}
	verifyGeneratedAt(ticketsByStatusPath)
	verifyGeneratedAt(openClaimsPath)
	verifyGeneratedAt(agentPicklistPath)
}

func TestRunReconcileStopsWhenCanonicalValidationFailsWithoutMutatingFiles(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Validation stop target"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}
	if code := app.Run([]string{"claim", root, "T-0001", "--actor", "codex-main"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected claim to succeed, got %d", code)
	}
	if code := app.Run([]string{"index", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected index to succeed, got %d", code)
	}

	claimPath := filepath.Join(root, "tickets", "T-0001", "claims", "codex-main.yaml")
	derivedPath := filepath.Join(root, "indexes", "open_claims.json")
	beforeClaim := mustReadFile(t, claimPath)
	beforeDerived := mustReadFile(t, derivedPath)

	replaceInFile(t, filepath.Join(root, "tickets", "T-0001", "ticket.md"), "status: backlog", "status: no_such_status")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"reconcile", root}, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("expected reconcile to fail for canonical validation problems, got exit code %d stderr=%q", exitCode, stderr.String())
	}
	if !strings.Contains(stderr.String(), filepath.Join("tickets", "T-0001", "ticket.md")) || !strings.Contains(stderr.String(), "unknown status") {
		t.Fatalf("expected reconcile validation failure to include actionable file and problem details, got %q", stderr.String())
	}

	afterClaim := mustReadFile(t, claimPath)
	afterDerived := mustReadFile(t, derivedPath)
	if afterClaim != beforeClaim {
		t.Fatalf("expected claim file to remain unchanged when reconcile validation fails")
	}
	if afterDerived != beforeDerived {
		t.Fatalf("expected derived file to remain unchanged when reconcile validation fails")
	}
}

func TestRunReconcileUsesWorkboardRedirect(t *testing.T) {
	tempRoot := t.TempDir()
	projectRoot := filepath.Join(tempRoot, "project")
	boardRoot := filepath.Join(tempRoot, "board")
	mustMkdirAll(t, projectRoot)

	if code := app.Run([]string{"init", boardRoot}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"index", boardRoot}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected index to succeed, got %d", code)
	}

	relativeBoardPath, err := filepath.Rel(projectRoot, boardRoot)
	if err != nil {
		t.Fatalf("relative path: %v", err)
	}
	writeFile(t, filepath.Join(projectRoot, ".workboard"), relativeBoardPath+"\n")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"reconcile", projectRoot}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected redirected reconcile to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}
	if !strings.Contains(strings.TrimSpace(stdout.String()), "board already reconciled") {
		t.Fatalf("expected redirected reconcile no-op output, got %q", stdout.String())
	}
	if _, err := os.Stat(filepath.Join(projectRoot, "tickets")); !os.IsNotExist(err) {
		t.Fatalf("expected project root to remain non-board directory, stat err=%v", err)
	}
}

func TestRunReconcileNormalizesExpiredActiveClaimAndRefreshesOpenClaims(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Expired claim target"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}
	if code := app.Run([]string{"claim", root, "T-0001", "--actor", "codex-main"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected claim to succeed, got %d", code)
	}
	if code := app.Run([]string{"index", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected index to succeed, got %d", code)
	}

	claimPath := filepath.Join(root, "tickets", "T-0001", "claims", "codex-main.yaml")
	claim := mustParseClaim(t, claimPath)
	if claim.Status != "active" {
		t.Fatalf("expected seeded claim to be active, got %q", claim.Status)
	}

	var beforeOpenClaims openClaimsIndexFile
	mustReadJSON(t, filepath.Join(root, "indexes", "open_claims.json"), &beforeOpenClaims)
	if len(beforeOpenClaims.Claims) != 1 {
		t.Fatalf("expected one open claim before expiry normalization, got %d", len(beforeOpenClaims.Claims))
	}

	// Keep the claim active but force its lease into the past so reconcile must normalize it.
	writeClaimFixture(t, claimPath, claim.ClaimID, claim.TicketID, claim.ActorID, claim.ActorType, claim.AcquiredAt, "2000-01-01T00:30:00Z", claim.Intent, "active")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"reconcile", root}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected reconcile to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}
	if !strings.Contains(stdout.String(), "reconciled board at") {
		t.Fatalf("expected changed reconcile output, got %q", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected reconcile not to write stderr on successful normalization, got %q", stderr.String())
	}

	normalized := mustParseClaim(t, claimPath)
	if normalized.Status != "expired" {
		t.Fatalf("expected expired claim status after reconcile, got %q", normalized.Status)
	}

	var afterOpenClaims openClaimsIndexFile
	mustReadJSON(t, filepath.Join(root, "indexes", "open_claims.json"), &afterOpenClaims)
	if len(afterOpenClaims.Claims) != 0 {
		t.Fatalf("expected expired claim to be excluded from open_claims.json, got %d entries", len(afterOpenClaims.Claims))
	}
}

func TestRunReconcileSupersedesLosingImplementationClaimAndClearsContestedFlag(t *testing.T) {
	root := createDiscoveryFixture(t)
	if code := app.Run([]string{"index", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected index to succeed, got %d", code)
	}

	alphaPath := filepath.Join(root, "tickets", "T-0004", "claims", "alpha.yaml")
	zetaPath := filepath.Join(root, "tickets", "T-0004", "claims", "zeta.yaml")
	if alpha := mustParseClaim(t, alphaPath); alpha.Status != "active" {
		t.Fatalf("expected alpha claim to start active, got %q", alpha.Status)
	}
	if zeta := mustParseClaim(t, zetaPath); zeta.Status != "active" {
		t.Fatalf("expected zeta claim to start active, got %q", zeta.Status)
	}

	var beforeOpenClaims openClaimsIndexFile
	mustReadJSON(t, filepath.Join(root, "indexes", "open_claims.json"), &beforeOpenClaims)
	if len(beforeOpenClaims.Claims) != 2 {
		t.Fatalf("expected two contested open claims before reconcile, got %d", len(beforeOpenClaims.Claims))
	}
	var beforeTicketsByStatus ticketsByStatusIndexFile
	mustReadJSON(t, filepath.Join(root, "indexes", "tickets_by_status.json"), &beforeTicketsByStatus)
	beforeContested := projectedTicketByID(t, beforeTicketsByStatus.Statuses["in_progress"], "T-0004")
	if !beforeContested.Contested {
		t.Fatalf("expected T-0004 to be contested before reconcile")
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"reconcile", root}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected reconcile to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}
	if !strings.Contains(stdout.String(), "reconciled board at") {
		t.Fatalf("expected changed reconcile output, got %q", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected reconcile not to write stderr on successful normalization, got %q", stderr.String())
	}

	alpha := mustParseClaim(t, alphaPath)
	zeta := mustParseClaim(t, zetaPath)
	if alpha.Status != "active" {
		t.Fatalf("expected earliest lexical winning claim to remain active, got %q", alpha.Status)
	}
	if zeta.Status != "superseded" {
		t.Fatalf("expected losing implementation claim to be superseded, got %q", zeta.Status)
	}

	var afterOpenClaims openClaimsIndexFile
	mustReadJSON(t, filepath.Join(root, "indexes", "open_claims.json"), &afterOpenClaims)
	if len(afterOpenClaims.Claims) != 1 {
		t.Fatalf("expected one remaining open implementation claim after reconcile, got %d", len(afterOpenClaims.Claims))
	}
	if afterOpenClaims.Claims[0].ActorID != "alpha" {
		t.Fatalf("expected alpha to remain in open_claims.json, got actor %q", afterOpenClaims.Claims[0].ActorID)
	}
	if afterOpenClaims.Claims[0].Contested {
		t.Fatalf("expected contested flag to clear after superseding losing claim")
	}

	var afterTicketsByStatus ticketsByStatusIndexFile
	mustReadJSON(t, filepath.Join(root, "indexes", "tickets_by_status.json"), &afterTicketsByStatus)
	afterContested := projectedTicketByID(t, afterTicketsByStatus.Statuses["in_progress"], "T-0004")
	if afterContested.Contested {
		t.Fatalf("expected contested flag to clear in tickets_by_status.json after reconcile")
	}
}

func TestRunReconcileSupersedesWholeMixedIntentLosingClaim(t *testing.T) {
	root := createDiscoveryFixture(t)
	if code := app.Run([]string{"index", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected index to succeed, got %d", code)
	}

	alphaPath := filepath.Join(root, "tickets", "T-0004", "claims", "alpha.yaml")
	zetaPath := filepath.Join(root, "tickets", "T-0004", "claims", "zeta.yaml")
	zeta := mustParseClaim(t, zetaPath)
	writeClaimFixture(t, zetaPath, zeta.ClaimID, zeta.TicketID, zeta.ActorID, zeta.ActorType, zeta.AcquiredAt, zeta.ExpiresAt, []string{"implement", "review"}, "active")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"reconcile", root}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected reconcile to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}
	if !strings.Contains(stdout.String(), "reconciled board at") {
		t.Fatalf("expected changed reconcile output, got %q", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected reconcile not to write stderr on successful normalization, got %q", stderr.String())
	}

	afterAlpha := mustParseClaim(t, alphaPath)
	afterZeta := mustParseClaim(t, zetaPath)
	if afterAlpha.Status != "active" {
		t.Fatalf("expected winning claim to remain active, got %q", afterAlpha.Status)
	}
	if afterZeta.Status != "superseded" {
		t.Fatalf("expected mixed-intent losing claim to be superseded as a whole, got %q", afterZeta.Status)
	}
	if got, want := strings.Join(afterZeta.Intent, ","), "implement,review"; got != want {
		t.Fatalf("expected mixed intents to remain on superseded claim, got %q want %q", got, want)
	}
}

func TestRunReconcileRewritesAllDerivedFilesAndPrintsChangeSummary(t *testing.T) {
	root := createDiscoveryFixture(t)
	if code := app.Run([]string{"index", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected index to succeed, got %d", code)
	}

	writeFile(t, filepath.Join(root, "indexes", "tickets_by_status.json"), "{}\n")
	writeFile(t, filepath.Join(root, "indexes", "open_claims.json"), "{}\n")
	writeFile(t, filepath.Join(root, "indexes", "agent_picklist.json"), "{}\n")
	writeFile(t, filepath.Join(root, "queues", "ready.txt"), "STALE_READY\n")
	writeFile(t, filepath.Join(root, "queues", "blocked.txt"), "STALE_BLOCKED\n")
	writeFile(t, filepath.Join(root, "queues", "in_progress.txt"), "STALE_IN_PROGRESS\n")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"reconcile", root}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected reconcile to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}
	output := stdout.String()
	if !strings.Contains(output, "reconciled board at "+root) {
		t.Fatalf("expected reconcile changed output to include board path, got %q", output)
	}
	if !strings.Contains(output, "claims normalized: 2") {
		t.Fatalf("expected normalized claim count in output, got %q", output)
	}
	if !strings.Contains(output, "derived files rewritten: 6") {
		t.Fatalf("expected derived file rewrite count in output, got %q", output)
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected reconcile not to write stderr on successful normalization, got %q", stderr.String())
	}

	var ticketsByStatus ticketsByStatusIndexFile
	mustReadJSON(t, filepath.Join(root, "indexes", "tickets_by_status.json"), &ticketsByStatus)
	contestedTicket := projectedTicketByID(t, ticketsByStatus.Statuses["in_progress"], "T-0004")
	if contestedTicket.Contested {
		t.Fatalf("expected contested flag to remain cleared after derived refresh")
	}

	var openClaims openClaimsIndexFile
	mustReadJSON(t, filepath.Join(root, "indexes", "open_claims.json"), &openClaims)
	if len(openClaims.Claims) != 1 || openClaims.Claims[0].ActorID != "alpha" {
		t.Fatalf("expected open_claims to contain only alpha after reconcile, got %#v", openClaims.Claims)
	}

	var picklist agentPicklistIndexFile
	mustReadJSON(t, filepath.Join(root, "indexes", "agent_picklist.json"), &picklist)
	if got, want := readyTicketIDs(picklist.ReadyUnclaimed), []string{"T-0002", "T-0005"}; strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("expected refreshed picklist ready_unclaimed %v, got %v", want, got)
	}

	readyQueue := mustReadFile(t, filepath.Join(root, "queues", "ready.txt"))
	if readyQueue != "T-0002\nT-0005\n" {
		t.Fatalf("expected refreshed ready queue contents, got %q", readyQueue)
	}
	blockedQueue := mustReadFile(t, filepath.Join(root, "queues", "blocked.txt"))
	if blockedQueue != "T-0003\twaiting on dependency T-0002\n" {
		t.Fatalf("expected refreshed blocked queue contents, got %q", blockedQueue)
	}
	inProgressQueue := mustReadFile(t, filepath.Join(root, "queues", "in_progress.txt"))
	if inProgressQueue != "T-0004\talpha\n" {
		t.Fatalf("expected refreshed in-progress queue contents, got %q", inProgressQueue)
	}
}

func TestRunReconcileRefreshesStaleDerivedStateWithoutClaimChanges(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Derived-only target"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}
	if code := app.Run([]string{"index", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected index to succeed, got %d", code)
	}

	writeFile(t, filepath.Join(root, "indexes", "agent_picklist.json"), "{}\n")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"reconcile", root}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected reconcile to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}
	output := stdout.String()
	if !strings.Contains(output, "reconciled board at "+root) {
		t.Fatalf("expected changed reconcile output to include board path, got %q", output)
	}
	if !strings.Contains(output, "claims normalized: 0") {
		t.Fatalf("expected zero normalized claims in output, got %q", output)
	}
	if !strings.Contains(output, "derived files rewritten: 6") {
		t.Fatalf("expected full derived rewrite count in output, got %q", output)
	}
	if stderr.Len() != 0 {
		t.Fatalf("expected reconcile not to write stderr on stale-derived refresh, got %q", stderr.String())
	}

	var picklist agentPicklistIndexFile
	mustReadJSON(t, filepath.Join(root, "indexes", "agent_picklist.json"), &picklist)
	if got, want := readyTicketIDs(picklist.ReadyUnclaimed), []string{"T-0001"}; strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("expected refreshed picklist ready_unclaimed %v, got %v", want, got)
	}
}

func TestRunWithoutArgumentsPrintsAvailableCommandsToStderr(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := app.Run(nil, &stdout, &stderr)
	if exitCode != 2 {
		t.Fatalf("expected missing command usage to return exit code 2, got %d", exitCode)
	}

	if stdout.Len() != 0 {
		t.Fatalf("expected missing command usage not to write stdout, got %q", stdout.String())
	}

	for _, command := range []string{"claim", "doctor", "edit", "event", "help", "index", "init", "new", "renew", "release", "show", "skill", "validate"} {
		if !strings.Contains(stderr.String(), command) {
			t.Fatalf("expected usage output to list %q, got %q", command, stderr.String())
		}
	}
}

func TestRunListFiltersStatusAndPriorityWithAND(t *testing.T) {
	root := createListFixture(t)

	paths := runListPaths(t, root, "--status", "ready", "--priority", "P1")
	if got, want := strings.Join(paths, ","), "T-0002,T-0004"; got != want {
		t.Fatalf("expected matching tickets %q, got %q", want, got)
	}
}

func TestRunListFiltersDirectDependency(t *testing.T) {
	root := createListFixture(t)

	paths := runListPaths(t, root, "--depends-on", "T-0001")
	if got, want := strings.Join(paths, ","), "T-0002"; got != want {
		t.Fatalf("expected direct dependency match %q, got %q", want, got)
	}
}

func TestRunListFiltersTransitiveDescendants(t *testing.T) {
	root := createListFixture(t)

	paths := runListPaths(t, root, "--descendant-of", "T-0001")
	if got, want := strings.Join(paths, ","), "T-0003,T-0002"; got != want {
		t.Fatalf("expected priority-ordered descendants %q, got %q", want, got)
	}
}

func TestRunListUnclaimedIgnoresReviewOnlyAndExpiredClaims(t *testing.T) {
	root := createListFixture(t)

	paths := runListPaths(t, root, "--status", "ready", "--unclaimed")
	if got, want := strings.Join(paths, ","), "T-0006,T-0002,T-0005"; got != want {
		t.Fatalf("expected unclaimed ready tickets %q, got %q", want, got)
	}
}

func TestRunListRejectsUnknownConfiguredFiltersAndReferences(t *testing.T) {
	root := createListFixture(t)
	cases := []struct {
		name string
		args []string
		want string
	}{
		{name: "status", args: []string{"--status", "missing"}, want: `unknown status "missing"`},
		{name: "priority", args: []string{"--priority", "P9"}, want: `unknown priority "P9"`},
		{name: "dependency", args: []string{"--depends-on", "T-9999"}, want: `dependency ticket "T-9999" does not exist`},
		{name: "ancestor", args: []string{"--descendant-of", "T-9999"}, want: `ancestor ticket "T-9999" does not exist`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{"list", root}, tc.args...)
			var stdout bytes.Buffer
			var stderr bytes.Buffer
			if code := app.Run(args, &stdout, &stderr); code != 1 {
				t.Fatalf("expected operational error, got code %d stderr=%q", code, stderr.String())
			}
			if !strings.Contains(stderr.String(), tc.want) {
				t.Fatalf("expected error %q, got %q", tc.want, stderr.String())
			}
		})
	}
}

func TestRunListRendersPriorityOrderedTableByDefault(t *testing.T) {
	root := createListFixture(t)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := app.Run([]string{"list", root}, &stdout, &stderr); code != 0 {
		t.Fatalf("expected list to succeed, got code %d stderr=%q", code, stderr.String())
	}

	lines := strings.Split(strings.TrimSpace(stdout.String()), "\n")
	if len(lines) != 7 {
		t.Fatalf("expected header plus six rows, got %d lines: %q", len(lines), stdout.String())
	}
	if got, want := strings.Join(strings.Fields(lines[0]), ","), "ID,STATUS,PRIORITY,READY,CLAIM,TITLE"; got != want {
		t.Fatalf("expected table header %q, got %q", want, got)
	}
	ids := make([]string, 0, 6)
	for _, line := range lines[1:] {
		ids = append(ids, strings.Fields(line)[0])
	}
	if got, want := strings.Join(ids, ","), "T-0003,T-0006,T-0002,T-0004,T-0001,T-0005"; got != want {
		t.Fatalf("expected priority-ordered rows %q, got %q", want, got)
	}
	if !strings.Contains(lines[4], "implementer") || !strings.Contains(lines[4], "Actively claimed") {
		t.Fatalf("expected claimed row to include actor and title, got %q", lines[4])
	}
}

func TestRunListRendersStableJSON(t *testing.T) {
	root := createListFixture(t)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := app.Run([]string{"list", root, "--status", "ready", "--priority", "P1", "--format", "json"}, &stdout, &stderr); code != 0 {
		t.Fatalf("expected list to succeed, got code %d stderr=%q", code, stderr.String())
	}

	type ticket struct {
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
	var payload struct {
		Tickets []ticket `json:"tickets"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &payload); err != nil {
		t.Fatalf("expected valid JSON, got %v output=%q", err, stdout.String())
	}
	if len(payload.Tickets) != 2 {
		t.Fatalf("expected two tickets, got %#v", payload.Tickets)
	}
	first := payload.Tickets[0]
	if first.ID != "T-0002" || first.Title != "Direct child" || first.Status != "ready" || first.Priority != "P1" || !first.Ready {
		t.Fatalf("unexpected first ticket: %#v", first)
	}
	if got, want := strings.Join(first.Dependencies, ","), "T-0001"; got != want {
		t.Fatalf("expected dependencies %q, got %q", want, got)
	}
	if first.Parent != "T-0001" || first.WinningClaimActor != "" || first.Path != filepath.Join(root, "tickets", "T-0002") {
		t.Fatalf("unexpected first ticket relationships or path: %#v", first)
	}
	second := payload.Tickets[1]
	if second.ID != "T-0004" || second.WinningClaimActor != "implementer" || second.Ready {
		t.Fatalf("unexpected claimed ticket: %#v", second)
	}
	if payload.Tickets == nil || first.BlockedReasons == nil || first.Children == nil {
		t.Fatalf("expected JSON arrays to encode as [] rather than null: %#v", payload)
	}
	if !strings.HasSuffix(stdout.String(), "\n") || strings.Contains(stdout.String(), "generated_at") {
		t.Fatalf("expected stable newline-terminated JSON without generated_at, got %q", stdout.String())
	}
}

func TestRunListRendersNULTerminatedPaths(t *testing.T) {
	root := createListFixture(t)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := app.Run([]string{"list", root, "--status", "ready", "--priority", "P1", "--format", "paths0"}, &stdout, &stderr); code != 0 {
		t.Fatalf("expected list to succeed, got code %d stderr=%q", code, stderr.String())
	}

	want := filepath.Join(root, "tickets", "T-0002") + "\x00" + filepath.Join(root, "tickets", "T-0004") + "\x00"
	if stdout.String() != want {
		t.Fatalf("expected exact NUL paths %q, got %q", want, stdout.String())
	}
}

func TestRunListRendersFormatSpecificEmptyResults(t *testing.T) {
	root := createListFixture(t)
	cases := []struct {
		format string
		want   string
	}{
		{format: "table", want: "ID  STATUS  PRIORITY  READY  CLAIM  TITLE\n"},
		{format: "json", want: "{\n  \"tickets\": []\n}\n"},
		{format: "paths", want: ""},
		{format: "paths0", want: ""},
	}

	for _, tc := range cases {
		t.Run(tc.format, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer
			if code := app.Run([]string{"list", root, "--status", "review", "--format", tc.format}, &stdout, &stderr); code != 0 {
				t.Fatalf("expected list to succeed, got code %d stderr=%q", code, stderr.String())
			}
			if stdout.String() != tc.want {
				t.Fatalf("expected %s empty output %q, got %q", tc.format, tc.want, stdout.String())
			}
		})
	}
}

func TestRunListUsesRelativeWorkboardRedirectForPaths(t *testing.T) {
	boardRoot := createListFixture(t)
	projectRoot := t.TempDir()
	relativeBoard, err := filepath.Rel(projectRoot, boardRoot)
	if err != nil {
		t.Fatalf("compute relative board path: %v", err)
	}
	writeFile(t, filepath.Join(projectRoot, ".workboard"), relativeBoard+"\n")

	paths := runListPaths(t, projectRoot, "--status", "done")
	if got, want := strings.Join(paths, ","), "T-0001"; got != want {
		t.Fatalf("expected redirected list result %q, got %q", want, got)
	}
}

func TestIndexWritesDerivedViews(t *testing.T) {
	root := createDiscoveryFixture(t)

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"index", root}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected index to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	var ticketsByStatus ticketsByStatusIndexFile
	mustReadJSON(t, filepath.Join(root, "indexes", "tickets_by_status.json"), &ticketsByStatus)
	if _, err := parser.ParseUTCTimestamp(ticketsByStatus.GeneratedAt); err != nil {
		t.Fatalf("expected generated_at to be RFC3339 UTC: %v", err)
	}

	doneTicket := projectedTicketByID(t, ticketsByStatus.Statuses["done"], "T-0001")
	if doneTicket.Ready {
		t.Fatalf("expected done ticket not to be ready")
	}

	readyTicket := projectedTicketByID(t, ticketsByStatus.Statuses["backlog"], "T-0002")
	if !readyTicket.Ready {
		t.Fatalf("expected T-0002 to be ready")
	}
	if readyTicket.WinningClaim != nil {
		t.Fatalf("expected T-0002 to have no winning claim, got %#v", readyTicket.WinningClaim)
	}

	blockedTicket := projectedTicketByID(t, ticketsByStatus.Statuses["backlog"], "T-0003")
	if blockedTicket.Ready {
		t.Fatalf("expected T-0003 not to be ready")
	}
	if got := strings.Join(blockedTicket.BlockedReasons, "\n"); !strings.Contains(got, "waiting on dependency T-0002") {
		t.Fatalf("expected dependency blocker, got %q", got)
	}

	contestedTicket := projectedTicketByID(t, ticketsByStatus.Statuses["in_progress"], "T-0004")
	if contestedTicket.Ready {
		t.Fatalf("expected contested in-progress ticket not to be ready")
	}
	if !contestedTicket.Contested {
		t.Fatalf("expected T-0004 to be contested")
	}
	if contestedTicket.WinningClaim == nil || contestedTicket.WinningClaim.ActorID != "alpha" {
		t.Fatalf("expected alpha to be the winning claim, got %#v", contestedTicket.WinningClaim)
	}
	if len(contestedTicket.ActiveClaims) != 2 {
		t.Fatalf("expected two active claims, got %d", len(contestedTicket.ActiveClaims))
	}
	if contestedTicket.LastActivityAt != "2026-03-13T20:00:00Z" {
		t.Fatalf("expected last activity from recent event, got %q", contestedTicket.LastActivityAt)
	}

	expiredClaimTicket := projectedTicketByID(t, ticketsByStatus.Statuses["backlog"], "T-0005")
	if !expiredClaimTicket.Ready {
		t.Fatalf("expected expired-claim ticket to remain ready")
	}
	if len(expiredClaimTicket.ActiveClaims) != 0 {
		t.Fatalf("expected expired claims to be ignored, got %d active claims", len(expiredClaimTicket.ActiveClaims))
	}
	if expiredClaimTicket.WinningClaim != nil {
		t.Fatalf("expected expired-claim ticket to have no winning claim, got %#v", expiredClaimTicket.WinningClaim)
	}

	var openClaims openClaimsIndexFile
	mustReadJSON(t, filepath.Join(root, "indexes", "open_claims.json"), &openClaims)
	if len(openClaims.Claims) != 2 {
		t.Fatalf("expected only active unexpired claims in open_claims.json, got %d", len(openClaims.Claims))
	}
	if openClaims.Claims[0].ActorID != "alpha" || !openClaims.Claims[0].Winning || !openClaims.Claims[0].Contested {
		t.Fatalf("expected alpha winning contested claim first, got %#v", openClaims.Claims[0])
	}
	if openClaims.Claims[1].ActorID != "zeta" || openClaims.Claims[1].Winning || !openClaims.Claims[1].Contested {
		t.Fatalf("expected zeta losing contested claim second, got %#v", openClaims.Claims[1])
	}

	var picklist agentPicklistIndexFile
	mustReadJSON(t, filepath.Join(root, "indexes", "agent_picklist.json"), &picklist)
	if got, want := readyTicketIDs(picklist.ReadyUnclaimed), []string{"T-0002", "T-0005"}; strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("expected ready_unclaimed %v, got %v", want, got)
	}

	readyQueue := mustReadFile(t, filepath.Join(root, "queues", "ready.txt"))
	if readyQueue != "T-0002\nT-0005\n" {
		t.Fatalf("expected ready queue contents, got %q", readyQueue)
	}

	blockedQueue := mustReadFile(t, filepath.Join(root, "queues", "blocked.txt"))
	if blockedQueue != "T-0003\twaiting on dependency T-0002\n" {
		t.Fatalf("expected blocked queue contents, got %q", blockedQueue)
	}

	inProgressQueue := mustReadFile(t, filepath.Join(root, "queues", "in_progress.txt"))
	if inProgressQueue != "T-0004\talpha\n" {
		t.Fatalf("expected in-progress queue contents, got %q", inProgressQueue)
	}
}

func TestShowRendersReadyUnclaimedTicketThroughRelativeWorkboardRedirect(t *testing.T) {
	boardRoot := createDiscoveryFixture(t)
	projectRoot := filepath.Join(t.TempDir(), "project")
	mustMkdirAll(t, projectRoot)

	relativeBoardPath, err := filepath.Rel(projectRoot, boardRoot)
	if err != nil {
		t.Fatalf("relative path: %v", err)
	}
	writeFile(t, filepath.Join(projectRoot, ".workboard"), relativeBoardPath+"\n")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"show", projectRoot, "T-0002"}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected show to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	output := stdout.String()
	for _, expected := range []string{
		"ticket: T-0002",
		"title: Ready ticket",
		"status: backlog",
		"ready: yes",
		"T-0001 (done)",
		"winning claim: none",
		"active claims: none",
		"spec.md",
		"plan.md",
		"result.md",
	} {
		if !strings.Contains(output, expected) {
			t.Fatalf("expected show output to contain %q, got %q", expected, output)
		}
	}
}

func TestShowRendersBlockedTicket(t *testing.T) {
	root := createDiscoveryFixture(t)

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"show", root, "T-0003"}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected show to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	output := stdout.String()
	for _, expected := range []string{
		"ticket: T-0003",
		"title: Blocked ticket",
		"ready: no",
		"blocked reasons:",
		"waiting on dependency T-0002",
	} {
		if !strings.Contains(output, expected) {
			t.Fatalf("expected blocked ticket output to contain %q, got %q", expected, output)
		}
	}
}

func TestShowRendersContestedInProgressTicketWithRecentEvents(t *testing.T) {
	root := createDiscoveryFixture(t)

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"show", root, "T-0004"}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected show to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	output := stdout.String()
	for _, expected := range []string{
		"ticket: T-0004",
		"title: Contested ticket",
		"status: in_progress",
		"ready: no",
		"winning claim: alpha (agent)",
		"contested: yes",
		"active implementation claim held by alpha",
		"Investigating conflict",
		"Waiting on reviewer",
	} {
		if !strings.Contains(output, expected) {
			t.Fatalf("expected contested ticket output to contain %q, got %q", expected, output)
		}
	}
}

func TestShowIgnoresExpiredClaims(t *testing.T) {
	root := createDiscoveryFixture(t)

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"show", root, "T-0005"}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected show to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	output := stdout.String()
	for _, expected := range []string{
		"ticket: T-0005",
		"title: Expired claim ticket",
		"ready: yes",
		"winning claim: none",
		"active claims: none",
	} {
		if !strings.Contains(output, expected) {
			t.Fatalf("expected expired-claim output to contain %q, got %q", expected, output)
		}
	}
}

func TestShowRendersParentAndChildren(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Parent ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected parent ticket creation to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Child ticket", "--parent", "T-0001"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected child ticket creation to succeed, got %d", code)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"show", root, "T-0001"}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected show to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	output := stdout.String()
	for _, expected := range []string{
		"ticket: T-0001",
		"parent: none",
		"children:",
		"T-0002",
	} {
		if !strings.Contains(output, expected) {
			t.Fatalf("expected show output to contain %q, got %q", expected, output)
		}
	}
}

func TestRunWithoutArgumentsListsRenewCommand(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := app.Run(nil, &stdout, &stderr)
	if exitCode != 2 {
		t.Fatalf("expected missing command usage to return exit code 2, got %d", exitCode)
	}

	if !strings.Contains(stderr.String(), "renew") {
		t.Fatalf("expected usage output to list renew, got %q", stderr.String())
	}
}

func TestNewRejectsUnknownPriority(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"new", root, "Ship the CLI", "--priority", "PX"}, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("expected unknown priority to fail with exit code 1, got %d", exitCode)
	}

	if !strings.Contains(stderr.String(), `unknown priority "PX"`) {
		t.Fatalf("expected unknown priority error, got %q", stderr.String())
	}
	if _, err := os.Stat(filepath.Join(root, "tickets", "T-0001")); !os.IsNotExist(err) {
		t.Fatalf("expected ticket directory not to be created, stat err=%v", err)
	}
}

func TestNewUsesRelativeWorkboardRedirect(t *testing.T) {
	tempRoot := t.TempDir()
	projectRoot := filepath.Join(tempRoot, "project")
	boardRoot := filepath.Join(tempRoot, "board")
	mustMkdirAll(t, projectRoot)

	if code := app.Run([]string{"init", boardRoot}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}

	relativeBoardPath, err := filepath.Rel(projectRoot, boardRoot)
	if err != nil {
		t.Fatalf("relative path: %v", err)
	}
	writeFile(t, filepath.Join(projectRoot, ".workboard"), relativeBoardPath+"\n")

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := app.Run([]string{"new", projectRoot, "Redirected ticket"}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected new to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	if _, err := os.Stat(filepath.Join(boardRoot, "tickets", "T-0001", "ticket.md")); err != nil {
		t.Fatalf("expected redirected board ticket to exist: %v", err)
	}
	if _, err := os.Stat(filepath.Join(projectRoot, "tickets")); !os.IsNotExist(err) {
		t.Fatalf("expected project root to remain non-board directory, stat err=%v", err)
	}
}

func TestInitUsesRelativeWorkboardRedirect(t *testing.T) {
	tempRoot := t.TempDir()
	projectRoot := filepath.Join(tempRoot, "project")
	boardRoot := filepath.Join(tempRoot, "board")
	mustMkdirAll(t, projectRoot)

	relativeBoardPath, err := filepath.Rel(projectRoot, boardRoot)
	if err != nil {
		t.Fatalf("relative path: %v", err)
	}
	writeFile(t, filepath.Join(projectRoot, ".workboard"), relativeBoardPath+"\n")

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := app.Run([]string{"init", projectRoot}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected init to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	if _, err := os.Stat(filepath.Join(boardRoot, "project.yaml")); err != nil {
		t.Fatalf("expected redirected board project.yaml to exist: %v", err)
	}
	if _, err := os.Stat(filepath.Join(projectRoot, "project.yaml")); !os.IsNotExist(err) {
		t.Fatalf("expected project root to remain non-board directory, stat err=%v", err)
	}
}

func TestNewUsesAbsoluteWorkboardRedirect(t *testing.T) {
	tempRoot := t.TempDir()
	projectRoot := filepath.Join(tempRoot, "project")
	boardRoot := filepath.Join(tempRoot, "board")
	mustMkdirAll(t, projectRoot)

	if code := app.Run([]string{"init", boardRoot}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}

	writeFile(t, filepath.Join(projectRoot, ".workboard"), boardRoot+"\n")

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := app.Run([]string{"new", projectRoot, "Absolute redirect ticket"}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected new to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	if _, err := os.Stat(filepath.Join(boardRoot, "tickets", "T-0001", "ticket.md")); err != nil {
		t.Fatalf("expected absolute redirected board ticket to exist: %v", err)
	}
}

func TestRunSkillInstallsUsingWorkboardIntoDetectedHomes(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	mustMkdirAll(t, filepath.Join(home, ".codex"))
	mustMkdirAll(t, filepath.Join(home, ".claude"))

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := app.Run([]string{"skill"}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected skill to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	for _, rel := range []string{
		filepath.Join(".codex", "skills", "using-workboard", "SKILL.md"),
		filepath.Join(".claude", "skills", "using-workboard", "SKILL.md"),
		filepath.Join(".codex", "skills", "using-workboard", "agents", "openai.yaml"),
		filepath.Join(".claude", "skills", "using-workboard", "references", "current-cli.md"),
	} {
		if _, err := os.Stat(filepath.Join(home, rel)); err != nil {
			t.Fatalf("expected %s to exist: %v", rel, err)
		}
	}

	installedSkill, err := os.ReadFile(filepath.Join(home, ".codex", "skills", "using-workboard", "SKILL.md"))
	if err != nil {
		t.Fatalf("read installed SKILL.md: %v", err)
	}
	for _, expected := range []string{
		"workboard list",
		"--format paths0",
		"generic text search",
		"optional, derived, disposable, and non-canonical",
	} {
		if !strings.Contains(string(installedSkill), expected) {
			t.Fatalf("expected installed skill to contain %q, got %q", expected, string(installedSkill))
		}
	}

	installedReference, err := os.ReadFile(filepath.Join(home, ".claude", "skills", "using-workboard", "references", "current-cli.md"))
	if err != nil {
		t.Fatalf("read installed current-cli.md: %v", err)
	}
	if !strings.Contains(string(installedReference), "workboard list [path]") {
		t.Fatalf("expected installed CLI reference to document list, got %q", string(installedReference))
	}

	if !strings.Contains(stdout.String(), "installed using-workboard") {
		t.Fatalf("expected install output, got %q", stdout.String())
	}
}

func TestRunSkillOverwritesExistingTargetWhenUserAnswersYes(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	existingSkillDir := filepath.Join(home, ".codex", "skills", "using-workboard")
	mustMkdirAll(t, existingSkillDir)
	writeFile(t, filepath.Join(existingSkillDir, "SKILL.md"), "keep me\n")
	mustMkdirAll(t, filepath.Join(home, ".claude"))

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := app.RunWithIO([]string{"skill"}, strings.NewReader("yes\n"), &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected skill to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	skillContents, err := os.ReadFile(filepath.Join(existingSkillDir, "SKILL.md"))
	if err != nil {
		t.Fatalf("read existing codex skill: %v", err)
	}
	if string(skillContents) == "keep me\n" {
		t.Fatalf("expected existing codex skill to be overwritten, got %q", string(skillContents))
	}

	if _, err := os.Stat(filepath.Join(home, ".claude", "skills", "using-workboard", "SKILL.md")); err != nil {
		t.Fatalf("expected missing claude install to be created: %v", err)
	}

	output := stdout.String()
	if !strings.Contains(output, "Overwrite? [yes/no/all]") {
		t.Fatalf("expected overwrite prompt, got %q", output)
	}
	if !strings.Contains(output, "overwrote using-workboard at") {
		t.Fatalf("expected overwrite output, got %q", output)
	}
}

func TestRunSkillSkipsExistingTargetWhenUserAnswersNo(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	existingSkillDir := filepath.Join(home, ".codex", "skills", "using-workboard")
	mustMkdirAll(t, existingSkillDir)
	writeFile(t, filepath.Join(existingSkillDir, "SKILL.md"), "keep me\n")
	mustMkdirAll(t, filepath.Join(home, ".claude"))

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := app.RunWithIO([]string{"skill"}, strings.NewReader("no\n"), &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected skill to succeed when another target installs, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	skillContents, err := os.ReadFile(filepath.Join(existingSkillDir, "SKILL.md"))
	if err != nil {
		t.Fatalf("read existing codex skill: %v", err)
	}
	if string(skillContents) != "keep me\n" {
		t.Fatalf("expected existing codex skill to remain unchanged, got %q", string(skillContents))
	}

	if _, err := os.Stat(filepath.Join(home, ".claude", "skills", "using-workboard", "SKILL.md")); err != nil {
		t.Fatalf("expected missing claude install to be created: %v", err)
	}

	output := stdout.String()
	if !strings.Contains(output, "skipped using-workboard at") {
		t.Fatalf("expected skipped output, got %q", output)
	}
	if !strings.Contains(output, "installed using-workboard to") {
		t.Fatalf("expected install output, got %q", output)
	}
}

func TestRunSkillOverwritesRemainingTargetsWhenUserAnswersAll(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	for _, rel := range []string{".agents", ".codex"} {
		skillDir := filepath.Join(home, rel, "skills", "using-workboard")
		mustMkdirAll(t, skillDir)
		writeFile(t, filepath.Join(skillDir, "SKILL.md"), "keep me\n")
	}
	mustMkdirAll(t, filepath.Join(home, ".claude"))

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := app.RunWithIO([]string{"skill"}, strings.NewReader("all\n"), &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected skill to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	for _, rel := range []string{
		filepath.Join(".agents", "skills", "using-workboard", "SKILL.md"),
		filepath.Join(".codex", "skills", "using-workboard", "SKILL.md"),
		filepath.Join(".claude", "skills", "using-workboard", "SKILL.md"),
	} {
		contents, err := os.ReadFile(filepath.Join(home, rel))
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		if string(contents) == "keep me\n" {
			t.Fatalf("expected %s to be overwritten or installed, got %q", rel, string(contents))
		}
	}

	if count := strings.Count(stdout.String(), "Overwrite? [yes/no/all]"); count != 1 {
		t.Fatalf("expected one overwrite prompt when answering all, got %d in %q", count, stdout.String())
	}
}

func TestRunSkillRepromptsAfterInvalidAnswer(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	skillDir := filepath.Join(home, ".codex", "skills", "using-workboard")
	mustMkdirAll(t, skillDir)
	writeFile(t, filepath.Join(skillDir, "SKILL.md"), "keep me\n")

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := app.RunWithIO([]string{"skill"}, strings.NewReader("maybe\nyes\n"), &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected skill to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	contents, err := os.ReadFile(filepath.Join(skillDir, "SKILL.md"))
	if err != nil {
		t.Fatalf("read existing codex skill: %v", err)
	}
	if string(contents) == "keep me\n" {
		t.Fatalf("expected invalid answer flow to end in overwrite, got %q", string(contents))
	}

	if !strings.Contains(stdout.String(), "please answer yes, no, or all") {
		t.Fatalf("expected invalid-answer guidance, got %q", stdout.String())
	}
}

func TestRunSkillFailsWhenAllDetectedTargetsAreSkipped(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	for _, rel := range []string{
		filepath.Join(".codex", "skills", "using-workboard"),
		filepath.Join(".claude", "skills", "using-workboard"),
	} {
		skillDir := filepath.Join(home, rel)
		mustMkdirAll(t, skillDir)
		writeFile(t, filepath.Join(skillDir, "SKILL.md"), "keep me\n")
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := app.RunWithIO([]string{"skill"}, strings.NewReader("no\nno\n"), &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("expected skill to fail when all targets are skipped, got exit code %d", exitCode)
	}

	if !strings.Contains(stdout.String(), "skipped using-workboard at") {
		t.Fatalf("expected skipped stdout, got %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "not installed or overwritten") {
		t.Fatalf("expected skipped-all error, got %q", stderr.String())
	}
}

func TestRunSkillFailsWhenNoSupportedHomesExist(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := app.Run([]string{"skill"}, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("expected skill to fail when no supported homes exist, got exit code %d", exitCode)
	}

	if stdout.Len() != 0 {
		t.Fatalf("expected no stdout when no homes are present, got %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "no supported skill homes found") {
		t.Fatalf("expected no-supported-homes error, got %q", stderr.String())
	}
}

func TestRunSkillFailsWhenPromptRequiresInteractiveStdin(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	skillDir := filepath.Join(home, ".codex", "skills", "using-workboard")
	mustMkdirAll(t, skillDir)
	writeFile(t, filepath.Join(skillDir, "SKILL.md"), "keep me\n")

	inputFile, err := os.CreateTemp(t.TempDir(), "skill-input-*.txt")
	if err != nil {
		t.Fatalf("create temp input file: %v", err)
	}
	defer inputFile.Close()
	if _, err := inputFile.WriteString("yes\n"); err != nil {
		t.Fatalf("write temp input file: %v", err)
	}
	if _, err := inputFile.Seek(0, 0); err != nil {
		t.Fatalf("rewind temp input file: %v", err)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := app.RunWithIO([]string{"skill"}, inputFile, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("expected skill to fail for non-interactive prompt input, got exit code %d", exitCode)
	}

	contents, err := os.ReadFile(filepath.Join(skillDir, "SKILL.md"))
	if err != nil {
		t.Fatalf("read existing codex skill: %v", err)
	}
	if string(contents) != "keep me\n" {
		t.Fatalf("expected existing codex skill to remain unchanged, got %q", string(contents))
	}
	if !strings.Contains(stderr.String(), "interactive stdin is required") {
		t.Fatalf("expected non-interactive error, got %q", stderr.String())
	}
}

func TestRunEventAppendsEventWithExplicitTypeAndPayloads(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Evented ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{
		"event", root, "T-0001",
		"--actor", "codex-main",
		"--type", "agent",
		"--kind", "worklog",
		"--summary", "Investigated parser behavior",
		"--payload", "outcome=partial",
		"--payload", "next_step=add-tests",
	}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected event to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}
	if !strings.Contains(stdout.String(), "T-0001") || !strings.Contains(stdout.String(), "codex-main") {
		t.Fatalf("expected concise event success output mentioning ticket and actor, got %q", stdout.String())
	}

	eventPaths := mustListYAMLFiles(t, filepath.Join(root, "tickets", "T-0001", "events"))
	if len(eventPaths) != 1 {
		t.Fatalf("expected one event file, got %d", len(eventPaths))
	}

	event := mustParseEvent(t, eventPaths[0])
	if event.Version != 1 {
		t.Fatalf("expected event version 1, got %d", event.Version)
	}
	if event.TicketID != "T-0001" {
		t.Fatalf("expected ticket id T-0001, got %q", event.TicketID)
	}
	if event.Actor.ID != "codex-main" {
		t.Fatalf("expected actor id codex-main, got %q", event.Actor.ID)
	}
	if event.Actor.Type != "agent" {
		t.Fatalf("expected actor type agent, got %q", event.Actor.Type)
	}
	if event.Kind != "worklog" {
		t.Fatalf("expected kind worklog, got %q", event.Kind)
	}
	if event.Summary != "Investigated parser behavior" {
		t.Fatalf("expected summary to be preserved, got %q", event.Summary)
	}

	outcome, ok := event.Payload["outcome"].(string)
	if !ok || outcome != "partial" {
		t.Fatalf("expected payload outcome=partial, got %#v", event.Payload["outcome"])
	}
	nextStep, ok := event.Payload["next_step"].(string)
	if !ok || nextStep != "add-tests" {
		t.Fatalf("expected payload next_step=add-tests, got %#v", event.Payload["next_step"])
	}
}

func TestRunEventUsesRedirectedWorkboardRoot(t *testing.T) {
	tempRoot := t.TempDir()
	projectRoot := filepath.Join(tempRoot, "project")
	boardRoot := filepath.Join(tempRoot, "board")
	mustMkdirAll(t, projectRoot)

	if code := app.Run([]string{"init", boardRoot}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", boardRoot, "Redirected event ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}

	relativeBoardPath, err := filepath.Rel(projectRoot, boardRoot)
	if err != nil {
		t.Fatalf("relative path: %v", err)
	}
	writeFile(t, filepath.Join(projectRoot, ".workboard"), relativeBoardPath+"\n")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{
		"event", projectRoot, "T-0001",
		"--actor", "codex-main",
		"--kind", "worklog",
		"--summary", "Recorded through redirect",
		"--payload", "outcome=ok",
	}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected redirected event to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	eventPaths := mustListYAMLFiles(t, filepath.Join(boardRoot, "tickets", "T-0001", "events"))
	if len(eventPaths) != 1 {
		t.Fatalf("expected one event file in redirected board, got %d", len(eventPaths))
	}
	if _, err := os.Stat(filepath.Join(projectRoot, "tickets")); !os.IsNotExist(err) {
		t.Fatalf("expected project root to remain non-board directory, stat err=%v", err)
	}
}

func TestRunEventDefaultsActorTypeToAgent(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Evented ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}

	exitCode := app.Run([]string{
		"event", root, "T-0001",
		"--actor", "codex-main",
		"--kind", "worklog",
		"--summary", "Default actor type test",
		"--payload", "outcome=ok",
	}, &bytes.Buffer{}, &bytes.Buffer{})
	if exitCode != 0 {
		t.Fatalf("expected event to succeed, got exit code %d", exitCode)
	}

	eventPaths := mustListYAMLFiles(t, filepath.Join(root, "tickets", "T-0001", "events"))
	if len(eventPaths) != 1 {
		t.Fatalf("expected one event file, got %d", len(eventPaths))
	}
	event := mustParseEvent(t, eventPaths[0])
	if event.Actor.Type != "agent" {
		t.Fatalf("expected default actor type agent, got %q", event.Actor.Type)
	}
}

func TestRunEventExplicitActorOverridesEnvironmentAndCodexThreadID(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Evented ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}

	t.Setenv("WORKBOARD_ACTOR_ID", "env-actor")
	t.Setenv("CODEX_THREAD_ID", "019cf268-423f-74d1-a9ba-1a04903d84af")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{
		"event", root, "T-0001",
		"--actor", "explicit-actor",
		"--kind", "worklog",
		"--summary", "Explicit actor precedence test",
		"--payload", "outcome=ok",
	}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected event to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}
	if !strings.Contains(stdout.String(), "explicit-actor") {
		t.Fatalf("expected output to mention explicit actor, got %q", stdout.String())
	}

	eventPaths := mustListYAMLFiles(t, filepath.Join(root, "tickets", "T-0001", "events"))
	if len(eventPaths) != 1 {
		t.Fatalf("expected one event file, got %d", len(eventPaths))
	}
	if !strings.Contains(filepath.Base(eventPaths[0]), "__explicit-actor__") {
		t.Fatalf("expected event filename to use explicit actor, got %q", filepath.Base(eventPaths[0]))
	}

	event := mustParseEvent(t, eventPaths[0])
	if event.Actor.ID != "explicit-actor" {
		t.Fatalf("expected explicit actor to win precedence, got %q", event.Actor.ID)
	}
}

func TestRunEventAcceptsEmptyPayloadValues(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Evented ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}

	exitCode := app.Run([]string{
		"event", root, "T-0001",
		"--actor", "codex-main",
		"--kind", "worklog",
		"--summary", "Empty payload value test",
		"--payload", "note=",
	}, &bytes.Buffer{}, &bytes.Buffer{})
	if exitCode != 0 {
		t.Fatalf("expected event with empty payload value to succeed, got exit code %d", exitCode)
	}

	eventPaths := mustListYAMLFiles(t, filepath.Join(root, "tickets", "T-0001", "events"))
	if len(eventPaths) != 1 {
		t.Fatalf("expected one event file, got %d", len(eventPaths))
	}
	event := mustParseEvent(t, eventPaths[0])
	note, ok := event.Payload["note"].(string)
	if !ok || note != "" {
		t.Fatalf("expected payload note to be empty string, got %#v", event.Payload["note"])
	}
}

func TestRunEventRejectsDuplicatePayloadKeysWithoutWrites(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Evented ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{
		"event", root, "T-0001",
		"--actor", "codex-main",
		"--kind", "worklog",
		"--summary", "Duplicate payload key test",
		"--payload", "outcome=partial",
		"--payload", "outcome=done",
	}, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("expected duplicate payload keys to fail with exit code 1, got %d stderr=%q", exitCode, stderr.String())
	}

	eventPaths := mustListYAMLFiles(t, filepath.Join(root, "tickets", "T-0001", "events"))
	if len(eventPaths) != 0 {
		t.Fatalf("expected no event files to be written, got %d", len(eventPaths))
	}
}

func TestRunEventRejectsWhitespaceNormalizedDuplicatePayloadKeysWithoutWrites(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Evented ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{
		"event", root, "T-0001",
		"--actor", "codex-main",
		"--kind", "worklog",
		"--summary", "Duplicate payload key normalization test",
		"--payload", "owner =alice",
		"--payload", "owner=bob",
	}, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("expected normalized duplicate payload keys to fail with exit code 1, got %d stderr=%q", exitCode, stderr.String())
	}
	if !strings.Contains(stderr.String(), `duplicate payload key "owner"`) {
		t.Fatalf("expected duplicate payload key error, got %q", stderr.String())
	}

	eventPaths := mustListYAMLFiles(t, filepath.Join(root, "tickets", "T-0001", "events"))
	if len(eventPaths) != 0 {
		t.Fatalf("expected no event files to be written, got %d", len(eventPaths))
	}
}

func TestRunEventRejectsMissingTicketWithoutWrites(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Existing ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{
		"event", root, "T-0002",
		"--actor", "codex-main",
		"--kind", "worklog",
		"--summary", "Missing ticket test",
		"--payload", "outcome=none",
	}, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("expected missing ticket to fail with exit code 1, got %d stderr=%q", exitCode, stderr.String())
	}

	eventPaths := mustListYAMLFiles(t, filepath.Join(root, "tickets", "T-0001", "events"))
	if len(eventPaths) != 0 {
		t.Fatalf("expected no event files on existing tickets, got %d", len(eventPaths))
	}
	if _, err := os.Stat(filepath.Join(root, "tickets", "T-0002")); !os.IsNotExist(err) {
		t.Fatalf("expected missing ticket path to remain absent, stat err=%v", err)
	}
}

func TestRunEventOutputValidates(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Evented ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{
		"event", root, "T-0001",
		"--actor", "codex-main",
		"--kind", "worklog",
		"--summary", "Validation test",
		"--payload", "outcome=ok",
	}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected event to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	var validateStdout bytes.Buffer
	var validateStderr bytes.Buffer
	validateCode := app.Run([]string{"validate", root}, &validateStdout, &validateStderr)
	if validateCode != 0 {
		t.Fatalf("expected validate to accept event output, got exit code %d stderr=%q", validateCode, validateStderr.String())
	}
}

func TestClaimCreatesClaimAndEventWithDefaultTTL(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Claimed ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"claim", root, "T-0001", "--actor", "codex-main"}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected claim to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	claim := mustParseClaim(t, filepath.Join(root, "tickets", "T-0001", "claims", "codex-main.yaml"))
	if claim.ActorType != "agent" {
		t.Fatalf("expected default actor type agent, got %q", claim.ActorType)
	}
	if got, want := strings.Join(claim.Intent, ","), "implement"; got != want {
		t.Fatalf("expected default intent %q, got %q", want, got)
	}
	acquiredAt, err := parser.ParseUTCTimestamp(claim.AcquiredAt)
	if err != nil {
		t.Fatalf("expected acquired_at to be UTC RFC3339: %v", err)
	}
	expiresAt, err := parser.ParseUTCTimestamp(claim.ExpiresAt)
	if err != nil {
		t.Fatalf("expected expires_at to be UTC RFC3339: %v", err)
	}
	if expiresAt.Sub(acquiredAt) != 45*time.Minute {
		t.Fatalf("expected default ttl of 45 minutes, got %s", expiresAt.Sub(acquiredAt))
	}

	eventPaths := mustListYAMLFiles(t, filepath.Join(root, "tickets", "T-0001", "events"))
	if len(eventPaths) != 1 {
		t.Fatalf("expected one event file, got %d", len(eventPaths))
	}
	event := mustParseEvent(t, eventPaths[0])
	if event.Kind != "claim-acquired" {
		t.Fatalf("expected claim-acquired event, got %q", event.Kind)
	}
	if event.Actor.ID != "codex-main" {
		t.Fatalf("expected event actor codex-main, got %q", event.Actor.ID)
	}
}

func TestClaimResolvesActorFromWorkboardEnvBeforeCodexThreadID(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Claimed ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}

	t.Setenv("WORKBOARD_ACTOR_ID", "env-actor")
	t.Setenv("CODEX_THREAD_ID", "019cf268-423f-74d1-a9ba-1a04903d84af")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"claim", root, "T-0001"}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected claim to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}
	if !strings.Contains(stdout.String(), "env-actor") {
		t.Fatalf("expected output to mention env actor, got %q", stdout.String())
	}

	claim := mustParseClaim(t, filepath.Join(root, "tickets", "T-0001", "claims", "env-actor.yaml"))
	if claim.ActorID != "env-actor" {
		t.Fatalf("expected env actor to win precedence, got %q", claim.ActorID)
	}

	eventPaths := mustListYAMLFiles(t, filepath.Join(root, "tickets", "T-0001", "events"))
	if len(eventPaths) != 1 {
		t.Fatalf("expected one event file, got %d", len(eventPaths))
	}
	if !strings.Contains(filepath.Base(eventPaths[0]), "__env-actor__") {
		t.Fatalf("expected event filename to use env actor, got %q", filepath.Base(eventPaths[0]))
	}
	event := mustParseEvent(t, eventPaths[0])
	if event.Actor.ID != "env-actor" {
		t.Fatalf("expected event actor env-actor, got %q", event.Actor.ID)
	}
}

func TestClaimDerivesActorFromCodexThreadID(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Claimed ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}

	t.Setenv("WORKBOARD_ACTOR_ID", "")
	t.Setenv("CODEX_THREAD_ID", "019cf268-423f-74d1-a9ba-1a04903d84af")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"claim", root, "T-0001"}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected claim to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}
	if !strings.Contains(stdout.String(), "codex-019cf268") {
		t.Fatalf("expected output to mention derived codex actor, got %q", stdout.String())
	}

	claim := mustParseClaim(t, filepath.Join(root, "tickets", "T-0001", "claims", "codex-019cf268.yaml"))
	if claim.ActorID != "codex-019cf268" {
		t.Fatalf("expected derived actor id codex-019cf268, got %q", claim.ActorID)
	}
}

func TestClaimRejectsMissingActorSources(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Claimed ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}

	t.Setenv("WORKBOARD_ACTOR_ID", "")
	t.Setenv("CODEX_THREAD_ID", "")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"claim", root, "T-0001"}, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("expected claim without actor sources to fail, got exit code %d", exitCode)
	}
	if !strings.Contains(stderr.String(), "--actor") || !strings.Contains(stderr.String(), "WORKBOARD_ACTOR_ID") {
		t.Fatalf("expected missing actor guidance in error, got %q", stderr.String())
	}
}

func TestClaimHonorsTTLOverrideAndRepeatedIntentFlags(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Claimed ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{
		"claim", root, "T-0001",
		"--actor", "human-sid",
		"--type", "human",
		"--ttl-minutes", "30",
		"--intent", "implement",
		"--intent", "review",
	}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected claim to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	claim := mustParseClaim(t, filepath.Join(root, "tickets", "T-0001", "claims", "human-sid.yaml"))
	if claim.ActorType != "human" {
		t.Fatalf("expected actor type human, got %q", claim.ActorType)
	}
	if got, want := strings.Join(claim.Intent, ","), "implement,review"; got != want {
		t.Fatalf("expected intents %q, got %q", want, got)
	}
	acquiredAt, _ := parser.ParseUTCTimestamp(claim.AcquiredAt)
	expiresAt, _ := parser.ParseUTCTimestamp(claim.ExpiresAt)
	if expiresAt.Sub(acquiredAt) != 30*time.Minute {
		t.Fatalf("expected ttl of 30 minutes, got %s", expiresAt.Sub(acquiredAt))
	}
}

func TestClaimRecordsContestedClaimAndReturnsNonWinning(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Claimed ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}

	ticketDir := filepath.Join(root, "tickets", "T-0001")
	writeClaimFixture(t, filepath.Join(ticketDir, "claims", "alpha.yaml"), "claim_01HR1111111111111111111111", "T-0001", "alpha", "agent", "2026-03-13T18:00:00Z", "2099-03-13T19:00:00Z", []string{"implement"}, "active")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"claim", root, "T-0001", "--actor", "zeta"}, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("expected contested claim to return exit code 1, got %d", exitCode)
	}
	if !strings.Contains(stderr.String(), "alpha") {
		t.Fatalf("expected conflict output to mention winning actor alpha, got %q", stderr.String())
	}

	claim := mustParseClaim(t, filepath.Join(ticketDir, "claims", "zeta.yaml"))
	if claim.Status != "active" {
		t.Fatalf("expected losing claim to remain active, got %q", claim.Status)
	}
	eventPaths := mustListYAMLFiles(t, filepath.Join(ticketDir, "events"))
	if len(eventPaths) != 1 {
		t.Fatalf("expected one event file for the losing claim, got %d", len(eventPaths))
	}
}

func TestClaimIgnoresExpiredImplementationClaims(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Claimed ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}

	ticketDir := filepath.Join(root, "tickets", "T-0001")
	writeClaimFixture(t, filepath.Join(ticketDir, "claims", "alpha.yaml"), "claim_01HR1111111111111111111111", "T-0001", "alpha", "agent", "2026-03-12T18:00:00Z", "2026-03-12T18:30:00Z", []string{"implement"}, "active")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"claim", root, "T-0001", "--actor", "codex-main"}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected claim to ignore expired claims, got exit code %d stderr=%q", exitCode, stderr.String())
	}
}

func TestClaimUsesLexicalTieBreakForEqualExistingClaims(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Claimed ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}

	ticketDir := filepath.Join(root, "tickets", "T-0001")
	acquiredAt := "2026-03-13T18:00:00Z"
	expiresAt := "2099-03-13T19:00:00Z"
	writeClaimFixture(t, filepath.Join(ticketDir, "claims", "alpha.yaml"), "claim_01HR1111111111111111111111", "T-0001", "alpha", "agent", acquiredAt, expiresAt, []string{"implement"}, "active")
	writeClaimFixture(t, filepath.Join(ticketDir, "claims", "zeta.yaml"), "claim_01HR2222222222222222222222", "T-0001", "zeta", "agent", acquiredAt, expiresAt, []string{"implement"}, "active")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"claim", root, "T-0001", "--actor", "omega"}, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("expected contested claim to return exit code 1, got %d", exitCode)
	}
	if !strings.Contains(stderr.String(), "alpha") {
		t.Fatalf("expected tie-break output to mention alpha, got %q", stderr.String())
	}
}

func TestClaimAllowsImplementationClaimAlongsideNonImplementClaim(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Claimed ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}

	ticketDir := filepath.Join(root, "tickets", "T-0001")
	writeClaimFixture(t, filepath.Join(ticketDir, "claims", "reviewer.yaml"), "claim_01HR3333333333333333333333", "T-0001", "reviewer", "agent", "2026-03-13T18:00:00Z", "2099-03-13T19:00:00Z", []string{"review"}, "active")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"claim", root, "T-0001", "--actor", "codex-main"}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected non-implement claim not to block implementation claim, got exit code %d stderr=%q", exitCode, stderr.String())
	}
}

func TestReleaseMarksClaimReleasedAndAppendsEvent(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Claimed ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}

	ticketDir := filepath.Join(root, "tickets", "T-0001")
	writeClaimFixture(t, filepath.Join(ticketDir, "claims", "codex-main.yaml"), "claim_01HR1111111111111111111111", "T-0001", "codex-main", "agent", "2026-03-13T18:00:00Z", "2099-03-13T19:00:00Z", []string{"implement"}, "active")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"release", root, "T-0001", "--actor", "codex-main"}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected release to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	claim := mustParseClaim(t, filepath.Join(ticketDir, "claims", "codex-main.yaml"))
	if claim.Status != "released" {
		t.Fatalf("expected claim status released, got %q", claim.Status)
	}
	eventPaths := mustListYAMLFiles(t, filepath.Join(ticketDir, "events"))
	if len(eventPaths) != 1 {
		t.Fatalf("expected one release event file, got %d", len(eventPaths))
	}
	event := mustParseEvent(t, eventPaths[0])
	if event.Kind != "claim-released" {
		t.Fatalf("expected claim-released event, got %q", event.Kind)
	}
}

func TestReleaseRejectsMissingActiveClaim(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Claimed ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"release", root, "T-0001", "--actor", "codex-main"}, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("expected release without active claim to fail, got exit code %d", exitCode)
	}
	if !strings.Contains(stderr.String(), "no active claim") {
		t.Fatalf("expected missing active claim error, got %q", stderr.String())
	}
}

func TestReleaseResolvesActorFromCodexThreadID(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Claimed ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}

	ticketDir := filepath.Join(root, "tickets", "T-0001")
	writeClaimFixture(t, filepath.Join(ticketDir, "claims", "codex-019cf268.yaml"), "claim_01HR1111111111111111111111", "T-0001", "codex-019cf268", "agent", "2026-03-13T18:00:00Z", "2099-03-13T19:00:00Z", []string{"implement"}, "active")

	t.Setenv("CODEX_THREAD_ID", "019cf268-423f-74d1-a9ba-1a04903d84af")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"release", root, "T-0001"}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected release to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	claim := mustParseClaim(t, filepath.Join(ticketDir, "claims", "codex-019cf268.yaml"))
	if claim.Status != "released" {
		t.Fatalf("expected derived actor claim to be released, got %q", claim.Status)
	}
}

func TestRenewExtendsActiveClaimAndPreservesMetadata(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Renewed ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}

	ticketDir := filepath.Join(root, "tickets", "T-0001")
	claimID := "claim_01HR1111111111111111111111"
	acquiredAt := time.Now().UTC().Add(-10 * time.Minute).Truncate(time.Second)
	expiresAt := time.Now().UTC().Add(5 * time.Minute).Truncate(time.Second)
	writeClaimFixture(t, filepath.Join(ticketDir, "claims", "human-sid.yaml"), claimID, "T-0001", "human-sid", "human", acquiredAt.Format(time.RFC3339), expiresAt.Format(time.RFC3339), []string{"implement", "review"}, "active")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	before := time.Now().UTC().Truncate(time.Second)
	exitCode := app.Run([]string{"renew", root, "T-0001", "--actor", "human-sid"}, &stdout, &stderr)
	after := time.Now().UTC().Truncate(time.Second)
	if exitCode != 0 {
		t.Fatalf("expected renew to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	claim := mustParseClaim(t, filepath.Join(ticketDir, "claims", "human-sid.yaml"))
	if claim.ClaimID != claimID {
		t.Fatalf("expected claim id %q to be preserved, got %q", claimID, claim.ClaimID)
	}
	if claim.ActorType != "human" {
		t.Fatalf("expected actor type human to be preserved, got %q", claim.ActorType)
	}
	if claim.AcquiredAt != acquiredAt.Format(time.RFC3339) {
		t.Fatalf("expected acquired_at %q to be preserved, got %q", acquiredAt.Format(time.RFC3339), claim.AcquiredAt)
	}
	if got, want := strings.Join(claim.Intent, ","), "implement,review"; got != want {
		t.Fatalf("expected intents %q to be preserved, got %q", want, got)
	}

	newExpiresAt, err := parser.ParseUTCTimestamp(claim.ExpiresAt)
	if err != nil {
		t.Fatalf("parse renewed expires_at: %v", err)
	}
	if !newExpiresAt.After(expiresAt) {
		t.Fatalf("expected renewed expires_at to be later than %s, got %s", expiresAt, newExpiresAt)
	}
	if newExpiresAt.Before(before.Add(45*time.Minute)) || newExpiresAt.After(after.Add(45*time.Minute)) {
		t.Fatalf("expected renewed expiry to reflect the default ttl window, got %s (before=%s after=%s)", newExpiresAt, before, after)
	}

	eventPaths := mustListYAMLFiles(t, filepath.Join(ticketDir, "events"))
	if len(eventPaths) != 1 {
		t.Fatalf("expected one renewal event file, got %d", len(eventPaths))
	}
	event := mustParseEvent(t, eventPaths[0])
	if event.Kind != "claim-renewed" {
		t.Fatalf("expected claim-renewed event, got %q", event.Kind)
	}
	if event.Actor.ID != "human-sid" || event.Actor.Type != "human" {
		t.Fatalf("expected event actor human-sid/human, got %+v", event.Actor)
	}
	previousExpiresAt, ok := event.Payload["previous_expires_at"].(string)
	if !ok || previousExpiresAt != expiresAt.Format(time.RFC3339) {
		t.Fatalf("expected previous_expires_at %q, got %#v", expiresAt.Format(time.RFC3339), event.Payload["previous_expires_at"])
	}
	newExpiresAtValue, ok := event.Payload["new_expires_at"].(string)
	if !ok || newExpiresAtValue != claim.ExpiresAt {
		t.Fatalf("expected new_expires_at %q, got %#v", claim.ExpiresAt, event.Payload["new_expires_at"])
	}
}

func TestRenewHonorsTTLOverride(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Renewed ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}

	ticketDir := filepath.Join(root, "tickets", "T-0001")
	writeClaimFixture(t, filepath.Join(ticketDir, "claims", "codex-main.yaml"), "claim_01HR1111111111111111111111", "T-0001", "codex-main", "agent", time.Now().UTC().Add(-15*time.Minute).Truncate(time.Second).Format(time.RFC3339), time.Now().UTC().Add(5*time.Minute).Truncate(time.Second).Format(time.RFC3339), []string{"implement"}, "active")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	before := time.Now().UTC().Truncate(time.Second)
	exitCode := app.Run([]string{"renew", root, "T-0001", "--actor", "codex-main", "--ttl-minutes", "90"}, &stdout, &stderr)
	after := time.Now().UTC().Truncate(time.Second)
	if exitCode != 0 {
		t.Fatalf("expected renew to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	claim := mustParseClaim(t, filepath.Join(ticketDir, "claims", "codex-main.yaml"))
	newExpiresAt, err := parser.ParseUTCTimestamp(claim.ExpiresAt)
	if err != nil {
		t.Fatalf("parse renewed expires_at: %v", err)
	}
	if newExpiresAt.Before(before.Add(90*time.Minute)) || newExpiresAt.After(after.Add(90*time.Minute)) {
		t.Fatalf("expected renewed expiry to reflect the ttl override, got %s (before=%s after=%s)", newExpiresAt, before, after)
	}
}

func TestRenewRejectsMissingActiveClaim(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Renewed ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"renew", root, "T-0001", "--actor", "codex-main"}, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("expected renew without active claim to fail, got exit code %d", exitCode)
	}
}

func TestRenewRejectsReleasedClaim(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Renewed ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}

	ticketDir := filepath.Join(root, "tickets", "T-0001")
	originalExpiresAt := time.Now().UTC().Add(5 * time.Minute).Truncate(time.Second).Format(time.RFC3339)
	writeClaimFixture(t, filepath.Join(ticketDir, "claims", "codex-main.yaml"), "claim_01HR1111111111111111111111", "T-0001", "codex-main", "agent", time.Now().UTC().Add(-10*time.Minute).Truncate(time.Second).Format(time.RFC3339), originalExpiresAt, []string{"implement"}, "released")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"renew", root, "T-0001", "--actor", "codex-main"}, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("expected renew on a released claim to fail, got exit code %d", exitCode)
	}

	claim := mustParseClaim(t, filepath.Join(ticketDir, "claims", "codex-main.yaml"))
	if claim.ExpiresAt != originalExpiresAt {
		t.Fatalf("expected released claim to remain unchanged, got expires_at %q", claim.ExpiresAt)
	}
}

func TestRenewRejectsExpiredClaim(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Renewed ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}

	ticketDir := filepath.Join(root, "tickets", "T-0001")
	originalExpiresAt := time.Now().UTC().Add(-5 * time.Minute).Truncate(time.Second).Format(time.RFC3339)
	writeClaimFixture(t, filepath.Join(ticketDir, "claims", "codex-main.yaml"), "claim_01HR1111111111111111111111", "T-0001", "codex-main", "agent", time.Now().UTC().Add(-30*time.Minute).Truncate(time.Second).Format(time.RFC3339), originalExpiresAt, []string{"implement"}, "active")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"renew", root, "T-0001", "--actor", "codex-main"}, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("expected renew on an expired claim to fail, got exit code %d", exitCode)
	}
	if !strings.Contains(stderr.String(), "expired") {
		t.Fatalf("expected expired-claim error, got %q", stderr.String())
	}

	claim := mustParseClaim(t, filepath.Join(ticketDir, "claims", "codex-main.yaml"))
	if claim.ExpiresAt != originalExpiresAt {
		t.Fatalf("expected expired claim to remain unchanged, got expires_at %q", claim.ExpiresAt)
	}
}

func TestRenewRejectsNonWinningImplementationClaim(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Renewed ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}

	ticketDir := filepath.Join(root, "tickets", "T-0001")
	writeClaimFixture(t, filepath.Join(ticketDir, "claims", "alpha.yaml"), "claim_01HR1111111111111111111111", "T-0001", "alpha", "agent", time.Now().UTC().Add(-30*time.Minute).Truncate(time.Second).Format(time.RFC3339), time.Now().UTC().Add(30*time.Minute).Truncate(time.Second).Format(time.RFC3339), []string{"implement"}, "active")
	losingClaimPath := filepath.Join(ticketDir, "claims", "codex-main.yaml")
	originalExpiresAt := time.Now().UTC().Add(5 * time.Minute).Truncate(time.Second).Format(time.RFC3339)
	writeClaimFixture(t, losingClaimPath, "claim_01HR2222222222222222222222", "T-0001", "codex-main", "agent", time.Now().UTC().Add(-10*time.Minute).Truncate(time.Second).Format(time.RFC3339), originalExpiresAt, []string{"implement"}, "active")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"renew", root, "T-0001", "--actor", "codex-main"}, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("expected renew for a non-winning implementation claim to fail, got exit code %d", exitCode)
	}
	if !strings.Contains(stderr.String(), "alpha") {
		t.Fatalf("expected non-winning error to mention alpha, got %q", stderr.String())
	}

	claim := mustParseClaim(t, losingClaimPath)
	if claim.ExpiresAt != originalExpiresAt {
		t.Fatalf("expected losing claim to remain unchanged, got expires_at %q", claim.ExpiresAt)
	}
	if eventPaths := mustListYAMLFiles(t, filepath.Join(ticketDir, "events")); len(eventPaths) != 0 {
		t.Fatalf("expected no event to be written for a rejected renewal, got %d", len(eventPaths))
	}
}

func TestRenewUsesWorkboardRedirect(t *testing.T) {
	tempRoot := t.TempDir()
	projectRoot := filepath.Join(tempRoot, "project")
	boardRoot := filepath.Join(tempRoot, "board")
	mustMkdirAll(t, projectRoot)

	if code := app.Run([]string{"init", boardRoot}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", boardRoot, "Redirected ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}

	ticketDir := filepath.Join(boardRoot, "tickets", "T-0001")
	writeClaimFixture(t, filepath.Join(ticketDir, "claims", "codex-main.yaml"), "claim_01HR1111111111111111111111", "T-0001", "codex-main", "agent", time.Now().UTC().Add(-15*time.Minute).Truncate(time.Second).Format(time.RFC3339), time.Now().UTC().Add(5*time.Minute).Truncate(time.Second).Format(time.RFC3339), []string{"implement"}, "active")

	relativeBoardPath, err := filepath.Rel(projectRoot, boardRoot)
	if err != nil {
		t.Fatalf("relative path: %v", err)
	}
	writeFile(t, filepath.Join(projectRoot, ".workboard"), relativeBoardPath+"\n")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"renew", projectRoot, "T-0001", "--actor", "codex-main"}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected redirected renew to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	if eventPaths := mustListYAMLFiles(t, filepath.Join(ticketDir, "events")); len(eventPaths) != 1 {
		t.Fatalf("expected one renewal event in redirected board, got %d", len(eventPaths))
	}
}

func TestRenewResolvesActorFromWorkboardEnv(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Renewed ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}

	ticketDir := filepath.Join(root, "tickets", "T-0001")
	writeClaimFixture(t, filepath.Join(ticketDir, "claims", "env-actor.yaml"), "claim_01HR1111111111111111111111", "T-0001", "env-actor", "agent", time.Now().UTC().Add(-15*time.Minute).Truncate(time.Second).Format(time.RFC3339), time.Now().UTC().Add(5*time.Minute).Truncate(time.Second).Format(time.RFC3339), []string{"implement"}, "active")

	t.Setenv("WORKBOARD_ACTOR_ID", "env-actor")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"renew", root, "T-0001"}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected renew to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	claim := mustParseClaim(t, filepath.Join(ticketDir, "claims", "env-actor.yaml"))
	newExpiresAt, err := parser.ParseUTCTimestamp(claim.ExpiresAt)
	if err != nil {
		t.Fatalf("parse renewed expires_at: %v", err)
	}
	if !newExpiresAt.After(time.Now().UTC().Add(30 * time.Minute)) {
		t.Fatalf("expected renewed expiry to move forward, got %s", newExpiresAt)
	}

	eventPaths := mustListYAMLFiles(t, filepath.Join(ticketDir, "events"))
	if len(eventPaths) != 1 {
		t.Fatalf("expected one renewal event, got %d", len(eventPaths))
	}
	event := mustParseEvent(t, eventPaths[0])
	if event.Actor.ID != "env-actor" {
		t.Fatalf("expected renewal event to use env actor, got %q", event.Actor.ID)
	}
}

func TestClaimUsesWorkboardRedirect(t *testing.T) {
	tempRoot := t.TempDir()
	projectRoot := filepath.Join(tempRoot, "project")
	boardRoot := filepath.Join(tempRoot, "board")
	mustMkdirAll(t, projectRoot)

	if code := app.Run([]string{"init", boardRoot}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", boardRoot, "Redirected ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected new to succeed, got %d", code)
	}

	relativeBoardPath, err := filepath.Rel(projectRoot, boardRoot)
	if err != nil {
		t.Fatalf("relative path: %v", err)
	}
	writeFile(t, filepath.Join(projectRoot, ".workboard"), relativeBoardPath+"\n")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"claim", projectRoot, "T-0001", "--actor", "codex-main"}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected redirected claim to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	if _, err := os.Stat(filepath.Join(boardRoot, "tickets", "T-0001", "claims", "codex-main.yaml")); err != nil {
		t.Fatalf("expected redirected claim file to exist: %v", err)
	}
}

func TestValidateUsesWorkboardRedirect(t *testing.T) {
	tempRoot := t.TempDir()
	projectRoot := filepath.Join(tempRoot, "project")
	boardRoot := filepath.Join(tempRoot, "board")
	mustMkdirAll(t, projectRoot)

	if code := app.Run([]string{"init", boardRoot}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}

	relativeBoardPath, err := filepath.Rel(projectRoot, boardRoot)
	if err != nil {
		t.Fatalf("relative path: %v", err)
	}
	writeFile(t, filepath.Join(projectRoot, ".workboard"), relativeBoardPath+"\n")

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := app.Run([]string{"validate", projectRoot}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected validate to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	if !strings.Contains(stdout.String(), "validation ok") {
		t.Fatalf("expected validation success output, got %q", stdout.String())
	}
}

func TestCommandsRejectEmptyWorkboardRedirect(t *testing.T) {
	projectRoot := filepath.Join(t.TempDir(), "project")
	mustMkdirAll(t, projectRoot)
	writeFile(t, filepath.Join(projectRoot, ".workboard"), "  \n")

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := app.Run([]string{"validate", projectRoot}, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("expected validate to fail for empty .workboard, got exit code %d", exitCode)
	}

	if !strings.Contains(stderr.String(), ".workboard must not be empty") {
		t.Fatalf("expected targeted .workboard error, got %q", stderr.String())
	}
}

func TestValidateAcceptsFreshScaffold(t *testing.T) {
	root := t.TempDir()

	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := app.Run([]string{"validate", root}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected validate to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}

	if !strings.Contains(stdout.String(), "validation ok") {
		t.Fatalf("expected validate success output, got %q", stdout.String())
	}
}

func TestValidateAcceptsPopulatedBoardAndWindowsStyleRefs(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}

	writeFile(t, filepath.Join(root, "agents", "codex-main.yaml"), strings.Join([]string{
		"version: 1",
		"id: codex-main",
		"name: Codex Main",
		"type: agent",
		"",
	}, "\n"))

	ticketDir := filepath.Join(root, "tickets", "T-0001")
	mustMkdirAll(t, filepath.Join(ticketDir, "claims"))
	mustMkdirAll(t, filepath.Join(ticketDir, "events"))

	writeFile(t, filepath.Join(ticketDir, "ticket.md"), strings.Join([]string{
		"---",
		"id: T-0001",
		"title: Add passwordless email login",
		"status: ready",
		"priority: P1",
		"created_at: 2026-03-12T18:02:11Z",
		"updated_at: 2026-03-12T18:14:03Z",
		"requester: human-sid",
		"owner: null",
		"labels: [auth, backend]",
		"dependencies: []",
		"blocked_by: []",
		"parent: null",
		"children: []",
		`spec: .\spec.md`,
		`plan: .\plan.md`,
		`result: .\result.md`,
		"---",
		"",
		"## Summary",
		"Users should be able to sign in with magic links.",
		"",
		"## Acceptance Criteria",
		"- Request email link",
		"- Expired links are rejected",
		"",
	}, "\n"))

	writeFile(t, filepath.Join(ticketDir, "spec.md"), strings.Join([]string{
		"---",
		"ticket_id: T-0001",
		"title: Passwordless login spec",
		"---",
		"",
		"## Summary",
		"Spec details.",
		"",
	}, "\n"))

	writeFile(t, filepath.Join(ticketDir, "plan.md"), strings.Join([]string{
		"---",
		"ticket_id: T-0001",
		"title: Passwordless login plan",
		"---",
		"",
		"## Summary",
		"Plan details.",
		"",
	}, "\n"))

	writeFile(t, filepath.Join(ticketDir, "result.md"), strings.Join([]string{
		"---",
		"ticket_id: T-0001",
		"title: Passwordless login result",
		"---",
		"",
		"## Summary",
		"Result details.",
		"",
	}, "\n"))

	writeFile(t, filepath.Join(ticketDir, "claims", "codex-main.yaml"), strings.Join([]string{
		"version: 1",
		"claim_id: claim_01HR1111111111111111111111",
		"ticket_id: T-0001",
		"actor_id: codex-main",
		"actor_type: agent",
		"acquired_at: 2026-03-12T18:21:00Z",
		"expires_at: 2026-03-12T19:06:00Z",
		"intent:",
		"  - implement",
		"status: active",
		"",
	}, "\n"))

	writeFile(t, filepath.Join(ticketDir, "events", "2026-03-12T18-20-44Z__codex-main__worklog.yaml"), strings.Join([]string{
		"version: 1",
		"event_id: evt_01HQ1111111111111111111111",
		"ticket_id: T-0001",
		"timestamp: 2026-03-12T18:20:44Z",
		"actor:",
		"  id: codex-main",
		"  type: agent",
		"kind: worklog",
		"summary: Implemented backend token generation and login endpoint",
		"payload:",
		"  outcome: partial",
		"",
	}, "\n"))

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := app.Run([]string{"validate", root}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected validate to succeed, got exit code %d stderr=%q", exitCode, stderr.String())
	}
}

func TestValidateRejectsDependencyCycles(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}

	for _, title := range []string{"First ticket", "Second ticket"} {
		if code := app.Run([]string{"new", root, title}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
			t.Fatalf("expected ticket creation to succeed, got %d", code)
		}
	}

	replaceInFile(t, filepath.Join(root, "tickets", "T-0001", "ticket.md"), "dependencies: []", "dependencies: [T-0002]")
	replaceInFile(t, filepath.Join(root, "tickets", "T-0002", "ticket.md"), "dependencies: []", "dependencies: [T-0001]")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"validate", root}, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("expected validate to fail for dependency cycles, got exit code %d", exitCode)
	}

	output := stderr.String()
	for _, expected := range []string{
		filepath.Join("tickets", "T-0001", "ticket.md") + ": dependency cycle detected",
		filepath.Join("tickets", "T-0002", "ticket.md") + ": dependency cycle detected",
	} {
		if !strings.Contains(output, expected) {
			t.Fatalf("expected output to contain %q, got %q", expected, output)
		}
	}
}

func TestValidateRejectsMissingParentTicket(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}
	if code := app.Run([]string{"new", root, "Child ticket"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected ticket creation to succeed, got %d", code)
	}

	replaceInFile(t, filepath.Join(root, "tickets", "T-0001", "ticket.md"), "parent: null", "parent: T-9999")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"validate", root}, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("expected validate to fail for missing parent, got exit code %d", exitCode)
	}
	if !strings.Contains(stderr.String(), `parent ticket "T-9999" does not exist`) {
		t.Fatalf("expected missing parent error, got %q", stderr.String())
	}
}

func TestValidateRejectsParentCycles(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}

	for _, title := range []string{"First ticket", "Second ticket"} {
		if code := app.Run([]string{"new", root, title}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
			t.Fatalf("expected ticket creation to succeed, got %d", code)
		}
	}

	replaceInFile(t, filepath.Join(root, "tickets", "T-0001", "ticket.md"), "parent: null", "parent: T-0002")
	replaceInFile(t, filepath.Join(root, "tickets", "T-0002", "ticket.md"), "parent: null", "parent: T-0001")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"validate", root}, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("expected validate to fail for parent cycles, got exit code %d", exitCode)
	}

	output := stderr.String()
	for _, expected := range []string{
		filepath.Join("tickets", "T-0001", "ticket.md") + ": parent cycle detected",
		filepath.Join("tickets", "T-0002", "ticket.md") + ": parent cycle detected",
	} {
		if !strings.Contains(output, expected) {
			t.Fatalf("expected output to contain %q, got %q", expected, output)
		}
	}
}

func TestValidateRejectsChildrenMirrorDrift(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}

	for _, title := range []string{"Parent ticket", "Child ticket"} {
		if code := app.Run([]string{"new", root, title}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
			t.Fatalf("expected ticket creation to succeed, got %d", code)
		}
	}

	replaceInFile(t, filepath.Join(root, "tickets", "T-0002", "ticket.md"), "parent: null", "parent: T-0001")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	exitCode := app.Run([]string{"validate", root}, &stdout, &stderr)
	if exitCode != 1 {
		t.Fatalf("expected validate to fail for children mirror drift, got exit code %d", exitCode)
	}
	if !strings.Contains(stderr.String(), `children must mirror canonical child parent links`) {
		t.Fatalf("expected children mirror drift error, got %q", stderr.String())
	}
}

func TestValidateAcceptsCRLFTicketMarkdown(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}

	writeFile(t, filepath.Join(root, "agents", "codex-main.yaml"), "version: 1\nid: codex-main\nname: Codex Main\ntype: agent\n")

	ticketDir := filepath.Join(root, "tickets", "T-0002")
	mustMkdirAll(t, filepath.Join(ticketDir, "claims"))
	mustMkdirAll(t, filepath.Join(ticketDir, "events"))

	ticketCRLF := strings.Join([]string{
		"---",
		"id: T-0002",
		"title: CRLF support",
		"status: ready",
		"priority: P2",
		"created_at: 2026-03-12T18:02:11Z",
		"updated_at: 2026-03-12T18:14:03Z",
		"requester: human-sid",
		"owner: null",
		"labels: []",
		"dependencies: []",
		"blocked_by: []",
		"parent: null",
		"children: []",
		"spec: spec.md",
		"plan: plan.md",
		"result: result.md",
		"---",
		"",
		"## Summary",
		"CRLF body.",
		"",
	}, "\r\n")
	writeFile(t, filepath.Join(ticketDir, "ticket.md"), ticketCRLF)
	writeFile(t, filepath.Join(ticketDir, "spec.md"), "---\r\nticket_id: T-0002\r\ntitle: Spec\r\n---\r\n")
	writeFile(t, filepath.Join(ticketDir, "plan.md"), "---\r\nticket_id: T-0002\r\ntitle: Plan\r\n---\r\n")
	writeFile(t, filepath.Join(ticketDir, "result.md"), "---\r\nticket_id: T-0002\r\ntitle: Result\r\n---\r\n")

	exitCode := app.Run([]string{"validate", root}, &bytes.Buffer{}, &bytes.Buffer{})
	if exitCode != 0 {
		t.Fatalf("expected CRLF markdown to validate, got %d", exitCode)
	}
}

func TestValidateReportsBrokenCanonicalFiles(t *testing.T) {
	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}

	writeFile(t, filepath.Join(root, "agents", "a.yaml"), "version: 1\nid: dupe\nname: A\ntype: agent\n")
	writeFile(t, filepath.Join(root, "agents", "b.yaml"), "version: 1\nid: dupe\nname: B\ntype: agent\n")

	ticketA := filepath.Join(root, "tickets", "T-0003")
	ticketB := filepath.Join(root, "tickets", "T-0004")
	mustMkdirAll(t, filepath.Join(ticketA, "claims"))
	mustMkdirAll(t, filepath.Join(ticketA, "events"))
	mustMkdirAll(t, filepath.Join(ticketB, "claims"))
	mustMkdirAll(t, filepath.Join(ticketB, "events"))

	writeFile(t, filepath.Join(ticketA, "ticket.md"), strings.Join([]string{
		"---",
		"id: T-0003",
		"title: Broken status",
		"status: no_such_status",
		"priority: P1",
		"created_at: 2026-03-12T18:02:11Z",
		"updated_at: 2026-03-12T18:14:03Z",
		"requester: human-sid",
		"owner: null",
		"labels: []",
		"dependencies: []",
		"blocked_by: []",
		"parent: null",
		"children: []",
		"spec: missing.md",
		"plan: plan.md",
		"result: result.md",
		"---",
		"",
		"## Summary",
		"Broken references.",
		"",
	}, "\n"))
	writeFile(t, filepath.Join(ticketA, "spec.md"), "---\nticket_id: T-9999\ntitle: Spec\n---\n")
	writeFile(t, filepath.Join(ticketA, "plan.md"), "---\nticket_id: T-0003\ntitle: Plan\n---\n")
	writeFile(t, filepath.Join(ticketA, "result.md"), "---\nticket_id: T-0003\ntitle: Result\n---\n")
	writeFile(t, filepath.Join(ticketA, "events", "bad.yaml"), "version: 1\nevent_id: evt_1\nticket_id: T-0003\ntimestamp: not-a-time\nactor:\n  id: codex\n  type: agent\nkind: worklog\nsummary: nope\n")
	writeFile(t, filepath.Join(ticketA, "claims", "bad.yaml"), "version: 1\nclaim_id: claim_1\nticket_id: T-0003\nactor_id: codex\nactor_type: agent\nacquired_at: 2026-03-12T18:21:00Z\nexpires_at: bad\nintent: [implement]\nstatus: active\n")

	writeFile(t, filepath.Join(ticketB, "ticket.md"), strings.Join([]string{
		"---",
		"id: T-0003",
		"title: Duplicate id",
		"status: ready",
		"priority: P9",
		"created_at: 2026-03-12T18:02:11Z",
		"updated_at: 2026-03-12T18:14:03Z",
		"requester: human-sid",
		"owner: null",
		"labels: []",
		"dependencies: []",
		"blocked_by: []",
		"parent: null",
		"children: []",
		"spec: spec.md",
		"plan: plan.md",
		"result: result.md",
		"---",
	}, "\n"))
	writeFile(t, filepath.Join(ticketB, "spec.md"), "---\nticket_id: T-0003\ntitle: Spec\n---\n")
	writeFile(t, filepath.Join(ticketB, "plan.md"), "---\nticket_id: T-0003\ntitle: Plan\n---\n")
	writeFile(t, filepath.Join(ticketB, "result.md"), "---\nticket_id: T-0003\ntitle: Result\n")

	var stdout bytes.Buffer
	var stderr bytes.Buffer

	exitCode := app.Run([]string{"validate", root}, &stdout, &stderr)
	if exitCode == 0 {
		t.Fatalf("expected validate to fail for broken canonical files")
	}

	output := stderr.String()
	for _, expected := range []string{
		filepath.Join("agents", "b.yaml") + ": duplicate agent id \"dupe\"",
		filepath.Join("tickets", "T-0003", "ticket.md") + ": unknown status \"no_such_status\"",
		filepath.Join("tickets", "T-0003", "ticket.md") + ": referenced spec file \"missing.md\" does not exist",
		filepath.Join("tickets", "T-0003", "spec.md") + ": ticket_id \"T-9999\" does not match ticket \"T-0003\"",
		filepath.Join("tickets", "T-0003", "events", "bad.yaml") + ": timestamp must be RFC3339 UTC",
		filepath.Join("tickets", "T-0003", "claims", "bad.yaml") + ": expires_at must be RFC3339 UTC",
		filepath.Join("tickets", "T-0004", "ticket.md") + ": duplicate ticket id \"T-0003\"",
		filepath.Join("tickets", "T-0004", "ticket.md") + ": unknown priority \"P9\"",
		filepath.Join("tickets", "T-0004", "result.md") + ": missing closing frontmatter delimiter",
	} {
		if !strings.Contains(output, expected) {
			t.Fatalf("expected output to contain %q, got %q", expected, output)
		}
	}
}

func mustMkdirAll(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
}

type ticketsByStatusIndexFile struct {
	GeneratedAt string                            `json:"generated_at"`
	Statuses    map[string][]projectedTicketIndex `json:"statuses"`
}

type projectedTicketIndex struct {
	ID             string                `json:"id"`
	Title          string                `json:"title"`
	Status         string                `json:"status"`
	Priority       string                `json:"priority"`
	Dependencies   []string              `json:"dependencies"`
	Ready          bool                  `json:"ready"`
	BlockedReasons []string              `json:"blocked_reasons"`
	ActiveClaims   []openClaimIndexEntry `json:"active_claims"`
	WinningClaim   *openClaimIndexEntry  `json:"winning_claim"`
	Contested      bool                  `json:"contested"`
	UpdatedAt      string                `json:"updated_at"`
	LastActivityAt string                `json:"last_activity_at"`
}

type openClaimsIndexFile struct {
	GeneratedAt string                `json:"generated_at"`
	Claims      []openClaimIndexEntry `json:"claims"`
}

type openClaimIndexEntry struct {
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

type agentPicklistIndexFile struct {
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

func createDiscoveryFixture(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}

	for _, title := range []string{
		"Completed dependency",
		"Ready ticket",
		"Blocked ticket",
		"Contested ticket",
		"Expired claim ticket",
	} {
		if code := app.Run([]string{"new", root, title}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
			t.Fatalf("expected new to succeed for %q, got %d", title, code)
		}
	}

	if code := app.Run([]string{"edit", root, "T-0002", "--depends-on", "T-0001"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected edit for T-0002 to succeed, got %d", code)
	}
	if code := app.Run([]string{"edit", root, "T-0003", "--depends-on", "T-0002"}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected edit for T-0003 to succeed, got %d", code)
	}

	for _, replacement := range []struct {
		ticketID string
		old      string
		new      string
	}{
		{ticketID: "T-0001", old: "status: backlog", new: "status: done"},
		{ticketID: "T-0004", old: "status: backlog", new: "status: in_progress"},
		{ticketID: "T-0001", old: "Describe the work in one short paragraph.", new: "Finish the dependency so downstream tickets can proceed."},
		{ticketID: "T-0002", old: "Describe the work in one short paragraph.", new: "Ready for an agent to pick up now that the dependency is done."},
		{ticketID: "T-0003", old: "Describe the work in one short paragraph.", new: "Blocked until the ready ticket is completed."},
		{ticketID: "T-0004", old: "Describe the work in one short paragraph.", new: "Resolve a contested implementation claim."},
		{ticketID: "T-0005", old: "Describe the work in one short paragraph.", new: "Expired claims should not block discovery."},
	} {
		replaceInFile(t, filepath.Join(root, "tickets", replacement.ticketID, "ticket.md"), replacement.old, replacement.new)
	}

	for _, timestamp := range []struct {
		ticketID string
		value    string
	}{
		{ticketID: "T-0001", value: "2026-03-13T09:00:00Z"},
		{ticketID: "T-0002", value: "2026-03-13T10:00:00Z"},
		{ticketID: "T-0003", value: "2026-03-13T11:00:00Z"},
		{ticketID: "T-0004", value: "2026-03-13T18:30:00Z"},
		{ticketID: "T-0005", value: "2026-03-13T12:00:00Z"},
	} {
		ticketPath := filepath.Join(root, "tickets", timestamp.ticketID, "ticket.md")
		current := mustParseTicket(t, ticketPath).Frontmatter.UpdatedAt
		replaceInFile(t, ticketPath, "updated_at: "+current, "updated_at: "+timestamp.value)
	}

	ticket4Dir := filepath.Join(root, "tickets", "T-0004")
	writeClaimFixture(t, filepath.Join(ticket4Dir, "claims", "alpha.yaml"), "claim_alpha", "T-0004", "alpha", "agent", "2026-03-13T18:00:00Z", "2099-03-13T19:00:00Z", []string{"implement"}, "active")
	writeClaimFixture(t, filepath.Join(ticket4Dir, "claims", "zeta.yaml"), "claim_zeta", "T-0004", "zeta", "agent", "2026-03-13T18:00:00Z", "2099-03-13T19:00:00Z", []string{"implement"}, "active")
	writeEventFixture(t, filepath.Join(ticket4Dir, "events", "2026-03-13T19-00-00Z__alpha__worklog.yaml"), "evt_alpha", "T-0004", "2026-03-13T19:00:00Z", "alpha", "agent", "worklog", "Investigating conflict")
	writeEventFixture(t, filepath.Join(ticket4Dir, "events", "2026-03-13T20-00-00Z__zeta__blocker.yaml"), "evt_zeta", "T-0004", "2026-03-13T20:00:00Z", "zeta", "agent", "blocker", "Waiting on reviewer")

	ticket5Dir := filepath.Join(root, "tickets", "T-0005")
	writeClaimFixture(t, filepath.Join(ticket5Dir, "claims", "old-agent.yaml"), "claim_old", "T-0005", "old-agent", "agent", "2000-01-01T00:00:00Z", "2000-01-01T00:30:00Z", []string{"implement"}, "active")

	return root
}

func createListFixture(t *testing.T) string {
	t.Helper()

	root := t.TempDir()
	if code := app.Run([]string{"init", root}, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
		t.Fatalf("expected init to succeed, got %d", code)
	}

	tickets := []struct {
		title    string
		priority string
		parent   string
		depends  string
	}{
		{title: "Root ticket", priority: "P2"},
		{title: "Direct child", priority: "P1", parent: "T-0001", depends: "T-0001"},
		{title: "Grandchild", priority: "P0", parent: "T-0002", depends: "T-0002"},
		{title: "Actively claimed", priority: "P1"},
		{title: "Review only", priority: "P2"},
		{title: "Expired implementation claim", priority: "P0"},
	}
	for _, ticket := range tickets {
		args := []string{"new", root, ticket.title, "--priority", ticket.priority}
		if ticket.parent != "" {
			args = append(args, "--parent", ticket.parent)
		}
		if ticket.depends != "" {
			args = append(args, "--depends-on", ticket.depends)
		}
		if code := app.Run(args, &bytes.Buffer{}, &bytes.Buffer{}); code != 0 {
			t.Fatalf("expected ticket creation to succeed for %q, got %d", ticket.title, code)
		}
	}

	for _, update := range []struct {
		ticketID string
		status   string
	}{
		{ticketID: "T-0001", status: "done"},
		{ticketID: "T-0002", status: "ready"},
		{ticketID: "T-0004", status: "ready"},
		{ticketID: "T-0005", status: "ready"},
		{ticketID: "T-0006", status: "ready"},
	} {
		replaceInFile(t, filepath.Join(root, "tickets", update.ticketID, "ticket.md"), "status: backlog", "status: "+update.status)
	}

	writeClaimFixture(t, filepath.Join(root, "tickets", "T-0004", "claims", "implementer.yaml"), "claim_impl", "T-0004", "implementer", "agent", "2026-07-19T12:00:00Z", "2099-07-19T13:00:00Z", []string{"implement"}, "active")
	writeClaimFixture(t, filepath.Join(root, "tickets", "T-0005", "claims", "reviewer.yaml"), "claim_review", "T-0005", "reviewer", "agent", "2026-07-19T12:00:00Z", "2099-07-19T13:00:00Z", []string{"review"}, "active")
	writeClaimFixture(t, filepath.Join(root, "tickets", "T-0006", "claims", "expired.yaml"), "claim_expired", "T-0006", "expired", "agent", "2000-01-01T00:00:00Z", "2000-01-01T00:30:00Z", []string{"implement"}, "active")

	return root
}

func runListPaths(t *testing.T, root string, filters ...string) []string {
	t.Helper()

	args := append([]string{"list", root}, filters...)
	args = append(args, "--format", "paths")
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	if code := app.Run(args, &stdout, &stderr); code != 0 {
		t.Fatalf("expected list to succeed, got code %d stderr=%q", code, stderr.String())
	}

	trimmed := strings.TrimSpace(stdout.String())
	if trimmed == "" {
		return []string{}
	}
	lines := strings.Split(trimmed, "\n")
	ids := make([]string, 0, len(lines))
	for _, line := range lines {
		ids = append(ids, filepath.Base(line))
	}
	return ids
}

func writeFile(t *testing.T, path string, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir parent for %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func replaceInFile(t *testing.T, path string, old string, new string) {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}

	updated := strings.Replace(string(data), old, new, 1)
	if updated == string(data) {
		t.Fatalf("expected to replace %q in %s", old, path)
	}

	if err := os.WriteFile(path, []byte(updated), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func mustParseTicket(t *testing.T, path string) model.TicketDocument {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}

	ticket, err := parser.ParseTicket(data)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}

	return ticket
}

func mustParseClaim(t *testing.T, path string) model.Claim {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}

	var claim model.Claim
	if err := parser.UnmarshalYAMLStrict(data, &claim); err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}

	return claim
}

func mustParseEvent(t *testing.T, path string) model.Event {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}

	var event model.Event
	if err := parser.UnmarshalYAMLStrict(data, &event); err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}

	return event
}

func mustListYAMLFiles(t *testing.T, dir string) []string {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", dir, err)
	}

	paths := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".yaml") {
			continue
		}
		paths = append(paths, filepath.Join(dir, entry.Name()))
	}
	sort.Strings(paths)
	return paths
}

func mustReadJSON(t *testing.T, path string, target any) {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if err := json.Unmarshal(data, target); err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
}

func mustReadFile(t *testing.T, path string) string {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

func projectedTicketByID(t *testing.T, tickets []projectedTicketIndex, ticketID string) projectedTicketIndex {
	t.Helper()

	for _, ticket := range tickets {
		if ticket.ID == ticketID {
			return ticket
		}
	}

	t.Fatalf("expected projected ticket %s to exist in %#v", ticketID, tickets)
	return projectedTicketIndex{}
}

func readyTicketIDs(tickets []agentPicklistTicket) []string {
	ids := make([]string, 0, len(tickets))
	for _, ticket := range tickets {
		ids = append(ids, ticket.ID)
	}
	return ids
}

func writeClaimFixture(t *testing.T, path string, claimID string, ticketID string, actorID string, actorType string, acquiredAt string, expiresAt string, intents []string, status string) {
	t.Helper()

	lines := []string{
		"version: 1",
		"claim_id: " + claimID,
		"ticket_id: " + ticketID,
		"actor_id: " + actorID,
		"actor_type: " + actorType,
		"acquired_at: " + acquiredAt,
		"expires_at: " + expiresAt,
		"intent:",
	}
	for _, intent := range intents {
		lines = append(lines, "  - "+intent)
	}
	lines = append(lines, "status: "+status, "")

	writeFile(t, path, strings.Join(lines, "\n"))
}

func writeEventFixture(t *testing.T, path string, eventID string, ticketID string, timestamp string, actorID string, actorType string, kind string, summary string) {
	t.Helper()

	writeFile(t, path, strings.Join([]string{
		"version: 1",
		"event_id: " + eventID,
		"ticket_id: " + ticketID,
		"timestamp: " + timestamp,
		"actor:",
		"  id: " + actorID,
		"  type: " + actorType,
		"kind: " + kind,
		"summary: " + summary,
		"payload: {}",
		"",
	}, "\n"))
}
