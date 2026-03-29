# workboard parent-child relationships Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add explicit parent-child ticket relationship workflows so child tickets carry a canonical `parent` reference while parent tickets keep synchronized `children` mirrors.

**Architecture:** Extend the CLI parser for parent-edit flags, centralize parent-child update logic in the app layer so child and parent ticket markdown files stay synchronized, and align validation plus `show` output with the new relationship rules. Keep the canonical source of truth on the child ticket and treat the parent's `children` list as a validated mirror only.

**Tech Stack:** Go, stdlib filesystem/path packages, existing markdown/YAML parser helpers, embedded templates, app and CLI tests

---

### Task 1: Check in the approved design and plan

**Files:**
- Create: `docs/plans/2026-03-28-workboard-parent-child-design.md`
- Create: `docs/plans/2026-03-28-workboard-parent-child.md`

**Step 1: Save the approved design**

Capture the canonical child-side `parent` model, synchronized `children` mirror behavior, CLI surface, validation rules, and testing scope.

**Step 2: Save the implementation plan**

Describe the TDD sequence and exact code areas to touch before implementation starts.

**Step 3: Commit the docs checkpoint**

Run:

```bash
git add docs/plans/2026-03-28-workboard-parent-child-design.md docs/plans/2026-03-28-workboard-parent-child.md
git commit -m "docs: plan parent-child ticket relationships"
```

Expected: a commit containing the approved design and implementation plan.

### Task 2: Add failing CLI parser tests for parent flags

**Files:**
- Modify: `internal/cli/cli_test.go`
- Modify: `internal/cli/cli.go`

**Step 1: Write failing CLI tests**

Cover `workboard new --parent`, `workboard edit --parent`, `workboard edit --clear-parent`, parent-only edits, and invalid mixed usage with both parent flags.

**Step 2: Run the focused tests to verify they fail**

Run:

```bash
go test ./internal/cli -run 'Test(ParseNew|ParseEdit)'
```

Expected: FAIL because parent flags are not yet supported.

### Task 3: Implement minimal CLI support for parent relationship flags

**Files:**
- Modify: `internal/cli/cli.go`
- Modify: `internal/cli/cli_test.go`

**Step 1: Extend the command model**

Add fields for `ParentTicketID` and `ClearParent`.

**Step 2: Implement parsing**

Teach `new` to accept `--parent` and teach `edit` to accept parent-only edits plus the `--clear-parent` mutation path.

**Step 3: Run the focused tests to verify they pass**

Run:

```bash
go test ./internal/cli -run 'Test(ParseNew|ParseEdit)'
```

Expected: PASS.

### Task 4: Add failing app tests for parent-child writes

**Files:**
- Modify: `internal/app/app_test.go`

**Step 1: Write failing tests for `new --parent`**

Cover writing the child's `parent` field, updating the parent's `children` list, and rejecting missing or invalid parents.

**Step 2: Write failing tests for `edit` parent workflows**

Cover reparenting, clearing the parent, preserving unrelated fields, and rejecting self-parent or cycle creation.

**Step 3: Run the focused tests to verify they fail**

Run:

```bash
go test ./internal/app -run 'Test(New|Edit)'
```

Expected: FAIL because parent synchronization is not yet implemented.

### Task 5: Implement synchronized parent-child writes

**Files:**
- Modify: `internal/app/app.go`
- Modify: `internal/fsstore/tickets.go`
- Modify: `internal/model/ticket.go`
- Modify: `internal/model/dependencies.go`
- Modify: `internal/templates/templates.go`

**Step 1: Add normalization helpers**

Create or extend helpers so `children` lists are trimmed, de-duplicated, and lexically sorted.

**Step 2: Add parent validation**

Reject missing parent tickets, self-parenting, and parent cycles before writing any file.

**Step 3: Implement update helpers**

Load the child, old parent, and new parent ticket documents as needed and write synchronized markdown updates atomically through the existing fsstore helpers.

**Step 4: Wire `new` and `edit`**

Teach `runNew` and `runEdit` to apply the new parent relationship logic while preserving existing dependency support.

**Step 5: Run the focused app tests to verify they pass**

Run:

```bash
go test ./internal/app -run 'Test(New|Edit)'
```

Expected: PASS.

### Task 6: Add failing validation and show tests

**Files:**
- Modify: `internal/app/app_test.go`
- Modify: `internal/validate/validate.go`
- Modify: `internal/app/discovery.go`

**Step 1: Write failing validation tests**

Cover missing parents, parent cycles, and `children` mirror drift introduced by manual edits.

**Step 2: Write failing `show` coverage**

Assert the rendered ticket summary includes `parent` and `children`.

**Step 3: Run the focused tests to verify they fail**

Run:

```bash
go test ./internal/app -run 'Test(Validate|Show)'
```

Expected: FAIL until validation and summary output are updated.

### Task 7: Implement validation, `show`, and documentation updates

**Files:**
- Modify: `internal/validate/validate.go`
- Modify: `internal/app/discovery.go`
- Modify: `README.md`
- Modify: `skills/using-workboard/SKILL.md`
- Modify: `skills/using-workboard/references/current-cli.md`
- Modify: `skills/using-workboard/references/file-protocol.md`

**Step 1: Implement validation**

Infer expected child lists from canonical `parent` fields, report mirror drift, and reject missing-parent or parent-cycle state.

**Step 2: Update ticket rendering**

Print `parent` and `children` in `workboard show`.

**Step 3: Update docs and skill touchpoints**

Document the new parent workflow and the child-canonical/mirrored-parent model everywhere users and agents rely on current CLI guidance.

**Step 4: Run focused tests to verify they pass**

Run:

```bash
go test ./internal/app -run 'Test(Validate|Show)'
```

Expected: PASS.

### Task 8: Final verification, board validation, and PR

**Files:**
- Modify: `internal/app/app.go`
- Modify: `internal/app/app_test.go`
- Modify: `internal/cli/cli.go`
- Modify: `internal/cli/cli_test.go`
- Modify: `internal/app/discovery.go`
- Modify: `internal/validate/validate.go`
- Modify: `README.md`
- Modify: `skills/using-workboard/SKILL.md`
- Modify: `skills/using-workboard/references/current-cli.md`
- Modify: `skills/using-workboard/references/file-protocol.md`

**Step 1: Run the full test suite**

Run:

```bash
go test ./...
```

Expected: all packages pass.

**Step 2: Validate the board**

Run:

```bash
workboard validate .
```

Expected: `board valid at <path>`.

**Step 3: Inspect the diff**

Run:

```bash
git status --short
git diff --stat
```

Expected: only the planned relationship, docs, and test changes are present.

**Step 4: Create the PR**

After verification, push the branch and open a GitHub PR summarizing the new parent-child workflows, validation rules, and test coverage.
