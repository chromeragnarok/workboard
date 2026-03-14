# workboard dependencies Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add dependency management to `workboard new` and a new `workboard edit` command so tickets can depend on existing tickets without allowing dependency cycles.

**Architecture:** Extend the CLI parser for repeatable dependency flags and a focused `edit` verb, centralize ticket load/save helpers in the app and storage layers, and enforce cycle checks against the full ticket graph before writing canonical files. Keep validation aligned with the same dependency rules so manual file edits remain detectable and recoverable.

**Tech Stack:** Go, stdlib filesystem/path packages, existing markdown/YAML parser helpers, embedded templates, app and CLI tests

---

### Task 1: Check in the approved design and plan

**Files:**
- Create: `docs/plans/2026-03-13-workboard-dependencies-design.md`
- Create: `docs/plans/2026-03-13-workboard-dependencies.md`

**Step 1: Save the approved design**

Capture the new CLI surface, dependency semantics, cycle rules, and testing scope in the design doc.

**Step 2: Save the implementation plan**

Describe the TDD sequence and exact code areas to touch before implementation starts.

**Step 3: Commit the docs checkpoint**

Run:

```bash
git add docs/plans/2026-03-13-workboard-dependencies-design.md docs/plans/2026-03-13-workboard-dependencies.md
git commit -m "docs: plan workboard ticket dependencies"
```

Expected: a commit containing the approved design and implementation plan.

### Task 2: Add failing parser tests for dependency flags and edit usage

**Files:**
- Modify: `internal/cli/cli_test.go`
- Modify: `internal/cli/cli.go`

**Step 1: Write failing CLI tests**

Add tests covering repeatable `--depends-on` parsing for `new`, dependency parsing for `edit`, and invalid `edit` usage with no supported flags.

**Step 2: Run the focused tests to verify they fail**

Run:

```bash
go test ./internal/cli -run 'Test(ParseNew|ParseEdit)'
```

Expected: FAIL because the parser does not yet support those flags or the `edit` command.

### Task 3: Implement minimal CLI support for `edit` and dependency flags

**Files:**
- Modify: `internal/cli/cli.go`
- Modify: `internal/cli/cli_test.go`

**Step 1: Extend the command model**

Add fields for ticket ID and dependency IDs, plus a new `edit` command constant.

**Step 2: Implement parsing**

Teach `new` to accept repeatable `--depends-on` flags and teach `edit` to parse `[path] <ticket-id>` plus repeatable dependency flags.

**Step 3: Run the focused tests to verify they pass**

Run:

```bash
go test ./internal/cli -run 'Test(ParseNew|ParseEdit)'
```

Expected: PASS.

### Task 4: Add failing app tests for dependency writes and graph safety

**Files:**
- Modify: `internal/app/app_test.go`

**Step 1: Write failing tests for `new` dependencies**

Cover normalized dependency writes, rejection of missing dependency targets, and rejection of dependency cycles.

**Step 2: Write failing tests for `edit`**

Cover dependency replacement, `updated_at` refresh, missing target rejection, and cycle rejection.

**Step 3: Run the focused tests to verify they fail**

Run:

```bash
go test ./internal/app -run 'Test(New|Edit)'
```

Expected: FAIL because dependency validation and editing are not implemented yet.

### Task 5: Implement ticket load/save helpers and dependency graph checks

**Files:**
- Modify: `internal/app/app.go`
- Modify: `internal/fsstore/tickets.go`
- Modify: `internal/parser/markdown.go`
- Modify: `internal/model/ticket.go`

**Step 1: Add ticket read/write helpers**

Load existing ticket frontmatter, update dependency lists, and write ticket markdown back safely.

**Step 2: Validate dependency targets**

Ensure all dependency ticket IDs exist before `new` creates a ticket or `edit` rewrites a ticket.

**Step 3: Add cycle detection**

Build a dependency graph from existing tickets plus the proposed change and reject self-dependency or any reachable cycle.

**Step 4: Wire the app commands**

Teach `runNew` to persist dependencies and add a new `runEdit` command path for dependency updates.

**Step 5: Run the focused app tests to verify they pass**

Run:

```bash
go test ./internal/app -run 'Test(New|Edit)'
```

Expected: PASS.

### Task 6: Add validation coverage for dependency cycles

**Files:**
- Modify: `internal/validate/validate.go`
- Modify: `internal/app/app_test.go` or add a focused validation test file if clearer

**Step 1: Write the failing validation test**

Create a board fixture with a dependency cycle in canonical ticket files and assert `validate` reports it.

**Step 2: Run the focused validation test to verify it fails**

Run:

```bash
go test ./internal/app -run TestValidate
```

Expected: FAIL until cycle reporting is implemented.

**Step 3: Implement cycle reporting**

Traverse the canonical dependency graph during validation and emit problems for tickets participating in a cycle.

**Step 4: Run the focused validation test again**

Run:

```bash
go test ./internal/app -run TestValidate
```

Expected: PASS.

### Task 7: Final verification, docs, and PR

**Files:**
- Modify: `README.md`
- Modify: `internal/app/app.go`
- Modify: `internal/app/app_test.go`
- Modify: `internal/cli/cli.go`
- Modify: `internal/cli/cli_test.go`
- Modify: `internal/fsstore/tickets.go`
- Modify: `internal/validate/validate.go`

**Step 1: Update README usage**

Document dependency flags for `new`, the new `edit` command, and the no-missing-target/no-cycle rules.

**Step 2: Run the full test suite**

Run:

```bash
go test ./...
```

Expected: all packages pass.

**Step 3: Inspect the diff**

Run:

```bash
git status --short
git diff --stat
```

Expected: only the planned dependency, validation, docs, and test changes are present.

**Step 4: Create the PR**

After verification, push the branch and open a GitHub PR summarizing the new dependency workflows, cycle detection, and test coverage.
