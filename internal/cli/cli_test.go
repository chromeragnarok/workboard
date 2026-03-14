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

func TestParseIndexDefaultsPathToCurrentDirectory(t *testing.T) {
	command, err := Parse([]string{"index"})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}

	if command.Name != CommandIndex {
		t.Fatalf("expected command name %q, got %q", CommandIndex, command.Name)
	}
	if command.Path != "." {
		t.Fatalf("expected default path '.', got %q", command.Path)
	}
}

func TestParseIndexAcceptsExplicitPath(t *testing.T) {
	command, err := Parse([]string{"index", "./example-board"})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}

	if command.Path != "./example-board" {
		t.Fatalf("expected provided path to be preserved, got %q", command.Path)
	}
}

func TestParseShowDefaultsPathToCurrentDirectory(t *testing.T) {
	command, err := Parse([]string{"show", "T-0003"})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}

	if command.Name != CommandShow {
		t.Fatalf("expected command name %q, got %q", CommandShow, command.Name)
	}
	if command.Path != "." {
		t.Fatalf("expected default path '.', got %q", command.Path)
	}
	if command.TicketID != "T-0003" {
		t.Fatalf("expected ticket id T-0003, got %q", command.TicketID)
	}
}

func TestParseShowAcceptsPathAndTicketID(t *testing.T) {
	command, err := Parse([]string{"show", "./example-board", "T-0003"})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}

	if command.Path != "./example-board" {
		t.Fatalf("expected provided path to be preserved, got %q", command.Path)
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

func TestParseShowRejectsMissingTicketID(t *testing.T) {
	if _, err := Parse([]string{"show"}); err == nil {
		t.Fatalf("expected parse to fail when ticket id is missing")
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

func TestParseHelpAcceptsNoArguments(t *testing.T) {
	command, err := Parse([]string{"help"})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}

	if command.Name != CommandHelp {
		t.Fatalf("expected command name %q, got %q", CommandHelp, command.Name)
	}
}

func TestParseHelpRejectsExtraArguments(t *testing.T) {
	if _, err := Parse([]string{"help", "extra"}); err == nil {
		t.Fatalf("expected parse to fail when extra args are provided")
	}
}

func TestParseClaimDefaultsPathTypeTTLAndIntent(t *testing.T) {
	command, err := Parse([]string{"claim", "T-0001", "--actor", "codex-main"})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}

	if command.Name != "claim" {
		t.Fatalf("expected command name %q, got %q", "claim", command.Name)
	}
	if command.Path != "." {
		t.Fatalf("expected default path '.', got %q", command.Path)
	}
	if command.TicketID != "T-0001" {
		t.Fatalf("expected ticket id T-0001, got %q", command.TicketID)
	}
	if command.ActorID != "codex-main" {
		t.Fatalf("expected actor id codex-main, got %q", command.ActorID)
	}
	if command.ActorType != "" {
		t.Fatalf("expected actor type to default later in app, got %q", command.ActorType)
	}
	if command.TTLMinutes != 0 {
		t.Fatalf("expected ttl minutes to default later in app, got %d", command.TTLMinutes)
	}
	if len(command.Intents) != 0 {
		t.Fatalf("expected intents to default later in app, got %#v", command.Intents)
	}
}

func TestParseClaimAcceptsPathTypeTTLAndRepeatedIntentFlags(t *testing.T) {
	command, err := Parse([]string{
		"claim",
		"./example-board",
		"T-0001",
		"--actor", "human-sid",
		"--type", "human",
		"--ttl-minutes", "30",
		"--intent", "implement",
		"--intent", "review",
	})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}

	if command.Path != "./example-board" {
		t.Fatalf("expected provided path to be preserved, got %q", command.Path)
	}
	if command.ActorID != "human-sid" {
		t.Fatalf("expected actor id human-sid, got %q", command.ActorID)
	}
	if command.ActorType != "human" {
		t.Fatalf("expected actor type human, got %q", command.ActorType)
	}
	if command.TTLMinutes != 30 {
		t.Fatalf("expected ttl minutes 30, got %d", command.TTLMinutes)
	}
	if len(command.Intents) != 2 {
		t.Fatalf("expected two intents, got %d", len(command.Intents))
	}
	if command.Intents[0] != "implement" || command.Intents[1] != "review" {
		t.Fatalf("expected intents to preserve order, got %#v", command.Intents)
	}
}

func TestParseReleaseAcceptsPathTicketIDAndActor(t *testing.T) {
	command, err := Parse([]string{"release", "./example-board", "T-0001", "--actor", "codex-main"})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}

	if command.Name != "release" {
		t.Fatalf("expected command name %q, got %q", "release", command.Name)
	}
	if command.Path != "./example-board" {
		t.Fatalf("expected provided path to be preserved, got %q", command.Path)
	}
	if command.TicketID != "T-0001" {
		t.Fatalf("expected ticket id T-0001, got %q", command.TicketID)
	}
	if command.ActorID != "codex-main" {
		t.Fatalf("expected actor id codex-main, got %q", command.ActorID)
	}
}

func TestParseRenewDefaultsPathAndTTL(t *testing.T) {
	command, err := Parse([]string{"renew", "T-0001", "--actor", "codex-main"})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}

	if command.Name != "renew" {
		t.Fatalf("expected command name %q, got %q", "renew", command.Name)
	}
	if command.Path != "." {
		t.Fatalf("expected default path '.', got %q", command.Path)
	}
	if command.TicketID != "T-0001" {
		t.Fatalf("expected ticket id T-0001, got %q", command.TicketID)
	}
	if command.ActorID != "codex-main" {
		t.Fatalf("expected actor id codex-main, got %q", command.ActorID)
	}
	if command.TTLMinutes != 0 {
		t.Fatalf("expected ttl minutes to default later in app, got %d", command.TTLMinutes)
	}
}

func TestParseRenewAcceptsPathAndTTL(t *testing.T) {
	command, err := Parse([]string{"renew", "./example-board", "T-0001", "--actor", "codex-main", "--ttl-minutes", "30"})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}

	if command.Path != "./example-board" {
		t.Fatalf("expected provided path to be preserved, got %q", command.Path)
	}
	if command.TTLMinutes != 30 {
		t.Fatalf("expected ttl minutes 30, got %d", command.TTLMinutes)
	}
}

func TestParseClaimRejectsMissingActor(t *testing.T) {
	if _, err := Parse([]string{"claim", "T-0001"}); err == nil {
		t.Fatalf("expected parse to fail when actor is missing")
	}
}

func TestParseClaimRejectsInvalidTTLMinutes(t *testing.T) {
	if _, err := Parse([]string{"claim", "T-0001", "--actor", "codex-main", "--ttl-minutes", "0"}); err == nil {
		t.Fatalf("expected parse to fail when ttl minutes is invalid")
	}
}

func TestParseReleaseRejectsMissingActor(t *testing.T) {
	if _, err := Parse([]string{"release", "T-0001"}); err == nil {
		t.Fatalf("expected parse to fail when actor is missing")
	}
}

func TestParseRenewRejectsMissingActor(t *testing.T) {
	if _, err := Parse([]string{"renew", "T-0001"}); err == nil {
		t.Fatalf("expected parse to fail when actor is missing")
	}
}

func TestParseRenewRejectsInvalidTTLMinutes(t *testing.T) {
	if _, err := Parse([]string{"renew", "T-0001", "--actor", "codex-main", "--ttl-minutes", "0"}); err == nil {
		t.Fatalf("expected parse to fail when ttl minutes is invalid")
	}
}
