package cli

import "testing"

func TestParseNewDefaultsPathToCurrentDirectory(t *testing.T) {
	command, err := Parse([]string{"new", "Add passwordless email login"})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}

	if command.Name != CommandNew {
		t.Fatalf("expected command name %q, got %q", CommandNew, command.Name)
	}
	if command.Path != "." {
		t.Fatalf("expected default path '.', got %q", command.Path)
	}
	if command.Title != "Add passwordless email login" {
		t.Fatalf("expected title to be preserved, got %q", command.Title)
	}
	if command.Priority != "" {
		t.Fatalf("expected empty priority by default, got %q", command.Priority)
	}
}

func TestParseNewAcceptsPathAndPriorityFlag(t *testing.T) {
	command, err := Parse([]string{"new", "./example-board", "Add passwordless email login", "--priority", "P1"})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}

	if command.Path != "./example-board" {
		t.Fatalf("expected provided path to be preserved, got %q", command.Path)
	}
	if command.Title != "Add passwordless email login" {
		t.Fatalf("expected title to be preserved, got %q", command.Title)
	}
	if command.Priority != "P1" {
		t.Fatalf("expected explicit priority P1, got %q", command.Priority)
	}
}

func TestParseNewAcceptsRepeatedDependsOnFlags(t *testing.T) {
	command, err := Parse([]string{
		"new",
		"./example-board",
		"Add passwordless email login",
		"--depends-on", "T-0002",
		"--depends-on", "T-0001",
	})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}

	if len(command.Dependencies) != 2 {
		t.Fatalf("expected two dependencies, got %d", len(command.Dependencies))
	}
	if command.Dependencies[0] != "T-0002" || command.Dependencies[1] != "T-0001" {
		t.Fatalf("expected dependencies to preserve order, got %#v", command.Dependencies)
	}
}

func TestParseEditAcceptsPathTicketIDAndDependencies(t *testing.T) {
	command, err := Parse([]string{
		"edit",
		"./example-board",
		"T-0003",
		"--depends-on", "T-0002",
		"--depends-on", "T-0001",
	})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}

	if command.Name != CommandEdit {
		t.Fatalf("expected command name %q, got %q", CommandEdit, command.Name)
	}
	if command.Path != "./example-board" {
		t.Fatalf("expected provided path to be preserved, got %q", command.Path)
	}
	if command.TicketID != "T-0003" {
		t.Fatalf("expected ticket id T-0003, got %q", command.TicketID)
	}
	if len(command.Dependencies) != 2 {
		t.Fatalf("expected two dependencies, got %d", len(command.Dependencies))
	}
}

func TestParseEditDefaultsPathToCurrentDirectory(t *testing.T) {
	command, err := Parse([]string{"edit", "T-0003", "--depends-on", "T-0001"})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}

	if command.Path != "." {
		t.Fatalf("expected default path '.', got %q", command.Path)
	}
	if command.TicketID != "T-0003" {
		t.Fatalf("expected ticket id T-0003, got %q", command.TicketID)
	}
}

func TestParseNewRejectsMissingTitle(t *testing.T) {
	if _, err := Parse([]string{"new", "--priority", "P1"}); err == nil {
		t.Fatalf("expected parse to fail when title is missing")
	}
}

func TestParseEditRejectsMissingTicketID(t *testing.T) {
	if _, err := Parse([]string{"edit", "--depends-on", "T-0001"}); err == nil {
		t.Fatalf("expected parse to fail when ticket id is missing")
	}
}

func TestParseEditRejectsMissingEditFlags(t *testing.T) {
	if _, err := Parse([]string{"edit", "T-0003"}); err == nil {
		t.Fatalf("expected parse to fail when no supported edit flags are provided")
	}
}

func TestParseSkillAcceptsNoArguments(t *testing.T) {
	command, err := Parse([]string{"skill"})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}

	if command.Name != "skill" {
		t.Fatalf("expected command name %q, got %q", "skill", command.Name)
	}
}

func TestParseSkillRejectsExtraArguments(t *testing.T) {
	if _, err := Parse([]string{"skill", "extra"}); err == nil {
		t.Fatalf("expected parse to fail when extra args are provided")
	}
}
