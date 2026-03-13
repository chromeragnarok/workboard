# workboard project-root redirect Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Make all current `workboard` commands honor an optional `.workboard` file in the provided project root so they operate on the referenced board directory.

**Architecture:** Add one shared board-root resolver in the app layer, cover it with app-level tests, and keep the redirect single-hop so command behavior stays explicit and easy to recover. Preserve the existing CLI surface and only change how command roots are resolved before filesystem operations begin.

**Tech Stack:** Go, stdlib `os` and `filepath`, existing app-level tests, README docs

---

### Task 1: Add the first failing redirect tests

**Files:**
- Modify: `internal/app/app_test.go`

**Step 1: Write a failing relative-path redirect test**

Add a test that creates a project root with a `.workboard` file pointing at `../board`, runs `workboard new <project-root> "Title"`, and asserts the ticket is created under the redirected board.

**Step 2: Run the focused test to verify it fails**

Run:

```bash
go test ./internal/app -run TestNewUsesRelativeWorkboardRedirect
```

Expected: FAIL because the app still treats the provided path as the board root.

### Task 2: Cover the rest of the redirect contract

**Files:**
- Modify: `internal/app/app_test.go`

**Step 1: Add more failing tests**

Add tests for:

- absolute `.workboard` targets
- `validate` using the redirected root
- malformed `.workboard` contents failing loudly
- direct board paths still working without redirect

**Step 2: Run the focused redirect tests to verify they fail**

Run:

```bash
go test ./internal/app -run 'WorkboardRedirect|RelativeWorkboardRedirect|AbsoluteWorkboardRedirect'
```

Expected: FAIL until the shared root resolver exists.

### Task 3: Implement shared board-root resolution

**Files:**
- Modify: `internal/app/app.go`

**Step 1: Add a shared resolver**

Create a helper that:

- resolves the provided path to an absolute path
- checks for `.workboard`
- reads and trims the file when present
- accepts absolute targets directly
- resolves relative targets against the project root

**Step 2: Use the resolver in every current command**

Update `runInit`, `runNew`, and `runValidate` to use the resolved board root before they read or write canonical files.

**Step 3: Run the focused tests to verify they pass**

Run:

```bash
go test ./internal/app -run 'WorkboardRedirect|RelativeWorkboardRedirect|AbsoluteWorkboardRedirect'
```

Expected: PASS.

### Task 4: Document the project-root workflow

**Files:**
- Modify: `README.md`

**Step 1: Add README guidance**

Document that a project root may contain a `.workboard` file whose single plain-text value points at the actual board directory, and show both relative and absolute examples briefly.

**Step 2: Re-run the relevant package tests**

Run:

```bash
go test ./internal/app ./internal/validate ./internal/cli
```

Expected: PASS.

### Task 5: Final verification and handoff

**Files:**
- Modify: `docs/plans/2026-03-13-workboard-root-redirect-design.md`
- Modify: `docs/plans/2026-03-13-workboard-root-redirect.md`
- Modify: `internal/app/app.go`
- Modify: `internal/app/app_test.go`
- Modify: `README.md`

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

Expected: only the planned redirect, docs, and test changes are present.

**Step 3: Create the PR**

After verification, push the branch and open a GitHub PR summarizing the redirect behavior, tests, and README updates.
