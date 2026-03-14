# workboard event command Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add `workboard event` so callers can append canonical ticket event files from the CLI for activity that is not already handled by specialized commands.

**Architecture:** Extend the existing CLI parser and app dispatcher with a narrow `event` command, then implement the append-only write path in the app layer using the existing event model and fsstore helpers. Keep payload handling intentionally simple by parsing repeatable `key=value` flags into a string-valued map, and finish by updating user and agent documentation to match the shipped command surface.

**Tech Stack:** Go, stdlib flag-style argument parsing, existing app and CLI tests, Workboard fsstore/model/parser packages, README, bundled `using-workboard` skill docs

---

### Task 1: Lock down CLI parsing for `event`

**Files:**
- Modify: `internal/cli/cli.go`
- Modify: `internal/cli/cli_test.go`

**Step 1: Write the first failing parser success test**

Add a CLI parser test that accepts:

```go
[]string{
  "event", ".", "T-0006",
  "--actor", "codex-main",
  "--type", "agent",
  "--kind", "worklog",
  "--summary", "Investigated parser behavior",
  "--payload", "outcome=partial",
  "--payload", "next_step=add-tests",
}
```

and asserts:
- `Name == CommandEvent`
- `Path == "."`
- `TicketID == "T-0006"`
- `ActorID == "codex-main"`
- `ActorType == "agent"`
- `EventKind == "worklog"`
- `Summary == "Investigated parser behavior"`
- `PayloadEntries` preserves both `key=value` strings in order

**Step 2: Run the focused parser test to verify it fails**

Run:

```bash
go test ./internal/cli -run TestParseEventAcceptsPathTypeAndPayloads
```

Expected: FAIL because `event` is not yet a recognized command.

**Step 3: Add parser coverage for narrow error cases**

Add parser tests for:
- defaulting `path` to `.`
- defaulting `--type` to empty so the app can apply the `agent` default
- rejecting missing `--actor`
- rejecting missing `--kind`
- rejecting missing `--summary`
- rejecting invalid `--type`
- rejecting malformed `--payload` values without `=`
- rejecting malformed `--payload` values with an empty key

**Step 4: Implement the minimal parser changes**

Update `internal/cli/cli.go` to:
- add `CommandEvent`
- extend `Command` with `EventKind`, `Summary`, and `PayloadEntries []string`
- add `parseEventCommand`
- route `Parse` to the new parser
- add `eventUsageError`
- include `event` in the shared top-level help text

**Step 5: Re-run the focused parser coverage**

Run:

```bash
go test ./internal/cli -run 'TestParseEvent'
```

Expected: PASS.

### Task 2: Add app-level red tests for append-only event writes

**Files:**
- Modify: `internal/app/app_test.go`

**Step 1: Write the first failing happy-path app test**

Add an app test that:
- initializes a temporary board
- creates `T-0001`
- runs `app.Run` with `workboard event`
- expects exit code `0`
- checks stdout for a concise confirmation line
- loads the ticket's `events/` directory and asserts exactly one new file exists
- unmarshals the event and asserts:
  - `version == 1`
  - `ticket_id == "T-0001"`
  - `actor.id == "codex-main"`
  - `actor.type == "agent"`
  - `kind == "worklog"`
  - `summary` matches the CLI input
  - `payload` contains string values for `outcome` and `next_step`

**Step 2: Add failing app tests for edge cases**

Cover:
- `.workboard` redirected roots
- default actor type of `agent`
- empty payload value like `note=`
- duplicate payload keys failing without writing any file
- missing ticket failing without writes
- `workboard validate` accepting the new event file after a successful run

**Step 3: Run the focused app tests to verify they fail**

Run:

```bash
go test ./internal/app -run 'TestRunEvent'
```

Expected: FAIL because the app does not yet dispatch or write generic events.

### Task 3: Implement the `event` app path

**Files:**
- Modify: `internal/app/app.go`
- Create: `internal/app/events.go`

**Step 1: Add the new dispatch case**

Update `internal/app/app.go` so `RunWithIO` routes `cli.CommandEvent` to a new `runEvent` helper.

**Step 2: Implement `runEvent` with minimal protocol-preserving behavior**

Create `internal/app/events.go` and implement:
- board-root resolution through `resolveBoardRoot`
- ticket existence checking through `ensureTicketExists`
- default actor type of `agent`
- parsing of repeatable payload entries into a `map[string]any` with string values
- duplicate-key detection before any write
- event id generation via `fsstore.NewOpaqueID("evt", now)`
- append-only writing through `fsstore.AppendEvent`
- concise success output such as `recorded event on T-0001 for codex-main`

**Step 3: Keep validation and storage compatibility intact**

Build the event using the existing `model.Event` and `model.EventActor` shapes so the validator and discovery code can consume it without schema changes.

**Step 4: Re-run the focused app tests**

Run:

```bash
go test ./internal/app -run 'TestRunEvent'
```

Expected: PASS.

### Task 4: Update docs and end-to-end coverage

**Files:**
- Modify: `README.md`
- Modify: `skills/using-workboard/SKILL.md`
- Modify: `skills/using-workboard/references/current-cli.md`
- Modify: `internal/app/app_test.go`
- Modify: `internal/cli/cli_test.go`

**Step 1: Update user-facing docs**

Document:
- the new top-level `workboard event` command
- required `--actor`, `--kind`, and `--summary`
- optional `--type`
- repeatable `--payload key=value`
- append-only behavior and example usage

**Step 2: Add end-to-end usage coverage where helpful**

Add or extend tests so:
- `workboard help` lists `event`
- command usage text stays synchronized
- parser and app tests cover the final command shape

**Step 3: Run focused package tests**

Run:

```bash
go test ./internal/cli ./internal/app
```

Expected: PASS.

### Task 5: Final verification and board sync

**Files:**
- Modify: `docs/plans/2026-03-13-workboard-event-design.md`
- Modify: `docs/plans/2026-03-13-workboard-event.md`
- Modify: `/Users/sidhartakusnanto/code/issues/workboard/tickets/T-0006/ticket.md`
- Modify: `/Users/sidhartakusnanto/code/issues/workboard/tickets/T-0006/spec.md`
- Modify: `/Users/sidhartakusnanto/code/issues/workboard/tickets/T-0006/plan.md`
- Modify: `/Users/sidhartakusnanto/code/issues/workboard/tickets/T-0006/result.md`

**Step 1: Run the full test suite**

Run:

```bash
go test ./...
```

Expected: all packages pass.

**Step 2: Verify the real CLI behavior**

Run:

```bash
go run ./cmd/workboard help
go run ./cmd/workboard event . T-0006 --actor codex-main --kind worklog --summary "Dogfooded event command" --payload outcome=success
go run ./cmd/workboard validate .
```

Expected:
- help output includes `event`
- the event command prints a success line and appends one canonical event file for `T-0006`
- validation remains `ok`

**Step 3: Sync the board ticket**

Update `T-0006` canonical docs with:
- the approved summary and acceptance criteria in `ticket.md`
- the finalized CLI contract in `spec.md`
- the implementation checklist in `plan.md`
- the actual verification and PR details in `result.md`

**Step 4: Inspect the diff and prepare handoff**

Run:

```bash
git status --short
git diff --stat
```

Expected: only the planned CLI, app, docs, and board-ticket changes are present.
