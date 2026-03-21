# Workboard

A file-based ticket management system for software work, optimized for coding agents first and humans second.

This project should be implemented in **Go** and designed to run on **macOS, Windows, and Linux** with minimal platform-specific behavior.

## Current status

Current CLI surface:
- `workboard help`
- `workboard version`
- `workboard doctor [path]`
- `workboard index [path]`
- `workboard init [path]`
- `workboard new [path] "Title" [--priority P1] [--depends-on T-0001]...`
- `workboard reconcile [path]`
- `workboard edit [path] <ticket-id> --depends-on T-0001...`
- `workboard claim [path] <ticket-id> [--actor <actor-id>] [--type <agent|human>] [--ttl-minutes 45] [--intent implement]...`
- `workboard event [path] <ticket-id> [--actor <actor-id>] [--type <agent|human>] --kind <kind> --summary <text> [--payload <key=value>]...`
- `workboard renew [path] <ticket-id> [--actor <actor-id>] [--ttl-minutes 45]`
- `workboard release [path] <ticket-id> [--actor <actor-id>]`
- `workboard show [path] <ticket-id>`
- `workboard skill`
- `workboard validate [path]`

## Install and adopt

Build the binary, put it on your shell `PATH`, then install the bundled coding-agent guidance:

1. Build the CLI from this checkout.

```bash
make build
```

2. Install it into a directory on your `PATH`.

On macOS the repository ships two explicit install targets:

```bash
make install-home
```

Installs to `~/bin/workboard`.

```bash
sudo make install-local
```

Installs to `/usr/local/bin/workboard`.

`make install` is intentionally non-defaulting and prints the explicit targets instead of guessing a destination. If you use `make install-home`, make sure `~/bin` is on your `PATH`. For `zsh`, you can add:

```bash
echo 'export PATH="$HOME/bin:$PATH"' >> ~/.zshrc
exec zsh
```

3. Verify that the installed binary is the one your shell will run.

```bash
command -v workboard
workboard version
workboard help
```

4. Install the bundled `using-workboard` skill for local coding-agent homes.

```bash
workboard skill
```

`workboard skill` installs the bundled `using-workboard` guidance into any detected personal agent homes at `~/.agents`, `~/.codex`, and `~/.claude`. It does not install the `workboard` binary itself. Existing skill installs prompt before overwrite with `yes`, `no`, and `all`.

5. Start using the installed CLI against a board.

Example session after installation:

```bash
export WORKBOARD_ACTOR_ID=pairing-sid
workboard init ./example-board
workboard new ./example-board "Add passwordless email login" --priority P1
workboard index ./example-board
workboard doctor ./example-board
workboard reconcile ./example-board
workboard show ./example-board T-0001
workboard claim ./example-board T-0001
workboard event ./example-board T-0001 --kind worklog --summary "Investigated callback mismatch" --payload outcome=partial
workboard renew ./example-board T-0001
workboard release ./example-board T-0001
workboard edit ./example-board T-0001 --depends-on T-0003
workboard validate ./example-board
```

`claim`, `event`, `renew`, and `release` resolve the actor id in this order: explicit `--actor`, `WORKBOARD_ACTOR_ID`, then in Codex `CODEX_THREAD_ID` mapped to `codex-<thread8>`. Outside Codex, set `WORKBOARD_ACTOR_ID` if you want to omit `--actor`.

You can also run commands from a project root that contains a `.workboard` file pointing at the actual board directory:

```text
./my-app/.workboard
../shared/workboard
```

or:

```text
./my-app/.workboard
/absolute/path/to/shared/workboard
```

When `.workboard` is present, `workboard doctor`, `workboard index`, `workboard init`, `workboard new`, `workboard reconcile`, `workboard edit`, `workboard claim`, `workboard event`, `workboard renew`, `workboard release`, `workboard show`, and `workboard validate` operate on the referenced board directory instead of the project root itself.

`workboard version` and `workboard --version` print the current binary version. When no explicit release version is injected at build time, the binary falls back to the embedded build commit.

`workboard help` prints the current binary version above the top-level command list so you can confirm which build you are running while discovering the supported CLI surface.

`make build VERSION=v0.1.0` injects an explicit release version. Plain `make build` still embeds the build commit and uses that as the displayed version when no release version is provided.

`workboard index` rebuilds shell-friendly derived views from canonical ticket, claim, and event files. It writes:
- `indexes/tickets_by_status.json`
- `indexes/open_claims.json`
- `indexes/agent_picklist.json`
- `queues/ready.txt`
- `queues/blocked.txt`
- `queues/in_progress.txt`

`workboard doctor` inspects canonical protocol health plus operational board health without mutating files. It:
- prints `doctor ok` for a healthy indexed board
- returns exit code `1` when findings are present
- surfaces canonical validation failures, contested active implementation claims, expired active claims, and missing or stale derived files
- suggests follow-up commands like `workboard validate <path>` and `workboard index <path>`

`workboard reconcile` repairs claim and discovery drift while preserving canonical ticket status. It:
- validates canonical files first and fails before writing if validation finds problems
- normalizes expired active claims to `expired`
- normalizes losing active implementation claims to `superseded` as a file-wide claim status when the claim includes `implement` (including mixed-intent claims such as `implement` plus `review`)
- rewrites all derived discovery files when claim state changes or derived files are stale or missing
- prints `board already reconciled at <path>` when canonical claims and derived files are already current
- prints changed-run summaries with `claims normalized: <n>` and `derived files rewritten: 6`
- does not edit `ticket.md` status automatically

`workboard show` renders a compact single-ticket summary from canonical files. It surfaces dependency state, readiness, winning vs contested claims, linked ticket documents, and recent events without requiring existing index files.

`init` creates:
- `project.yaml`
- `agents/`
- `tickets/`
- `indexes/`
- `queues/`
- `templates/` with default `ticket.md`, `spec.md`, `plan.md`, `result.md`, and `agent.yaml`

`new` creates:
- the next ticket directory under `tickets/` using an automatic `T-####` ID
- `ticket.md`, `spec.md`, `plan.md`, and `result.md`
- empty `claims/` and `events/` directories inside the ticket
- `status: backlog` and `priority: P2` by default, unless `--priority` is provided
- an optional normalized dependency list when `--depends-on` is provided

`edit` currently supports:
- replacing a ticket's `dependencies` list with repeatable `--depends-on` flags
- updating `updated_at` when the dependency list changes
- failing if the target ticket or any dependency ticket does not exist
- rejecting dependency cycles before writing canonical files

`claim` currently supports:
- creating or replacing the caller's claim file under `tickets/<id>/claims/`
- accepting omitted `--actor` when the runtime can resolve one
- resolving actor id from `--actor`, `WORKBOARD_ACTOR_ID`, or in Codex `CODEX_THREAD_ID` as `codex-<thread8>`
- defaulting `--type` to `agent`
- defaulting `--ttl-minutes` from `project.yaml`
- defaulting `--intent` to `implement`
- appending a `claim-acquired` event under `tickets/<id>/events/`
- returning a non-zero exit code when no actor id can be resolved
- returning a non-zero exit code when the claim is recorded but loses to an existing active implementation claim

`renew` currently supports:
- accepting omitted `--actor` when the runtime can resolve one
- extending an active claim for the same actor without changing `claim_id`, `acquired_at`, `actor_type`, or `intent`
- defaulting `--ttl-minutes` from `project.yaml`
- preserving implementation-claim winner ordering by leaving `acquired_at` unchanged
- appending a `claim-renewed` event under `tickets/<id>/events/`
- returning a non-zero exit code when no actor id can be resolved
- returning a non-zero exit code when the actor has no active claim, the claim is expired, or the implementation claim is no longer winning

`release` currently supports:
- accepting omitted `--actor` when the runtime can resolve one
- marking the caller's active claim as `released`
- appending a `claim-released` event under `tickets/<id>/events/`
- returning a non-zero exit code when no actor id can be resolved
- returning a non-zero exit code when the actor has no active claim on the ticket

`event` currently supports:
- appending one canonical event file under `tickets/<id>/events/`
- accepting omitted `--actor` when the runtime can resolve one
- requiring `--kind` and `--summary`
- defaulting `--type` to `agent`
- accepting repeatable `--payload <key=value>` flags and storing values as literal strings
- rejecting duplicate payload keys without writing any event file
- returning a non-zero exit code when no actor id can be resolved
- returning a non-zero exit code when the ticket does not exist
- leaving `ticket.md`, claim files, and derived indexes unchanged

`index` currently supports:
- reading canonical ticket, claim, and event files only
- rebuilding `tickets_by_status.json`, `open_claims.json`, and `agent_picklist.json`
- rebuilding `ready.txt`, `blocked.txt`, and `in_progress.txt`
- treating expired claims as inactive for discovery views without mutating canonical claim files

`reconcile` currently supports:
- validating canonical files before any mutation and failing with detailed validation errors when broken
- normalizing claim file status from `active` to `expired` or `superseded` when appropriate, where any losing active claim that includes `implement` is superseded as a whole file
- preserving winning implementation claims and non-expired non-implementation claims
- rebuilding all derived discovery files when claim or derived state needs repair
- leaving `ticket.md` status unchanged

`show` currently supports:
- rendering one ticket's status, priority, readiness, and summary
- showing dependency status and blocked reasons
- surfacing active claims, the winning implementation claim, and contested claim state
- listing linked `ticket.md`, `spec.md`, `plan.md`, and `result.md` paths
- showing recent events from canonical event files

`validate` checks:
- YAML and frontmatter parseability for canonical files
- duplicate agent and ticket IDs
- ticket status and priority membership against `project.yaml`
- dependency references to existing tickets and dependency cycles
- ticket `spec` / `plan` / `result` references
- claim and event timestamp validity

`doctor` checks:
- canonical validation failures through the same underlying validation path
- contested active implementation claims
- expired claims still marked `active`
- missing derived files under `indexes/` and `queues/`
- stale derived files whose on-disk contents differ from the regenerated projection

Dependency rules:
- every `--depends-on` ticket must already exist
- `workboard new` and `workboard edit` reject dependency cycles
- dependency lists are normalized by trimming duplicates and sorting ticket IDs

Example output after `new`:

```text
created ticket T-0001 at /absolute/path/to/example-board/tickets/T-0001
```

Example output after `claim`:

```text
claimed ticket T-0001 for codex-019cf268
```

Example output after `event`:

```text
recorded event on T-0001 for codex-019cf268
```

Example output after `index`:

```text
rebuilt discovery indexes at /absolute/path/to/example-board
```

Example output after `doctor` on a healthy board:

```text
doctor ok
```

Example output after `reconcile` on a healthy board:

```text
board already reconciled at /absolute/path/to/example-board
```

Example output after `reconcile` when repairs are applied:

```text
reconciled board at /absolute/path/to/example-board
claims normalized: 2
derived files rewritten: 6
```

Example output after `renew`:

```text
renewed claim on T-0001 for codex-019cf268
```

## Product intent

Workboard is not a web app pretending to be a filesystem. It is a **filesystem-native coordination protocol** plus a small CLI/reconciler.

The system should let multiple coding agents coordinate software work through normal files that can live inside Google Drive, OneDrive, Dropbox, Syncthing, or a Git repository. The ticket system must remain readable, portable, and recoverable without a database.

## Primary audience

The primary audience is **coding agents** such as Codex or Claude.

That means:
- files must live in deterministic paths
- the most important context must be in small, predictable documents
- writes should be safe under sync latency and multi-writer conditions
- the system should prefer append-only patterns over shared mutable state

Humans are a secondary audience. They should still be able to browse the folder and understand what is happening.

## Best fit and adoption path

Workboard is best used as an **agent-first execution system** for software work. It is a strong fit for solo builders, very small engineering teams, and code-heavy workflows where the important context should live in plain files next to the work rather than behind a hosted UI.

Workboard-only is usually enough when:
- most work is implementation work
- the people involved are mostly engineers or coding agents
- local-first workflows, portability, and inspectable state matter more than dashboards and notifications

As teams grow, the default path should be hybrid:
- keep Workboard for engineering execution, claims, specs, plans, results, and append-only work logs
- add Linear or Jira for roadmap planning, cross-team prioritization, stakeholder visibility, and reporting

Hosted tools usually become primary once coordination overhead is the main problem:
- multiple non-engineering stakeholders need regular visibility
- teams need approvals, notifications, dashboards, and portfolio views
- the bottleneck is no longer "who is implementing this ticket?" but "how do many groups stay aligned?"

For day-to-day coordination, prefer a shared board directory outside the source repository and point to it with `.workboard`. Keep Git focused on source code history rather than using repository commits to transport live claim and event churn.

## Core design principles

1. **Filesystem is the source of truth**
   There is no required database in v1.

2. **Agent-first ergonomics**
   Agents should not need to scan the whole tree to understand one ticket.

3. **Append-mostly shared state**
   New files are safer than repeatedly editing the same shared file under consumer sync systems.

4. **Canonical vs derived state**
   Tickets, claims, and events are canonical. Queues and indexes are regenerated.

5. **Cross-platform by default**
   The implementation should avoid assumptions that only hold on Unix.

6. **Eventual consistency, not perfect locking**
   Google Drive and OneDrive are not transactional coordination systems. Design around that.

7. **Inspectability and recovery**
   A human should be able to recover the project state by reading files and rerunning reconciliation.

## Non-goals for v1

- real-time collaborative editing
- perfect distributed locking
- simultaneous multi-agent implementation on the same ticket
- large binary artifact management
- replacing Git for source code changes
- replacing enterprise PM tools on day one

## Core domain model

Workboard revolves around four concepts.

### 1. Ticket
A ticket is the unit of planned work.

It contains:
- summary
- acceptance criteria
- status
- priority
- dependencies
- pointers to spec, plan, and result documents

### 2. Claim
A claim is an advisory lease indicating that an agent or human intends to work on a ticket.

Claims are used instead of hard locks.

### 3. Event
An event is an append-only record of activity:
- creation
- work log
- status proposal
- review feedback
- blocker
- result publication
- claim acquisition, renewal, or release

### 4. Derived index
Derived indexes are generated summaries such as:
- tickets by status
- open claims
- agent pick list
- dependency graph

Indexes are not the source of truth and must be safe to regenerate.

## Key architectural decision

Use the filesystem for **ticket state**, but continue using **Git for source code work**.

That means:
- Workboard coordinates the work
- agents still edit code in normal Git clones
- ticket outputs may reference commit hashes, branches, and PR URLs

This split is important because synced folders are acceptable for small text metadata but are a poor replacement for normal source control workflows.

## Recommended on-disk layout

```text
/workboard/
  project.yaml
  agents/
    codex-019cf268.yaml
    claude-review.yaml
    human-sid.yaml
  tickets/
    T-0001/
      ticket.md
      spec.md
      plan.md
      result.md
      events/
        2026-03-12T18-02-11Z__codex-019cf268__created.yaml
        2026-03-12T18-14-03Z__human-sid__priority-change.yaml
      claims/
        codex-019cf268.yaml
      artifacts/
        patch-summary.md
  indexes/
    agent_picklist.json
    open_claims.json
    tickets_by_status.json
  queues/
    ready.txt
    in_progress.txt
    blocked.txt
    review.txt
    done.txt
  templates/
  automation/
```

## Canonical files

These files are the source of truth:
- `project.yaml`
- `agents/*.yaml`
- `tickets/*/ticket.md`
- `tickets/*/spec.md`
- `tickets/*/plan.md`
- `tickets/*/result.md`
- `tickets/*/events/*.yaml`
- `tickets/*/claims/*.yaml`

## Derived files

These files are generated and can be rebuilt:
- `indexes/*.json`
- `queues/*.txt`
- dashboards or summary exports

## Why append-only events matter

Cloud sync systems are much better at transporting **new files** than coordinating repeated concurrent edits to the same file.

So for shared activity, prefer:
- creating event files
- creating or replacing one claim file per actor
- keeping mutable summary documents small

Avoid relying on multiple concurrent writers editing the same markdown file frequently.

## Concurrency model

Do not rely on OS file locks or sync-provider conflict resolution.

Use **advisory leases plus optimistic reconciliation**.

Expected behavior:
- only one active implementation claim should win for a ticket
- many review or comment claims may coexist
- if two implementation claims appear, the reconciler resolves the winner deterministically
- expired claims are ignored
- events from losing claimants are preserved for auditability

## Status model

Start simple.

```text
backlog -> ready -> in_progress -> review -> done
                  \-> blocked
```

Recommended v1 behavior:
- agents may move a ticket into `in_progress` only when holding the winning implementation claim
- other status changes should be proposed by event and then applied by a reconciler or human

## Ticket file shape

The first file an agent should read is `ticket.md`.

Example:

```md
---
id: T-0001
title: Add passwordless email login
status: ready
priority: P1
created_at: 2026-03-12T18:02:11Z
updated_at: 2026-03-12T18:14:03Z
requester: human-sid
owner: null
labels: [auth, frontend, backend]
dependencies: [T-0003]
blocked_by: []
parent: null
children: []
spec: spec.md
plan: plan.md
result: result.md
---

## Summary
Users should be able to sign in with magic link email authentication.

## Acceptance Criteria
- User can request a login link by email
- Link expires after 15 minutes
- Existing session flow still works
- Tests cover happy path and expired token case
```

## Claim file shape

Example:

```yaml
version: 1
claim_id: claim_01HR...
ticket_id: T-0001
actor_id: codex-019cf268
actor_type: agent
acquired_at: 2026-03-12T18:21:00Z
expires_at: 2026-03-12T19:06:00Z
intent:
  - implement
status: active
```

## Event file shape

Example:

```yaml
version: 1
event_id: evt_01HQ...
ticket_id: T-0001
timestamp: 2026-03-12T18:20:44Z
actor:
  id: codex-019cf268
  type: agent
kind: worklog
summary: Implemented backend token generation and login endpoint
payload:
  changed_files:
    - packages/auth/src/magic_link.ts
    - apps/web/app/login/page.tsx
  tests_run:
    - pnpm test packages/auth
  outcome: partial
```

## Cross-platform implementation requirements

The Go implementation should:
- use `filepath` and other platform-safe path utilities everywhere
- normalize path handling and avoid hard-coded `/`
- avoid depending on case sensitivity
- tolerate CRLF and LF in text parsing where practical
- treat file watching as an optimization, not as correctness-critical behavior
- work even if the system only performs periodic scans and reconciliation

## Suggested v1 scope

Build a small but solid CLI and reconciliation engine.

Minimum deliverables:
- project scaffold generator
- ticket creation
- claim acquire/renew/release
- event append
- index generation
- queue generation
- validation
- doctor and reconcile commands

## Out of scope for the first pass

- web frontend
- cloud-provider APIs
- SQLite as source of truth
- CRDT editing
- multi-repo orchestration
- advanced scheduling heuristics

## Success criteria for v1

The project is successful when:
- a user can initialize a workboard folder
- a user or agent can create tickets
- an agent can safely claim a ticket
- a second agent can detect that the ticket is already actively implemented
- activity is preserved as append-only events
- indexes can be regenerated from canonical files alone
- the CLI works on macOS, Windows, and Linux
- the system remains understandable by opening the folder in a file explorer

## Preferred implementation style

- keep dependencies minimal
- use standard library whenever reasonable
- keep data structures explicit and easy to test
- avoid premature daemonization; start with CLI-first architecture
- build the project so the reconciler logic can later run either as a CLI command or a long-running service

## Suggested first repo layout

```text
/workboard-cli/
  cmd/
    workboard/
  internal/
    app/
    model/
    fsstore/
    parser/
    reconcile/
    indexer/
    validate/
    cli/
  templates/
  testdata/
  README.md
  AGENTS.md
```

## Notes for future expansion

The file protocol should stay stable even if later versions add:
- a local daemon
- a TUI or web UI
- GitHub or Git integration helpers
- stronger approval workflows
- agent policies

Design the file format so other tools can interoperate with it without embedding the entire CLI.
