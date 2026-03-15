# workboard reconcile command Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add `workboard reconcile` so callers can normalize canonical claim state and regenerate derived discovery files without automatically editing ticket status.

**Architecture:** Extend the CLI parser and app dispatcher with a narrow `reconcile` command, then add an app-layer reconciliation helper that fails fast on canonical validation problems, rewrites only claim files that need terminal status changes, and reuses the existing derived projection and writer logic afterward. Keep behavior intentionally small: claims plus indexes and queues only.

**Tech Stack:** Go, stdlib path and time helpers, existing app and CLI tests, current validate and discovery logic, README, bundled `using-workboard` skill docs

---

### Task 1: Lock down CLI parsing and help text for `reconcile`

**Files:**
- Modify: `internal/cli/cli.go`
- Modify: `internal/cli/cli_test.go`

**Step 1: Write the first failing parser test**

Add a CLI parser test that accepts `[]string{"reconcile", "./example-board"}` and asserts:
- `Name == CommandReconcile`
- `Path == "./example-board"`

**Step 2: Add failing parser coverage for usage rules**

Add parser tests for:
- defaulting `path` to `.`
- rejecting extra positional arguments after the optional path
- including `reconcile` in help output

**Step 3: Run the focused parser tests to verify they fail**

Run:

```bash
go test ./internal/cli -run 'TestParseReconcile|TestHelpPrints'
```

Expected: FAIL because `reconcile` is not yet a recognized top-level command.

**Step 4: Implement the minimal parser changes**

Update `internal/cli/cli.go` to:
- add `CommandReconcile`
- add `parseReconcileCommand`
- route `Parse` to the new parser
- add `reconcile` to the shared top-level help text

**Step 5: Re-run the focused parser tests**

Run:

```bash
go test ./internal/cli -run 'TestParseReconcile|TestHelpPrints'
```

Expected: PASS.

### Task 2: Add app-level red tests for no-op and fail-fast behavior

**Files:**
- Modify: `internal/app/app_test.go`

**Step 1: Write the first failing healthy-board test**

Add an app test that:
- initializes a temporary board
- runs `index`
- runs `app.Run([]string{"reconcile", root}, ...)`
- expects exit code `0`
- checks stdout for `board already reconciled`

**Step 2: Add a failing validation-stop test**

Add a test that:
- initializes a temporary board
- creates at least one claim and derived file
- breaks one canonical file
- runs `reconcile`
- expects exit code `1`
- asserts the claim file and a derived file remain unchanged

**Step 3: Add a failing redirect test**

Add a `.workboard` redirect test proving `reconcile` works when run from a project root that points at a separate board directory.

**Step 4: Run the focused app tests to verify they fail**

Run:

```bash
go test ./internal/app -run 'TestRunReconcile'
```

Expected: FAIL because the app does not yet dispatch or implement `reconcile`.

### Task 3: Implement the `reconcile` command shell and no-op path

**Files:**
- Modify: `internal/app/app.go`
- Create: `internal/app/reconcile.go`

**Step 1: Add the new dispatch case**

Update `internal/app/app.go` so `RunWithIO` routes `cli.CommandReconcile` to a new `runReconcile` helper.

**Step 2: Add reconciliation report types**

Create `internal/app/reconcile.go` with small private types for:
- one reconciliation report
- counts for normalized claims and rewritten derived files

**Step 3: Add the fail-fast validation gate**

Implement `runReconcile` so it:
- resolves the board root
- calls `validate.Root`
- returns an error before any writes when validation problems exist

**Step 4: Add the no-op summary path**

Implement the initial reporting path so a healthy board with no needed claim changes prints:

```text
board already reconciled at <abs-root>
```

**Step 5: Re-run the focused app tests**

Run:

```bash
go test ./internal/app -run 'TestRunReconcile'
```

Expected: PASS for the no-op and validation-stop coverage that exists so far.

### Task 4: Add claim normalization behavior

**Files:**
- Modify: `internal/app/reconcile.go`
- Modify: `internal/app/app_test.go`

**Step 1: Add a failing expired-claim test**

Cover:
- an `active` claim whose `expires_at` is in the past
- `reconcile` rewriting its status to `expired`
- `open_claims.json` excluding it after reconciliation

**Step 2: Add a failing contested-claim test**

Cover:
- two active implementation claims on the same ticket
- the earliest unexpired claim staying `active`
- the losing claim becoming `superseded`
- regenerated discovery state no longer marking the ticket contested

**Step 3: Implement claim scanning and winner selection**

Reuse the current claim listing and winner logic to:
- identify expired active claims
- identify the one winning unexpired implementation claim per ticket
- queue non-winning active implementation claims for rewrite

**Step 4: Implement minimal canonical rewrites**

Rewrite only the claim files that need status changes:
- `active` -> `expired`
- `active` -> `superseded`

Do not touch:
- already non-active claims
- winning implementation claims
- active non-implementation claims that are still live

**Step 5: Re-run the focused app tests**

Run:

```bash
go test ./internal/app -run 'TestRunReconcile'
```

Expected: PASS.

### Task 5: Rebuild derived state after reconciliation

**Files:**
- Modify: `internal/app/reconcile.go`
- Modify: `internal/app/discovery.go`
- Modify: `internal/app/app_test.go`

**Step 1: Add a failing derived-refresh test**

Cover a board where:
- a losing claim currently makes derived state contested or stale
- `reconcile` fixes the claim status
- `indexes/*.json` and `queues/*.txt` are rewritten to match the repaired canonical state

**Step 2: Extract or reuse derived writers carefully**

Add the smallest helper needed so `reconcile` can reuse the same derived write path as `index` without copy-pasting six file writes.

**Step 3: Implement post-repair projection and write**

After claim rewrites:
- rebuild the board projection fresh
- rewrite `tickets_by_status.json`
- rewrite `open_claims.json`
- rewrite `agent_picklist.json`
- rewrite `ready.txt`
- rewrite `blocked.txt`
- rewrite `in_progress.txt`

**Step 4: Implement changed-run summary output**

When changes occur, print:

```text
reconciled board at <abs-root>
claims normalized: <n>
derived files rewritten: 6
```

**Step 5: Re-run the focused app tests**

Run:

```bash
go test ./internal/app -run 'TestRunReconcile'
```

Expected: PASS.

### Task 6: Update docs and board tracking

**Files:**
- Modify: `README.md`
- Modify: `skills/using-workboard/SKILL.md`
- Modify: `skills/using-workboard/references/current-cli.md`
- Modify: `/Users/sidhartakusnanto/code/issues/workboard/tickets/T-0009/ticket.md`
- Modify: `/Users/sidhartakusnanto/code/issues/workboard/tickets/T-0009/spec.md`
- Modify: `/Users/sidhartakusnanto/code/issues/workboard/tickets/T-0009/plan.md`
- Add: `docs/plans/2026-03-14-workboard-reconcile-design.md`
- Add: `docs/plans/2026-03-14-workboard-reconcile.md`

**Step 1: Update user-facing docs**

Document:
- the new top-level `workboard reconcile` command
- its read-write scope
- the `expired` and `superseded` claim statuses
- the fact that automatic ticket status edits are still out of scope

**Step 2: Sync the board ticket docs**

Update `T-0009` canonical docs with:
- the approved summary and acceptance criteria in `ticket.md`
- the first-version command contract in `spec.md`
- the implementation checklist in `plan.md`

**Step 3: Run focused package tests**

Run:

```bash
go test ./internal/cli ./internal/app
```

Expected: PASS.

### Task 7: Final verification and handoff

**Files:**
- Modify: `README.md`
- Modify: `internal/app/app.go`
- Modify: `internal/app/app_test.go`
- Modify: `internal/app/discovery.go`
- Modify: `internal/app/reconcile.go`
- Modify: `internal/cli/cli.go`
- Modify: `internal/cli/cli_test.go`
- Modify: `skills/using-workboard/SKILL.md`
- Modify: `skills/using-workboard/references/current-cli.md`
- Modify: `/Users/sidhartakusnanto/code/issues/workboard/tickets/T-0009/ticket.md`
- Modify: `/Users/sidhartakusnanto/code/issues/workboard/tickets/T-0009/spec.md`
- Modify: `/Users/sidhartakusnanto/code/issues/workboard/tickets/T-0009/plan.md`
- Add: `docs/plans/2026-03-14-workboard-reconcile-design.md`
- Add: `docs/plans/2026-03-14-workboard-reconcile.md`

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
go run ./cmd/workboard reconcile /Users/sidhartakusnanto/code/issues/workboard
go run ./cmd/workboard doctor /Users/sidhartakusnanto/code/issues/workboard
```

Expected:
- help output includes `reconcile`
- `reconcile` normalizes any repairable claim state and rewrites derived files
- `doctor` reflects the repaired board afterward

**Step 3: Inspect the diff and prepare handoff**

Run:

```bash
git status --short
git diff --stat
```

Expected: only the planned CLI, app, docs, and board-ticket changes are present.
