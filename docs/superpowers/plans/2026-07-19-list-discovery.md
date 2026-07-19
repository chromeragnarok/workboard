# Protocol-Aware List Discovery Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a canonical-state `workboard list` command with protocol-aware filters and composable table, JSON, newline-path, and NUL-path output.

**Architecture:** Extend the handwritten CLI parser with list options, then add a focused application file that filters the existing canonical board projection and renders stable formats. Keep text matching outside Workboard and update both user documentation and the embedded agent skill with the composition boundary.

**Tech Stack:** Go standard library, existing Workboard parser/projection/fsstore packages, Go tests, embedded Markdown skill assets.

## Global Constraints

- Filesystem canonical state remains the source of truth; `list` must not depend on derived indexes.
- The command is read-only and must not rewrite canonical or derived files.
- No database, vector index, external executable, or new Go dependency is introduced.
- Path handling uses `filepath` and supports macOS, Windows, Linux, and `.workboard` redirects.
- Generic text matching remains delegated to `rg`, `ack`, or equivalent tools.
- `skills/using-workboard/SKILL.md` and `skills/using-workboard/references/current-cli.md` change with the CLI behavior.

---

### Task 1: Parse the list command

**Files:**
- Modify: `internal/cli/cli.go`
- Test: `internal/cli/cli_test.go`

**Interfaces:**
- Consumes: `Parse(args []string) (Command, error)` and existing usage-error conventions.
- Produces: `CommandList`, `ListStatus`, `ListPriority`, `ListUnclaimed`, `ListDependsOn`, `ListDescendantOf`, and `ListFormat` fields on `Command`.

- [ ] **Step 1: Write failing parser tests**

Add table-driven tests that call `Parse` with the default command, explicit path, all supported flags, and each duplicate or malformed flag. Assert default path `.`, default format `table`, preserved filter values, and `usage: workboard list` errors.

- [ ] **Step 2: Run the parser tests and verify RED**

Run: `go test ./internal/cli -run 'TestParseList|TestHelpTextListsListCommand' -count=1`

Expected: FAIL because `CommandList` and list parsing do not exist.

- [ ] **Step 3: Implement minimal parser behavior**

Add the `list` command constant, command fields, switch case, `parseListCommand`, `listUsageError`, and help entry. Parse zero or one positional board path. Reject duplicate filters, missing values, unknown formats, and unknown flags. Store `table` when `--format` is absent.

- [ ] **Step 4: Run parser and full CLI tests and verify GREEN**

Run: `go test ./internal/cli -count=1`

Expected: PASS.

### Task 2: Filter canonical projected tickets

**Files:**
- Create: `internal/app/list.go`
- Modify: `internal/app/app.go`
- Test: `internal/app/app_test.go`

**Interfaces:**
- Consumes: `projectBoard(root string, now time.Time) (*projectedBoard, error)` and parsed list command fields.
- Produces: `runList(root string, filter listFilter, format string, stdout io.Writer) error`, with results ordered by project priority and ticket ID.

- [ ] **Step 1: Write failing application tests for filtering**

Create fixture tickets covering multiple statuses and priorities, a direct dependency, a parent/grandchild chain, active implementation and review-only claims, and an expired implementation claim. Invoke `app.Run` and assert status/priority filters combine with AND, dependency is direct, descendants are transitive, and `--unclaimed` ignores expired/review-only claims but excludes the winning active implementation claim.

- [ ] **Step 2: Run filtering tests and verify RED**

Run: `go test ./internal/app -run 'TestRunList.*Filter|TestRunList.*Unclaimed|TestRunList.*Descendant' -count=1`

Expected: FAIL because `app.Run` cannot dispatch `list`.

- [ ] **Step 3: Implement filtering and validation**

Add `listFilter`, `filterProjectedTickets`, `isDescendantOf`, and configured-value/reference validation in `internal/app/list.go`. Dispatch `CommandList` from `RunWithResolvedVersionAndIO`. Reuse `projectBoard`, sort with `sortProjectedTickets`, and never call derived-state writers.

- [ ] **Step 4: Run application tests and verify GREEN**

Run: `go test ./internal/app -count=1`

Expected: PASS.

### Task 3: Render stable list formats

**Files:**
- Modify: `internal/app/list.go`
- Test: `internal/app/app_test.go`

**Interfaces:**
- Consumes: filtered `[]*projectedTicket` plus the resolved absolute board root.
- Produces: table output, `{"tickets": [...]}` JSON, absolute newline-delimited ticket directories, and absolute NUL-delimited ticket directories.

- [ ] **Step 1: Write failing output-format tests**

Assert table headers and ordered rows, parse JSON and compare all documented fields, assert `paths` line boundaries, assert exact `paths0` bytes including the trailing NUL, and assert empty output behavior for all formats.

- [ ] **Step 2: Run renderer tests and verify RED**

Run: `go test ./internal/app -run 'TestRunList.*(Table|JSON|Paths|Empty)' -count=1`

Expected: FAIL because the renderers are not implemented.

- [ ] **Step 3: Implement renderers**

Use `text/tabwriter` for table output and `encoding/json` with explicit list DTOs for JSON. Normalize nil slices to empty slices when building DTOs. Build absolute ticket-directory paths with `filepath.Join(root, "tickets", ticket.ID)`. Use direct byte writes for `paths0`.

- [ ] **Step 4: Run application and full tests and verify GREEN**

Run: `go test ./... -count=1`

Expected: PASS.

### Task 4: Document composition and update the bundled skill

**Files:**
- Modify: `README.md`
- Modify: `skills/using-workboard/SKILL.md`
- Modify: `skills/using-workboard/references/current-cli.md`
- Test: `internal/app/app_test.go`

**Interfaces:**
- Consumes: the final CLI behavior from Tasks 1–3.
- Produces: human and agent guidance that consistently prefers protocol-aware selection plus external text tooling.

- [ ] **Step 1: Write a failing bundled-skill test**

Extend the existing skill-installation test to assert the installed `SKILL.md` contains `workboard list`, `--format paths0`, external text-search guidance, and the non-canonical vector-index principle.

- [ ] **Step 2: Run the skill test and verify RED**

Run: `go test ./internal/app -run TestRunSkillInstallsUsingWorkboardIntoDetectedHomes -count=1`

Expected: FAIL because the embedded skill does not yet contain the new guidance.

- [ ] **Step 3: Update documentation and skill assets**

Add `list` to the README command surface and reference behavior. Add a discovery/composition section with `rg` examples. Update both required bundled skill touchpoints with exact syntax, filters, formats, claim-first routing, external-tool composition, and optional-derived-only future semantic indexing.

- [ ] **Step 4: Run focused and full tests and verify GREEN**

Run: `go test ./... -count=1`

Expected: PASS.

### Task 5: Final verification and publication

**Files:**
- Review every changed file from Tasks 1–4.

**Interfaces:**
- Consumes: the completed feature and documentation.
- Produces: a verified commit and GitHub pull request.

- [ ] **Step 1: Format and inspect**

Run: `gofmt -w internal/cli/cli.go internal/cli/cli_test.go internal/app/app.go internal/app/list.go internal/app/app_test.go`

Run: `git diff --check`

Expected: no output from `git diff --check`.

- [ ] **Step 2: Run fresh verification**

Run: `go test ./... -count=1`

Run: `make build`

Expected: both commands exit `0`.

- [ ] **Step 3: Review scope and protocol invariants**

Run: `git status --short`

Run: `git diff --stat`

Run: `git diff`

Expected: only list implementation, tests, plans, README, and required skill files have changed; no generated board state or unrelated files are present.

- [ ] **Step 4: Commit, push, and open the PR**

Commit the implementation with an intentional message, push `codex/list-discovery`, and open a non-draft GitHub pull request summarizing behavior, protocol boundaries, documentation, and verification.
