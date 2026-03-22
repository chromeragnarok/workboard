# Public Open Source Readiness Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add an MIT license and restructure the README so the repository is ready for a public open-source launch without losing its current CLI reference value.

**Architecture:** Treat this as a documentation and repository-metadata pass, not a product-scope expansion. Add one canonical `LICENSE` file, rewrite the README top-to-bottom into a newcomer-first layout, and keep the existing command-specific details in lower reference sections so current behavior remains documented.

**Tech Stack:** Go 1.26 repository, Markdown docs, existing Makefile install flow, Workboard ticket tracking.

---

### Task 1: Record the work in Workboard and docs

**Files:**
- Modify: `/Users/sidhartakusnanto/code/issues/workboard/tickets/T-0013/ticket.md`
- Modify: `/Users/sidhartakusnanto/code/issues/workboard/tickets/T-0013/spec.md`
- Modify: `/Users/sidhartakusnanto/code/issues/workboard/tickets/T-0013/plan.md`
- Create: `docs/plans/2026-03-21-public-open-source-readiness-design.md`
- Create: `docs/plans/2026-03-21-public-open-source-readiness.md`

**Step 1: Write the scoped design and plan**

Capture:
- the public-launch goal
- the MIT license decision
- the README restructure goals
- the explicit non-goals for this pass

**Step 2: Update the ticket documents**

Replace template text in the Workboard ticket with:
- a concise task summary
- acceptance criteria for the `LICENSE` file and README shape
- spec notes about trust, scope, and public-repo expectations
- a short execution checklist in `plan.md`

**Step 3: Verify the board remains valid**

Run: `go run ./cmd/workboard validate /Users/sidhartakusnanto/code/issues/workboard`
Expected: PASS with exit code `0`

### Task 2: Add the repository license

**Files:**
- Create: `LICENSE`

**Step 1: Add the MIT license text**

Use the standard MIT template and set the copyright holder to:

`Copyright (c) 2026 Sidharta Surya Kusnanto`

**Step 2: Review for correctness**

Confirm:
- the file is top-level
- the license text is complete and unmodified apart from the holder/year line

### Task 3: Restructure the README for public launch readiness

**Files:**
- Modify: `README.md`

**Step 1: Rewrite the top-level framing**

Lead with:
- what Workboard is
- why a filesystem-native system matters
- who it serves first

**Step 2: Add a newcomer quickstart**

Include:
- build/install path
- `workboard init`
- `workboard new`
- one or two follow-up commands that show the workflow

**Step 3: Explain the file model**

Add a short section describing:
- canonical files
- derived indexes/queues
- why that split matters for recovery and sync safety

**Step 4: Keep detailed reference material**

Retain accurate sections for:
- current CLI surface
- actor resolution
- `.workboard` redirects
- install/version notes

**Step 5: Add a realistic project status note**

Set expectations that:
- the project is early
- the filesystem protocol is the primary focus
- the current CLI is functional but still evolving

### Task 4: Verify the repository state

**Files:**
- Verify only

**Step 1: Run the repository test suite**

Run: `go test ./...`
Expected: PASS

**Step 2: Review the diff**

Run: `git diff -- LICENSE README.md docs/plans/2026-03-21-public-open-source-readiness-design.md docs/plans/2026-03-21-public-open-source-readiness.md`
Expected: only the intended docs and metadata changes appear

**Step 3: Summarize remaining public-launch gaps**

Call out likely next steps such as:
- `CONTRIBUTING.md`
- `CODE_OF_CONDUCT.md`
- release/versioning policy
