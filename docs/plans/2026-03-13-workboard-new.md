# workboard new Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add a `workboard new` command that creates a canonical ticket scaffold with the next available ticket ID and an optional priority override.

**Architecture:** Extend the current lightweight CLI parser to understand `new`, centralize ticket scaffolding in `fsstore` and `templates`, and drive behavior through app-level tests. Keep the on-disk shape aligned with the validator so newly created tickets are valid immediately.

**Tech Stack:** Go, stdlib filesystem/path packages, embedded templates, existing app-level tests

---

### Task 1: Document the new command contract

**Files:**
- Create: `docs/plans/2026-03-13-workboard-new-design.md`
- Create: `docs/plans/2026-03-13-workboard-new.md`

**Step 1: Write the approved design down**

Capture the command shape, defaults, on-disk layout, and test expectations in the design doc.

**Step 2: Save the implementation plan**

Describe the TDD sequence and exact code areas to touch before implementation starts.

**Step 3: Commit the docs checkpoint**

Run:

```bash
git add docs/plans/2026-03-13-workboard-new-design.md docs/plans/2026-03-13-workboard-new.md
git commit -m "docs: plan workboard new command"
```

Expected: a commit containing the approved design and implementation plan.

### Task 2: Add the first failing test for ticket creation

**Files:**
- Modify: `internal/app/app_test.go`

**Step 1: Write a failing app-level test**

Add a test that initializes a board, runs `workboard new`, and asserts the first ticket scaffold is created under `tickets/T-0001`.

**Step 2: Run the focused test to verify it fails**

Run:

```bash
go test ./internal/app -run TestNewCreatesFirstTicketScaffold
```

Expected: FAIL because `new` is not parsed or not implemented yet.

### Task 3: Implement the minimal `new` command path

**Files:**
- Modify: `internal/cli/cli.go`
- Modify: `internal/app/app.go`
- Modify: `internal/fsstore/workboard.go`
- Modify: `internal/templates/templates.go`
- Optionally create: `internal/fsstore/tickets.go`

**Step 1: Extend CLI parsing**

Parse `new`, accept an optional board path, a required title, and an optional `--priority` flag.

**Step 2: Generate ticket content**

Add helpers that choose the next ticket ID, render `ticket.md`, `spec.md`, `plan.md`, and `result.md`, and create the ticket-local directories.

**Step 3: Wire the app command**

Call the new store/template helpers and print a concise success message with the ticket ID.

**Step 4: Run the focused test to verify it passes**

Run:

```bash
go test ./internal/app -run TestNewCreatesFirstTicketScaffold
```

Expected: PASS.

### Task 4: Cover edge cases and documentation

**Files:**
- Modify: `internal/app/app_test.go`
- Modify: `README.md`

**Step 1: Add more failing tests**

Add tests for incrementing ticket IDs, explicit priority overrides, and validation of a newly created ticket.

**Step 2: Run the focused tests to verify they fail**

Run:

```bash
go test ./internal/app -run 'TestNew'
```

Expected: FAIL until the implementation handles those cases.

**Step 3: Finish the implementation**

Adjust the ticket creation helpers or parser behavior so the new tests pass with the smallest reasonable changes.

**Step 4: Update README usage**

Document `workboard new`, its default priority, and the automatic ID behavior.

**Step 5: Run the focused tests again**

Run:

```bash
go test ./internal/app -run 'TestNew'
```

Expected: PASS.

### Task 5: Final verification and handoff

**Files:**
- Modify: `README.md`
- Modify: `internal/app/app.go`
- Modify: `internal/app/app_test.go`
- Modify: `internal/cli/cli.go`
- Modify: `internal/fsstore/workboard.go`
- Modify: `internal/templates/templates.go`

**Step 1: Run the full test suite**

Run:

```bash
go test ./...
```

Expected: all packages pass.

**Step 2: Inspect the diff**

Run:

```bash
git status --short
git diff --stat
```

Expected: only the planned command, docs, and test changes are present.

**Step 3: Create the PR**

After verification, push the branch and open a GitHub PR summarizing the command, tests, and README updates.
