package app_test

import (
	"bytes"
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

	for _, command := range []string{"claim", "edit", "help", "init", "new", "renew", "release", "skill", "validate"} {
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

	for _, command := range []string{"claim", "edit", "help", "init", "new", "renew", "release", "skill", "validate"} {
		if !strings.Contains(stderr.String(), command) {
			t.Fatalf("expected usage output to list %q, got %q", command, stderr.String())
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
	if newExpiresAt.Before(before.Add(45 * time.Minute)) || newExpiresAt.After(after.Add(45*time.Minute)) {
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
	if newExpiresAt.Before(before.Add(90 * time.Minute)) || newExpiresAt.After(after.Add(90*time.Minute)) {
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
