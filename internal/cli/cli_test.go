package cli

import (
	"strings"
	"testing"
)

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

func TestParseListDefaultsPathAndFormat(t *testing.T) {
	command, err := Parse([]string{"list"})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}

	if command.Name != CommandList {
		t.Fatalf("expected command name %q, got %q", CommandList, command.Name)
	}
	if command.Path != "." {
		t.Fatalf("expected default path '.', got %q", command.Path)
	}
	if command.ListFormat != "table" {
		t.Fatalf("expected default table format, got %q", command.ListFormat)
	}
}

func TestParseListAcceptsPathFiltersAndFormat(t *testing.T) {
	command, err := Parse([]string{
		"list",
		"./example-board",
		"--status", "ready",
		"--priority", "P1",
		"--unclaimed",
		"--depends-on", "T-0002",
		"--descendant-of", "T-0001",
		"--format", "paths0",
	})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}

	if command.Path != "./example-board" {
		t.Fatalf("expected provided path, got %q", command.Path)
	}
	if command.ListStatus != "ready" {
		t.Fatalf("expected ready status, got %q", command.ListStatus)
	}
	if command.ListPriority != "P1" {
		t.Fatalf("expected P1 priority, got %q", command.ListPriority)
	}
	if !command.ListUnclaimed {
		t.Fatalf("expected unclaimed filter")
	}
	if command.ListDependsOn != "T-0002" {
		t.Fatalf("expected dependency T-0002, got %q", command.ListDependsOn)
	}
	if command.ListDescendantOf != "T-0001" {
		t.Fatalf("expected ancestor T-0001, got %q", command.ListDescendantOf)
	}
	if command.ListFormat != "paths0" {
		t.Fatalf("expected paths0 format, got %q", command.ListFormat)
	}
}

func TestParseListAcceptsEveryOutputFormat(t *testing.T) {
	for _, format := range []string{"table", "json", "paths", "paths0"} {
		t.Run(format, func(t *testing.T) {
			command, err := Parse([]string{"list", "--format", format})
			if err != nil {
				t.Fatalf("expected %s to parse: %v", format, err)
			}
			if command.ListFormat != format {
				t.Fatalf("expected format %q, got %q", format, command.ListFormat)
			}
		})
	}
}

func TestParseListRejectsInvalidUsage(t *testing.T) {
	cases := [][]string{
		{"list", "one", "two"},
		{"list", "--status"},
		{"list", "--status", "ready", "--status", "done"},
		{"list", "--priority"},
		{"list", "--priority", "P1", "--priority", "P2"},
		{"list", "--unclaimed", "--unclaimed"},
		{"list", "--depends-on"},
		{"list", "--depends-on", "T-0001", "--depends-on", "T-0002"},
		{"list", "--descendant-of"},
		{"list", "--descendant-of", "T-0001", "--descendant-of", "T-0002"},
		{"list", "--format"},
		{"list", "--format", "yaml"},
		{"list", "--format", "json", "--format", "table"},
		{"list", "--unknown"},
	}

	for _, args := range cases {
		t.Run(strings.Join(args, "_"), func(t *testing.T) {
			_, err := Parse(args)
			if err == nil {
				t.Fatalf("expected parse to fail for %#v", args)
			}
			if !strings.Contains(err.Error(), "usage: workboard list") {
				t.Fatalf("expected list usage error, got %q", err.Error())
			}
		})
	}
}

func TestHelpTextListsListCommand(t *testing.T) {
	help := HelpText()
	if !strings.Contains(help, "  list      select tickets from canonical state") {
		t.Fatalf("expected help to list list command, got %q", help)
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

func TestParseNewAcceptsParentFlag(t *testing.T) {
	command, err := Parse([]string{
		"new",
		"./example-board",
		"Add passwordless email login",
		"--parent", "T-0001",
	})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}

	if command.ParentTicketID != "T-0001" {
		t.Fatalf("expected parent ticket id T-0001, got %q", command.ParentTicketID)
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

func TestParseEditAcceptsParentWithoutDependencies(t *testing.T) {
	command, err := Parse([]string{
		"edit",
		"./example-board",
		"T-0003",
		"--parent", "T-0001",
	})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}

	if command.TicketID != "T-0003" {
		t.Fatalf("expected ticket id T-0003, got %q", command.TicketID)
	}
	if command.ParentTicketID != "T-0001" {
		t.Fatalf("expected parent ticket id T-0001, got %q", command.ParentTicketID)
	}
	if len(command.Dependencies) != 0 {
		t.Fatalf("expected no dependencies, got %#v", command.Dependencies)
	}
}

func TestParseEditAcceptsClearParentWithoutDependencies(t *testing.T) {
	command, err := Parse([]string{"edit", "T-0003", "--clear-parent"})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}

	if command.TicketID != "T-0003" {
		t.Fatalf("expected ticket id T-0003, got %q", command.TicketID)
	}
	if !command.ClearParent {
		t.Fatalf("expected clear parent flag to be set")
	}
	if command.ParentTicketID != "" {
		t.Fatalf("expected empty parent ticket id when clearing, got %q", command.ParentTicketID)
	}
}

func TestParseEditRejectsConflictingParentFlags(t *testing.T) {
	_, err := Parse([]string{"edit", "T-0003", "--parent", "T-0001", "--clear-parent"})
	if err == nil {
		t.Fatalf("expected parse to fail when both parent flags are provided")
	}

	if !strings.Contains(err.Error(), "usage: workboard edit") {
		t.Fatalf("expected edit usage error, got %q", err.Error())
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

func TestParseDoctorDefaultsPathToCurrentDirectory(t *testing.T) {
	command, err := Parse([]string{"doctor"})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}

	if command.Name != CommandDoctor {
		t.Fatalf("expected command name %q, got %q", CommandDoctor, command.Name)
	}
	if command.Path != "." {
		t.Fatalf("expected default path '.', got %q", command.Path)
	}
}

func TestParseDoctorAcceptsExplicitPath(t *testing.T) {
	command, err := Parse([]string{"doctor", "./example-board"})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}

	if command.Path != "./example-board" {
		t.Fatalf("expected provided path to be preserved, got %q", command.Path)
	}
}

func TestParseReconcileDefaultsPathToCurrentDirectory(t *testing.T) {
	command, err := Parse([]string{"reconcile"})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}

	if command.Name != CommandReconcile {
		t.Fatalf("expected command name %q, got %q", CommandReconcile, command.Name)
	}
	if command.Path != "." {
		t.Fatalf("expected default path '.', got %q", command.Path)
	}
}

func TestParseReconcileAcceptsExplicitPath(t *testing.T) {
	command, err := Parse([]string{"reconcile", "./example-board"})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}

	if command.Name != CommandReconcile {
		t.Fatalf("expected command name %q, got %q", CommandReconcile, command.Name)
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

func TestParseVersionAcceptsNoArguments(t *testing.T) {
	command, err := Parse([]string{"version"})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}

	if command.Name != CommandVersion {
		t.Fatalf("expected command name %q, got %q", CommandVersion, command.Name)
	}
}

func TestParseVersionAliasAcceptsDashDashVersion(t *testing.T) {
	command, err := Parse([]string{"--version"})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}

	if command.Name != CommandVersion {
		t.Fatalf("expected command name %q, got %q", CommandVersion, command.Name)
	}
}

func TestParseVersionRejectsExtraArguments(t *testing.T) {
	if _, err := Parse([]string{"version", "extra"}); err == nil {
		t.Fatalf("expected parse to fail when extra args are provided")
	}
}

func TestHelpTextListsEventCommand(t *testing.T) {
	help := HelpText()
	if !strings.Contains(help, "<claim|doctor|edit|event|help|index|init|list|new|reconcile|renew|release|show|skill|validate|version>") {
		t.Fatalf("expected help usage to include version command, got %q", help)
	}
	if !strings.Contains(help, "  doctor    inspect board health without mutating files") {
		t.Fatalf("expected help command list to include doctor description, got %q", help)
	}
	if !strings.Contains(help, "  reconcile normalize claim state and rebuild derived files") {
		t.Fatalf("expected help command list to include reconcile description, got %q", help)
	}
	if !strings.Contains(help, "  event     append an event to a ticket") {
		t.Fatalf("expected help command list to include event description, got %q", help)
	}
	if !strings.Contains(help, "  version   show build version") {
		t.Fatalf("expected help command list to include version description, got %q", help)
	}
}

func TestParseDoctorRejectsExtraArguments(t *testing.T) {
	if _, err := Parse([]string{"doctor", "./example-board", "extra"}); err == nil {
		t.Fatalf("expected parse to fail when extra args are provided")
	}
}

func TestParseReconcileRejectsExtraArguments(t *testing.T) {
	if _, err := Parse([]string{"reconcile", "./example-board", "extra"}); err == nil {
		t.Fatalf("expected parse to fail when extra args are provided")
	}
}

func TestParseEventReturnsEventUsageForInvalidPayload(t *testing.T) {
	_, err := Parse([]string{
		"event", "T-0006",
		"--actor", "codex-main",
		"--kind", "worklog",
		"--summary", "Investigated parser behavior",
		"--payload", "outcome",
	})
	if err == nil {
		t.Fatalf("expected parse to fail when payload is invalid")
	}
	if !strings.Contains(err.Error(), "usage: workboard event [path] <ticket-id> [--actor <actor-id>] [--type <agent|human>] --kind <kind> --summary <text> [--payload <key=value>]...") {
		t.Fatalf("expected event usage output, got %q", err.Error())
	}
}

func TestParseEventAcceptsPathTypeAndPayloads(t *testing.T) {
	command, err := Parse([]string{
		"event", ".", "T-0006",
		"--actor", "codex-main",
		"--type", "agent",
		"--kind", "worklog",
		"--summary", "Investigated parser behavior",
		"--payload", "outcome=partial",
		"--payload", "next_step=add-tests",
	})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}

	if command.Name != CommandEvent {
		t.Fatalf("expected command name %q, got %q", CommandEvent, command.Name)
	}
	if command.Path != "." {
		t.Fatalf("expected path '.', got %q", command.Path)
	}
	if command.TicketID != "T-0006" {
		t.Fatalf("expected ticket id T-0006, got %q", command.TicketID)
	}
	if command.ActorID != "codex-main" {
		t.Fatalf("expected actor id codex-main, got %q", command.ActorID)
	}
	if command.ActorType != "agent" {
		t.Fatalf("expected actor type agent, got %q", command.ActorType)
	}
	if command.EventKind != "worklog" {
		t.Fatalf("expected kind worklog, got %q", command.EventKind)
	}
	if command.Summary != "Investigated parser behavior" {
		t.Fatalf("expected summary to be preserved, got %q", command.Summary)
	}
	if len(command.PayloadEntries) != 2 {
		t.Fatalf("expected two payload entries, got %d", len(command.PayloadEntries))
	}
	if command.PayloadEntries[0] != "outcome=partial" || command.PayloadEntries[1] != "next_step=add-tests" {
		t.Fatalf("expected payload entries to preserve order, got %#v", command.PayloadEntries)
	}
}

func TestParseEventDefaultsPathAndTypeForAppDefaulting(t *testing.T) {
	command, err := Parse([]string{
		"event", "T-0006",
		"--actor", "codex-main",
		"--kind", "worklog",
		"--summary", "Investigated parser behavior",
		"--payload", "outcome=partial",
	})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}

	if command.Path != "." {
		t.Fatalf("expected default path '.', got %q", command.Path)
	}
	if command.ActorType != "" {
		t.Fatalf("expected actor type to default later in app, got %q", command.ActorType)
	}
}

func TestParseEventAllowsMissingActorForRuntimeResolution(t *testing.T) {
	command, err := Parse([]string{
		"event", "T-0006",
		"--kind", "worklog",
		"--summary", "Investigated parser behavior",
	})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}
	if command.ActorID != "" {
		t.Fatalf("expected actor id to be resolved later, got %q", command.ActorID)
	}
}

func TestParseEventRejectsMissingKind(t *testing.T) {
	if _, err := Parse([]string{
		"event", "T-0006",
		"--actor", "codex-main",
		"--summary", "Investigated parser behavior",
	}); err == nil {
		t.Fatalf("expected parse to fail when kind is missing")
	}
}

func TestParseEventRejectsMissingSummary(t *testing.T) {
	if _, err := Parse([]string{
		"event", "T-0006",
		"--actor", "codex-main",
		"--kind", "worklog",
	}); err == nil {
		t.Fatalf("expected parse to fail when summary is missing")
	}
}

func TestParseEventRejectsInvalidType(t *testing.T) {
	if _, err := Parse([]string{
		"event", "T-0006",
		"--actor", "codex-main",
		"--type", "robot",
		"--kind", "worklog",
		"--summary", "Investigated parser behavior",
	}); err == nil {
		t.Fatalf("expected parse to fail when type is invalid")
	}
}

func TestParseEventRejectsMalformedPayloadWithoutEquals(t *testing.T) {
	if _, err := Parse([]string{
		"event", "T-0006",
		"--actor", "codex-main",
		"--kind", "worklog",
		"--summary", "Investigated parser behavior",
		"--payload", "outcome",
	}); err == nil {
		t.Fatalf("expected parse to fail when payload is missing '='")
	}
}

func TestParseEventRejectsMalformedPayloadWithEmptyKey(t *testing.T) {
	if _, err := Parse([]string{
		"event", "T-0006",
		"--actor", "codex-main",
		"--kind", "worklog",
		"--summary", "Investigated parser behavior",
		"--payload", "=partial",
	}); err == nil {
		t.Fatalf("expected parse to fail when payload key is empty")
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

func TestParseClaimAllowsMissingActorForRuntimeResolution(t *testing.T) {
	command, err := Parse([]string{"claim", "T-0001"})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}
	if command.ActorID != "" {
		t.Fatalf("expected actor id to be resolved later, got %q", command.ActorID)
	}
}

func TestParseClaimRejectsInvalidTTLMinutes(t *testing.T) {
	if _, err := Parse([]string{"claim", "T-0001", "--actor", "codex-main", "--ttl-minutes", "0"}); err == nil {
		t.Fatalf("expected parse to fail when ttl minutes is invalid")
	}
}

func TestParseReleaseAllowsMissingActorForRuntimeResolution(t *testing.T) {
	command, err := Parse([]string{"release", "T-0001"})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}
	if command.ActorID != "" {
		t.Fatalf("expected actor id to be resolved later, got %q", command.ActorID)
	}
}

func TestParseRenewAllowsMissingActorForRuntimeResolution(t *testing.T) {
	command, err := Parse([]string{"renew", "T-0001"})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}
	if command.ActorID != "" {
		t.Fatalf("expected actor id to be resolved later, got %q", command.ActorID)
	}
}

func TestParseRenewRejectsInvalidTTLMinutes(t *testing.T) {
	if _, err := Parse([]string{"renew", "T-0001", "--actor", "codex-main", "--ttl-minutes", "0"}); err == nil {
		t.Fatalf("expected parse to fail when ttl minutes is invalid")
	}
}
