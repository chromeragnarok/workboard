# workboard help command Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add `workboard help` so the CLI can list its supported top-level commands without forcing users to trigger an error path first.

**Architecture:** Keep one shared top-level help formatter in `internal/cli`, route the new `help` verb through the existing app command switch, and reuse the shared text for generic usage failures so the command list cannot drift.

**Tech Stack:** Go, stdlib `fmt` and `strings`, existing app and CLI tests, README, bundled Workboard skill docs

---

### Task 1: Lock down the user-visible help behavior

**Files:**
- Modify: `internal/app/app_test.go`

**Step 1: Write the failing help test**

Add an app-level test that runs `workboard help`, expects exit code `0`, and checks that stdout lists every supported top-level command.

**Step 2: Run the focused test to verify it fails**

Run:

```bash
go test ./internal/app -run TestHelpPrintsAvailableCommands
```

Expected: FAIL because `help` is not yet a recognized command.

### Task 2: Add parser and shared help formatting

**Files:**
- Modify: `internal/cli/cli.go`
- Modify: `internal/app/app.go`

**Step 1: Add the `help` command**

Teach the parser to accept `help` with no extra arguments and return a distinct command name.

**Step 2: Add one shared top-level help formatter**

Create a helper that returns the top-level usage line plus the available-commands list.

**Step 3: Wire app dispatch**

Handle `help` in `app.Run` by printing the shared text to stdout and returning success.

**Step 4: Reuse the shared formatter for generic usage**

Use the same text for missing or unknown top-level commands so generic usage output stays synchronized with `workboard help`.

**Step 5: Re-run the focused app test**

Run:

```bash
go test ./internal/app -run TestHelpPrintsAvailableCommands
```

Expected: PASS.

### Task 3: Add narrow parser and usage coverage

**Files:**
- Modify: `internal/cli/cli_test.go`
- Modify: `internal/app/app_test.go`

**Step 1: Add parser tests**

Cover `help` with no extra arguments and reject `help extra`.

**Step 2: Add no-args usage coverage**

Cover running `workboard` without arguments and assert it lists the same commands on stderr with exit code `2`.

**Step 3: Run focused tests**

Run:

```bash
go test ./internal/app -run 'TestHelpPrintsAvailableCommands|TestRunWithoutArgumentsPrintsAvailableCommandsToStderr'
go test ./internal/cli -run 'TestParseHelpAcceptsNoArguments|TestParseHelpRejectsExtraArguments'
```

Expected: PASS.

### Task 4: Update docs and bundled skill guidance

**Files:**
- Modify: `README.md`
- Modify: `skills/using-workboard/SKILL.md`
- Modify: `skills/using-workboard/references/current-cli.md`
- Add: `docs/plans/2026-03-13-workboard-help-design.md`
- Add: `docs/plans/2026-03-13-workboard-help.md`

**Step 1: Update README**

Document `workboard help` in the current command surface and quick-start example.

**Step 2: Update skill docs**

Refresh the bundled `using-workboard` skill to mention `help`, `claim`, and `release` in the supported command surface and execution guidance.

**Step 3: Re-run relevant package tests**

Run:

```bash
go test ./internal/app ./internal/cli
```

Expected: PASS.

### Task 5: Final verification and handoff

**Files:**
- Modify: `README.md`
- Modify: `internal/app/app.go`
- Modify: `internal/app/app_test.go`
- Modify: `internal/cli/cli.go`
- Modify: `internal/cli/cli_test.go`
- Modify: `skills/using-workboard/SKILL.md`
- Modify: `skills/using-workboard/references/current-cli.md`
- Add: `docs/plans/2026-03-13-workboard-help-design.md`
- Add: `docs/plans/2026-03-13-workboard-help.md`

**Step 1: Run the full test suite**

Run:

```bash
go test ./...
```

Expected: all packages pass.

**Step 2: Check the real CLI output**

Run:

```bash
go run ./cmd/workboard help
```

Expected: the usage line plus the available-commands list on stdout.

**Step 3: Inspect the diff and open the PR**

After verification, inspect the diff, push the branch, and open a GitHub PR summarizing the new `help` command, shared usage text, tests, and skill-doc updates.
