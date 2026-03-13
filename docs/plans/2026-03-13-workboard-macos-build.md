# workboard macOS Build and Install Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add a macOS-first build/install workflow that produces `bin/workboard` and lets contributors install it into either `~/bin` or `/usr/local/bin` so they can run `workboard` directly.

**Architecture:** Keep the CLI binary entrypoint unchanged and add a repository-root `Makefile` as the thin operational layer around `go build` and filesystem copies. Drive the change with an external integration-style test that shells out to `make`, installs into a temporary HOME-backed bin directory, and verifies the installed binary runs successfully.

**Tech Stack:** Go, `testing`, `os/exec`, stdlib filesystem/path packages, Make, README documentation

---

### Task 1: Document the approved build/install flow

**Files:**
- Create: `docs/plans/2026-03-13-workboard-macos-build-design.md`
- Create: `docs/plans/2026-03-13-workboard-macos-build.md`

**Step 1: Write the approved design down**

Capture the chosen Makefile-based approach, explicit install targets, safety rules, and verification strategy in the design doc.

**Step 2: Save the implementation plan**

Describe the TDD sequence and exact files to modify before touching code.

**Step 3: Commit the docs checkpoint**

Run:

```bash
git add docs/plans/2026-03-13-workboard-macos-build-design.md docs/plans/2026-03-13-workboard-macos-build.md
git commit -m "docs: plan macos build workflow"
```

Expected: a commit containing the approved design and implementation plan.

### Task 2: Add a failing test for the repo tooling

**Files:**
- Create: `build_test.go`

**Step 1: Write the failing tooling test**

Add a Go test that shells out to `make build` and `make install-home`, redirects `HOME` to a temporary directory, and asserts the installed binary exists and can run `validate` against a freshly initialized board.

**Step 2: Run the focused test to verify it fails**

Run:

```bash
go test ./... -run TestMakeBuildAndInstallHome
```

Expected: FAIL because the repository does not yet contain the Makefile targets.

### Task 3: Implement the Makefile targets

**Files:**
- Create: `Makefile`

**Step 1: Add the build target**

Build `./cmd/workboard` into `./bin/workboard` and create the `bin/` directory if needed.

**Step 2: Add explicit install targets**

Implement `install-home` and `install-local` as copy-based targets that install the built binary into `$(HOME)/bin/workboard` and `/usr/local/bin/workboard`.

**Step 3: Add safety and cleanup targets**

Implement `install` as a message-only target plus matching uninstall targets for both install locations.

**Step 4: Run the focused test to verify it passes**

Run:

```bash
go test ./... -run TestMakeBuildAndInstallHome
```

Expected: PASS.

### Task 4: Document the macOS workflow

**Files:**
- Modify: `README.md`

**Step 1: Write the README changes**

Replace the current quick-start examples that rely on `go run` with a short macOS-first build/install section plus direct `workboard` command examples.

**Step 2: Run the focused test suite again**

Run:

```bash
go test ./... -run TestMakeBuildAndInstallHome
```

Expected: PASS with docs updated.

### Task 5: Final verification and handoff

**Files:**
- Modify: `README.md`
- Create: `Makefile`
- Create: `build_test.go`

**Step 1: Run the full test suite**

Run:

```bash
go test ./...
```

Expected: all packages pass.

**Step 2: Verify the build command directly**

Run:

```bash
make build
```

Expected: `bin/workboard` is produced successfully.

**Step 3: Inspect the diff**

Run:

```bash
git status --short
git diff --stat
```

Expected: only the planned docs, tooling, test, and README changes are present.

**Step 4: Create the PR**

After verification, push the branch and open a GitHub PR summarizing the new Makefile workflow, README updates, and tooling test coverage.
