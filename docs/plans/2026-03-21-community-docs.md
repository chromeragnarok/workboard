# Community Docs Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add a contributor guide and code of conduct that make the public Workboard repository easier to contribute to without expanding the maintainer burden too quickly.

**Architecture:** Treat this as a repository-metadata and contributor-onboarding pass. Add two root community files, reference them from the README, and keep the guidance aligned with Workboard's existing technical priorities and public maturity level.

**Tech Stack:** Markdown docs, GitHub community health conventions, existing Go build and test workflow, Workboard ticket tracking.

---

### Task 1: Record the docs scope in Workboard and repo planning docs

**Files:**
- Modify: `/Users/sidhartakusnanto/code/issues/workboard/tickets/T-0014/ticket.md`
- Modify: `/Users/sidhartakusnanto/code/issues/workboard/tickets/T-0014/spec.md`
- Modify: `/Users/sidhartakusnanto/code/issues/workboard/tickets/T-0014/plan.md`
- Create: `docs/plans/2026-03-21-community-docs-design.md`
- Create: `docs/plans/2026-03-21-community-docs.md`

**Step 1: Capture the scope**

Document the goal, the intentionally narrow scope, and the public-repo constraints for this pass.

**Step 2: Update the Workboard ticket**

Replace the template text with:
- a concise summary
- acceptance criteria for the two new docs and README pointer
- spec notes about contributor clarity and low-maintenance governance
- a short implementation checklist

### Task 2: Add the contributor docs

**Files:**
- Create: `CONTRIBUTING.md`
- Create: `CODE_OF_CONDUCT.md`
- Modify: `README.md`

**Step 1: Write `CONTRIBUTING.md`**

Cover:
- welcomed contribution types
- local setup
- verification commands
- protocol and doc update expectations
- pull request guidance

**Step 2: Write `CODE_OF_CONDUCT.md`**

Use Contributor Covenant 2.1 with a private GitHub reporting path for `@chromeragnarok`.

**Step 3: Link from the README**

Add a small contributor-facing pointer so the new docs are discoverable from the landing page.

### Task 3: Verify and prepare for handoff

**Files:**
- Verify only

**Step 1: Run repo verification**

Run: `go test ./...`
Expected: PASS

**Step 2: Validate Workboard state**

Run: `go run ./cmd/workboard validate /Users/sidhartakusnanto/code/issues/workboard`
Expected: PASS

**Step 3: Review final diff**

Run: `git diff -- CONTRIBUTING.md CODE_OF_CONDUCT.md README.md docs/plans/2026-03-21-community-docs-design.md docs/plans/2026-03-21-community-docs.md`
Expected: concise community-doc additions only
