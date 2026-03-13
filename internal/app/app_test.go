package app_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chromeragnarok/workboard/internal/app"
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
