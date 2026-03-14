# workboard skill Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add a `workboard skill` command that installs the bundled `using-workboard` skill into detected Codex and Claude personal skill directories while refusing to overwrite existing installs.

**Architecture:** Extend the lightweight CLI parser with a narrow `skill` verb, embed the bundled skill assets into the binary, and add a small installer layer in the app package that discovers supported homes and copies files into missing targets. Drive the feature with parser tests and app-level filesystem tests that simulate Codex and Claude homes under temporary directories.

**Tech Stack:** Go, stdlib filesystem/path packages, embedded assets, existing CLI/app test patterns

---

### Task 1: Record the approved design and plan

**Files:**
- Create: `docs/plans/2026-03-13-workboard-skill-design.md`
- Create: `docs/plans/2026-03-13-workboard-skill.md`

**Step 1: Save the approved design**

Capture the command scope, target detection rules, non-overwrite behavior, output, and test expectations in the design doc.

**Step 2: Save the implementation plan**

Describe the TDD sequence, the exact code areas to touch, and the verification commands before implementation begins.

**Step 3: Commit the docs checkpoint**

Run:

```bash
git add docs/plans/2026-03-13-workboard-skill-design.md docs/plans/2026-03-13-workboard-skill.md
git commit -m "docs: plan workboard skill command"
```

Expected: a commit containing the approved design and implementation plan.

### Task 2: Add the first failing tests for command parsing and install flow

**Files:**
- Modify: `internal/cli/cli_test.go`
- Modify: `internal/app/app_test.go`

**Step 1: Write failing parser coverage**

Add a test that proves `workboard skill` parses successfully and a usage test that rejects extra arguments.

**Step 2: Write a failing app-level install test**

Add a test that creates temporary Codex and Claude homes, runs `workboard skill`, and asserts the bundled files are created under `skills/using-workboard`.

**Step 3: Run the focused tests to verify they fail**

Run:

```bash
go test ./internal/cli ./internal/app -run 'TestParseSkill|TestRunSkill'
```

Expected: FAIL because the parser and app do not implement `skill` yet.

### Task 3: Implement the minimal command and embedded skill assets

**Files:**
- Modify: `internal/cli/cli.go`
- Modify: `internal/app/app.go`
- Create: `internal/skills/assets/...`
- Create: `internal/skills/skills.go`

**Step 1: Extend CLI parsing**

Add the `skill` command with no positional arguments and a dedicated usage error.

**Step 2: Embed the bundled skill**

Embed the `skills/using-workboard` directory into a small internal package that can expose the bundled files and relative paths.

**Step 3: Wire the app command**

Add the new app command path and the minimal installer logic needed to discover targets, skip existing installs, and install missing ones.

**Step 4: Run the focused tests to verify they pass**

Run:

```bash
go test ./internal/cli ./internal/app -run 'TestParseSkill|TestRunSkill'
```

Expected: PASS.

### Task 4: Cover partial-install edge cases and documentation

**Files:**
- Modify: `internal/app/app_test.go`
- Modify: `README.md`

**Step 1: Add more failing app-level tests**

Cover already-installed targets, all-targets-already-installed failure, and no-supported-home failure.

**Step 2: Run the focused tests to verify they fail**

Run:

```bash
go test ./internal/app -run 'TestRunSkill'
```

Expected: FAIL until the installer handles the remaining cases.

**Step 3: Finish the implementation**

Tighten the installer logic and output so the edge-case tests pass without adding unnecessary flags or abstractions.

**Step 4: Update README usage**

Document `workboard skill`, the supported target homes, and the skip-existing behavior.

**Step 5: Run the focused tests again**

Run:

```bash
go test ./internal/app -run 'TestRunSkill'
```

Expected: PASS.

### Task 5: Final verification and release prep

**Files:**
- Modify: `README.md`
- Modify: `internal/app/app.go`
- Modify: `internal/app/app_test.go`
- Modify: `internal/cli/cli.go`
- Modify: `internal/cli/cli_test.go`
- Create: `internal/skills/assets/...`
- Create: `internal/skills/skills.go`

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

Expected: only the planned command, embedded skill assets, docs, and tests are present.

**Step 3: Create the PR**

After verification, push the branch and open a GitHub PR summarizing the command, tests, and README updates.
