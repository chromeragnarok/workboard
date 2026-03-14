# workboard skill overwrite prompt Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Make `workboard skill` prompt before overwriting an existing bundled `using-workboard` install, with `yes`, `no`, and `all` responses.

**Architecture:** Keep the CLI surface unchanged and extend the app layer with a small interactive installer flow. Thread stdin through a new internal app entrypoint so tests can drive prompt responses deterministically, then update the installer to distinguish missing targets from existing ones, prompt once per existing target directory, and report overwrite or skip outcomes. Finish by updating the bundled `using-workboard` skill docs to match the new CLI behavior.

**Tech Stack:** Go, stdlib I/O and filesystem packages, existing app/CLI test patterns, embedded bundled skill assets

---

### Task 1: Record the approved design and plan

**Files:**
- Create: `docs/plans/2026-03-13-workboard-skill-overwrite-design.md`
- Create: `docs/plans/2026-03-13-workboard-skill-overwrite.md`

**Step 1: Save the approved design**

Capture the prompt behavior, `yes`/`no`/`all` semantics, non-interactive failure mode, and documentation scope in the design doc.

**Step 2: Save the implementation plan**

Describe the TDD sequence, exact files to touch, and final verification commands before code changes begin.

### Task 2: Add failing tests for interactive overwrite behavior

**Files:**
- Modify: `internal/app/app_test.go`

**Step 1: Write the first failing overwrite test**

Add a test that seeds an existing target, runs `workboard skill` with `yes` on stdin, and expects the bundled skill contents to replace the existing files.

**Step 2: Write the next failing prompt-flow tests**

Add coverage for `no`, `all`, invalid input followed by a valid answer, and non-interactive stdin failure.

**Step 3: Run the focused tests to verify they fail**

Run:

```bash
go test ./internal/app -run 'TestRunSkill'
```

Expected: FAIL because `workboard skill` still skips existing targets and cannot read prompt input.

### Task 3: Thread stdin through the app entrypoint

**Files:**
- Modify: `cmd/workboard/main.go`
- Modify: `internal/app/app.go`

**Step 1: Write the minimal plumbing**

Introduce an internal entrypoint that accepts `stdin`, `stdout`, and `stderr`, while preserving the existing `app.Run` surface for current callers.

**Step 2: Update the CLI executable**

Pass `os.Stdin` into the app so the command can prompt in real CLI runs.

**Step 3: Run the focused tests again**

Run:

```bash
go test ./internal/app -run 'TestRunSkill'
```

Expected: still FAIL, but now the app code can read test-provided stdin once the installer is updated.

### Task 4: Implement the overwrite prompt flow

**Files:**
- Modify: `internal/app/skill.go`

**Step 1: Write the minimal installer changes**

Detect existing targets, prompt once per existing directory, honor `yes`, `no`, and `all`, and report `installed`, `overwrote`, or `skipped` outcomes.

**Step 2: Add non-interactive protection**

Fail clearly when a prompt is required but stdin is not a terminal-like input for the command.

**Step 3: Run the focused tests to verify they pass**

Run:

```bash
go test ./internal/app -run 'TestRunSkill'
```

Expected: PASS.

### Task 5: Update bundled skill docs and finish verification

**Files:**
- Modify: `skills/using-workboard/SKILL.md`
- Modify: `skills/using-workboard/references/current-cli.md`

**Step 1: Update the bundled docs**

Describe that `workboard skill` now prompts before overwriting existing installs and document the `yes`, `no`, and `all` responses.

**Step 2: Run the full verification suite**

Run:

```bash
go test ./...
```

Expected: all packages pass.

**Step 3: Inspect the final diff**

Run:

```bash
git status --short
git diff --stat
```

Expected: only the planned app, docs, and test updates are present.

**Step 4: Prepare the branch for handoff**

Commit the verified changes, push `codex/skill-overwrite-prompt`, and open a GitHub PR summarizing the new prompt behavior and verification coverage.
