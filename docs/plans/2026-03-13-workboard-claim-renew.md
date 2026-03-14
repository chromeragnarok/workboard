# workboard claim renewal Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add `workboard renew` so a live claim can extend its lease without losing its original acquisition ordering.

**Architecture:** Extend the existing claim lifecycle with a dedicated CLI command and a narrow app-layer renewal path. Keep claim files stable by rewriting only `expires_at`, append a `claim-renewed` event on success, and reuse the existing implementation-claim winner logic to reject renewals that should no longer keep priority.

**Tech Stack:** Go, existing `internal/cli` parser, `internal/app` command dispatch and claim logic, existing filesystem store helpers, README docs, Go tests

---

### Task 1: Add the first failing parser and dispatch tests

**Files:**
- Modify: `internal/cli/cli_test.go`
- Modify: `internal/app/app_test.go`

**Step 1: Write failing CLI parsing coverage**

Add tests that prove:

- `renew` parses with `TicketID`, `ActorID`, and default path `.`
- `renew` accepts an optional explicit path and `--ttl-minutes`
- `renew` rejects missing `--actor`
- `renew` rejects non-positive `--ttl-minutes`

**Step 2: Write a failing app-level renewal smoke test**

Add a focused app test that creates an active claim, runs `workboard renew`, and expects the claim file to keep `acquired_at` while extending `expires_at`.

**Step 3: Run the focused tests to verify they fail**

Run:

```bash
go test ./internal/cli ./internal/app -run 'Renew|TestParseRenew'
```

Expected: FAIL because `renew` is not implemented yet.

### Task 2: Add the rest of the failing renewal behavior tests

**Files:**
- Modify: `internal/app/app_test.go`

**Step 1: Add failing success-path tests**

Cover:

- default TTL renewal
- TTL override renewal
- `.workboard` redirected root renewal
- `claim-renewed` event payload contents

**Step 2: Add failing rejection tests**

Cover:

- no active claim for actor
- released claim
- expired claim
- active implementation claim that is no longer the winner

**Step 3: Run the focused renewal tests to verify they fail**

Run:

```bash
go test ./internal/app -run 'Renew'
```

Expected: FAIL until the renewal command and logic exist.

### Task 3: Implement CLI parsing and app dispatch for `renew`

**Files:**
- Modify: `internal/cli/cli.go`
- Modify: `internal/app/app.go`

**Step 1: Add the CLI command**

- Add `CommandRenew`
- parse `workboard renew [path] <ticket-id> --actor <actor-id> [--ttl-minutes <minutes>]`
- add help text and a dedicated usage error

**Step 2: Dispatch the new command**

Update `RunWithIO` so `renew` calls a dedicated renewal function and returns the existing exit-code conventions.

**Step 3: Run the parser-focused tests to verify they pass**

Run:

```bash
go test ./internal/cli ./internal/app -run 'Renew|TestParseRenew'
```

Expected: parser and dispatch coverage PASS, with app behavior tests still guiding the remaining work.

### Task 4: Implement renewal logic and event emission

**Files:**
- Modify: `internal/app/claims.go`

**Step 1: Add the renewal path**

Implement `runRenew` so it:

- resolves the board root
- loads project TTL defaults
- verifies the ticket exists
- finds the actor's active, unexpired claim
- rejects non-winning implementation claims
- computes `new_expires_at` as `max(existing_expires_at, now+ttl)`
- rewrites only `expires_at`

**Step 2: Append renewal events**

Add a `claim-renewed` event with the preserved actor info and a payload containing:

- `claim_id`
- `previous_expires_at`
- `new_expires_at`

**Step 3: Run the focused renewal tests to verify they pass**

Run:

```bash
go test ./internal/app -run 'Renew'
```

Expected: PASS.

### Task 5: Update docs and perform final verification

**Files:**
- Modify: `README.md`
- Modify: `docs/plans/2026-03-13-workboard-claim-renew-design.md`
- Modify: `docs/plans/2026-03-13-workboard-claim-renew.md`

**Step 1: Document the command**

Update the README command list, claim-lifecycle section, and examples to include `renew` and explain when to use it instead of `claim`.

**Step 2: Run targeted verification**

Run:

```bash
go test ./internal/cli ./internal/app
```

Expected: PASS.

**Step 3: Run the full suite**

Run:

```bash
go test ./...
```

Expected: all packages pass.

**Step 4: Inspect the final diff**

Run:

```bash
git status --short
git diff --stat
```

Expected: only the planned renewal code, tests, docs, and ticket-related updates are present.

**Step 5: Create the PR**

After verification, push the branch and open a GitHub PR summarizing the new `renew` command, preserved winner semantics, and renewal-event coverage.
