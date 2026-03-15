# workboard doctor command Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add `workboard doctor` so callers can diagnose canonical, claim, and derived-state health issues without mutating the board.

**Architecture:** Extend the CLI parser and app dispatcher with a narrow `doctor` command, then build a small app-layer health report that reuses `validate.Root` for canonical failures and the existing discovery logic for claim and derived-state checks. Keep the command read-only by regenerating expected indexes and queues in memory, formatting findings for stdout, and returning a non-zero exit code only when issues are detected.

**Tech Stack:** Go, stdlib formatting and path helpers, existing app and CLI tests, current validate/discovery logic, README, bundled `using-workboard` skill docs

---

### Task 1: Lock down CLI parsing and command routing for `doctor`

**Files:**
- Modify: `internal/cli/cli.go`
- Modify: `internal/cli/cli_test.go`

**Step 1: Write the first failing parser test**

Add a CLI parser test that accepts `[]string{"doctor", "./example-board"}` and asserts:
- `Name == CommandDoctor`
- `Path == "./example-board"`

**Step 2: Add failing parser coverage for narrow usage rules**

Add parser tests for:
- defaulting `path` to `.`
- rejecting extra positional arguments after the optional path

**Step 3: Run the focused parser tests to verify they fail**

Run:

```bash
go test ./internal/cli -run 'TestParseDoctor'
```

Expected: FAIL because `doctor` is not yet a recognized top-level command.

**Step 4: Implement the minimal parser changes**

Update `internal/cli/cli.go` to:
- add `CommandDoctor`
- add `parseDoctorCommand`
- route `Parse` to the new parser
- add `doctor` to the shared top-level help text

**Step 5: Re-run the focused parser tests**

Run:

```bash
go test ./internal/cli -run 'TestParseDoctor'
```

Expected: PASS.

### Task 2: Add app-level red tests for healthy and invalid boards

**Files:**
- Modify: `internal/app/app_test.go`

**Step 1: Write the first failing healthy-board test**

Add an app test that:
- initializes a temporary board
- runs `app.Run([]string{"doctor", root}, ...)`
- expects exit code `0`
- checks stdout for `doctor ok`

**Step 2: Add failing app tests for canonical validation findings**

Add tests that:
- break one canonical file in a temporary board
- run `doctor`
- expect exit code `1`
- assert stdout includes an `error` finding and suggests `workboard validate <path>`

**Step 3: Add failing app tests for redirect support**

Add a `.workboard` redirect test proving `doctor` works when run from a project root that points at a separate board directory.

**Step 4: Run the focused app tests to verify they fail**

Run:

```bash
go test ./internal/app -run 'TestRunDoctor'
```

Expected: FAIL because the app does not yet dispatch or format `doctor` output.

### Task 3: Implement doctor reporting in the app layer

**Files:**
- Modify: `internal/app/app.go`
- Create: `internal/app/doctor.go`

**Step 1: Add the new dispatch case**

Update `internal/app/app.go` so `RunWithIO` routes `cli.CommandDoctor` to a new `runDoctor` helper.

**Step 2: Add doctor report and finding types**

Create `internal/app/doctor.go` with small private types for:
- a doctor report
- one doctor finding with severity, scope, message, and suggestion

**Step 3: Reuse existing validation for protocol findings**

Implement a helper that calls `validate.Root`, converts returned problems into `error` findings, and preserves the file-oriented context in the rendered message.

**Step 4: Add report formatting and exit behavior**

Implement `runDoctor` so it:
- resolves the board root
- gathers findings
- prints `doctor ok` for a clean board
- otherwise prints `doctor found N issue(s)`, one line per finding, and a deduplicated `Suggested next steps:` section
- returns exit code `1` when findings are present

**Step 5: Re-run the focused app tests**

Run:

```bash
go test ./internal/app -run 'TestRunDoctor'
```

Expected: PASS for the healthy-board and canonical-validation coverage that exists so far.

### Task 4: Add claim-health and derived-state checks

**Files:**
- Modify: `internal/app/doctor.go`
- Modify: `internal/app/app_test.go`

**Step 1: Add failing tests for claim-health findings**

Cover:
- expired `active` claims producing `warning` findings
- contested active implementation claims producing `error` findings

**Step 2: Add failing tests for derived-state findings**

Cover:
- missing derived files under `indexes/` and `queues/`
- stale derived files whose content differs from the regenerated projection

**Step 3: Implement claim-health checks**

Reuse the existing board-loading and claim-projection helpers to:
- identify active implementation claim winners
- surface tickets with contested active implementation claims
- surface expired claims that still have status `active`

**Step 4: Implement derived-state comparisons without writes**

Add helpers that:
- regenerate the expected JSON indexes and queue text in memory
- compare that output with the on-disk derived files
- report missing or stale files as `warning` findings with `workboard index <path>` suggestions

**Step 5: Re-run the focused app tests**

Run:

```bash
go test ./internal/app -run 'TestRunDoctor'
```

Expected: PASS.

### Task 5: Update docs and end-to-end coverage

**Files:**
- Modify: `README.md`
- Modify: `skills/using-workboard/SKILL.md`
- Modify: `skills/using-workboard/references/current-cli.md`
- Modify: `internal/app/app_test.go`
- Modify: `internal/cli/cli_test.go`
- Add: `docs/plans/2026-03-14-workboard-doctor-design.md`
- Add: `docs/plans/2026-03-14-workboard-doctor.md`

**Step 1: Update user-facing docs**

Document:
- the new top-level `workboard doctor` command
- its read-only behavior
- the exit-code semantics
- example suggested next steps like `workboard validate` and `workboard index`

**Step 2: Add end-to-end command-surface coverage**

Extend tests where helpful so:
- `workboard help` lists `doctor`
- command usage text stays synchronized with the parser

**Step 3: Run focused package tests**

Run:

```bash
go test ./internal/cli ./internal/app
```

Expected: PASS.

### Task 6: Final verification and board sync

**Files:**
- Modify: `README.md`
- Modify: `internal/app/app.go`
- Modify: `internal/app/app_test.go`
- Modify: `internal/cli/cli.go`
- Modify: `internal/cli/cli_test.go`
- Modify: `skills/using-workboard/SKILL.md`
- Modify: `skills/using-workboard/references/current-cli.md`
- Add: `docs/plans/2026-03-14-workboard-doctor-design.md`
- Add: `docs/plans/2026-03-14-workboard-doctor.md`
- Modify: `/Users/sidhartakusnanto/code/issues/workboard/tickets/T-0007/ticket.md`
- Modify: `/Users/sidhartakusnanto/code/issues/workboard/tickets/T-0007/spec.md`
- Modify: `/Users/sidhartakusnanto/code/issues/workboard/tickets/T-0007/plan.md`
- Modify: `/Users/sidhartakusnanto/code/issues/workboard/tickets/T-0007/result.md`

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
go run ./cmd/workboard doctor .
go run ./cmd/workboard index .
go run ./cmd/workboard doctor .
```

Expected:
- help output includes `doctor`
- `doctor` reports board health in a human-readable format
- after regenerating derived state, `doctor` reflects the updated board condition without having mutated anything itself

**Step 3: Sync the board ticket**

Update `T-0007` canonical docs with:
- the approved summary and acceptance criteria in `ticket.md`
- the finalized `doctor` contract in `spec.md`
- the implementation checklist in `plan.md`
- the actual verification and PR details in `result.md`

**Step 4: Inspect the diff and prepare handoff**

Run:

```bash
git status --short
git diff --stat
```

Expected: only the planned CLI, app, docs, and board-ticket changes are present.
