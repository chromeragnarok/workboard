---
name: using-workboard
description: Use when a repository manages work with Workboard, contains a `.workboard` pointer or `project.yaml`, or the user asks Codex to create, edit, validate, or install Workboard board and skill files from within a project.
---

# Using Workboard

## Overview

Use Workboard as a filesystem protocol first and a CLI second. Prefer the CLI for supported operations, but keep canonical file edits explicit, minimal, and recoverable when the current binary does not yet implement a workflow. Once your work narrows to one specific ticket, claim it before meaningful ticket-level investigation, analysis, review, or other read-only work so parallel threads do not drift into the same ticket.

## Workflow

1. Locate the board.
   - If the user provides a board path, use it.
   - Otherwise check the current project root for `.workboard`.
   - If `.workboard` exists, run Workboard commands from that project root and let the CLI resolve the redirect.
   - If `.workboard` is absent, look for `project.yaml` and `tickets/` and treat that directory as the board root.
   - If neither is present, ask whether to initialize a board with `workboard init [path]`.

2. Check how Workboard is available.
   - Prefer an installed `workboard` binary.
   - Only use `go run ./cmd/workboard ...` when you are inside the Workboard source repository itself.
   - If no CLI is available, operate on canonical files directly and call that out to the user.

3. Verify the command exists before promising it.
   - The current CLI in this repository supports `help`, `version`, `doctor`, `index`, `init`, `list`, `new`, `reconcile`, `edit`, `claim`, `event`, `renew`, `release`, `show`, `skill`, and `validate`.
   - Read [references/current-cli.md](references/current-cli.md) for exact usage, defaults, and `workboard skill` install behavior.

4. Claim before ticket-scoped work.
   - Broad board discovery can stay unclaimed while you use `workboard list`, scan queues or indexes, or compare candidate tickets.
   - Once you pick a specific ticket for non-trivial attention, claim it before running `workboard show` for that ticket, opening its files, or digging through its claims and events.
   - Do this even for investigation, root-cause analysis, planning, review, triage, or other read-only work on that ticket.
   - If the work is not implementation, pass explicit `--intent` values such as `investigate` or `review` instead of relying on the default.

5. Choose the safest execution path.
   - Use the CLI for `help`, `version`, `doctor`, `index`, `init`, `list`, `new`, `reconcile`, `edit`, `claim`, `event`, `renew`, `release`, `show`, `skill`, and `validate`.
   - Read or edit canonical ticket files directly for ticket content, plans, specs, results, or workflows that are not yet covered by the CLI.
   - Read [references/file-protocol.md](references/file-protocol.md) before manual claim or event work or when repairing board state.

## Rules

- Filesystem state is canonical; indexes and queues are derived.
- Keep `ticket.md` compact and agent-readable.
- Claim a ticket before ticket-specific investigation, analysis, planning, review, or other non-trivial read-only work; do not wait until you are ready to edit files.
- Only stay unclaimed while doing board-wide discovery or deciding which ticket to take.
- In normal Codex use, leave `--actor` unset so `claim`, `event`, `renew`, and `release` keep using the default per-thread actor id. Only pass an explicit actor when you intentionally manage your own parallel-process naming scheme.
- Track ticket dependencies in `ticket.md` frontmatter, not only in prose inside `spec.md` or `plan.md`.
- Prefer `workboard new ... --depends-on ...` and `workboard edit ... --depends-on ...` for dependency updates when the CLI is available.
- Track parent-child relationships in `ticket.md` frontmatter too: the child ticket's `parent` field is canonical, while the parent's `children` list is a synchronized mirror.
- Prefer `workboard new ... --parent ...`, `workboard edit ... --parent ...`, and `workboard edit ... --clear-parent` for parent-child updates when the CLI is available.
- Prefer new event files over repeated shared-file edits.
- Never silently "fix" canonical data. Explain the issue and make the repair explicit.
- Use UTC timestamps in machine-readable fields and filenames.
- Keep paths relative inside a ticket when pointing to `spec.md`, `plan.md`, and `result.md`.
- Run `workboard validate [path]` after canonical edits when the CLI is available.
- Use `workboard list` for protocol-aware selection by status, priority, claim state, dependency, or hierarchy.
- Delegate generic text search to established tools such as `rg`, `ack`, or equivalent tools instead of expecting Workboard to duplicate them.
- Compose tools through `list --format paths` or `list --format paths0`; prefer `paths0` when ticket paths may contain whitespace.
- Treat any future semantic or vector-search index as optional, derived, disposable, and non-canonical. It must never become required to inspect or recover the board.

## Common Tasks

### Discover available commands

Run `workboard help`.

Expect:
- a version line for the current binary
- a top-level usage line
- the current list of supported commands
- exit code `0`

### Show the current binary version

Run `workboard version` or `workboard --version`.

Expect:
- one `workboard <version>` line on stdout
- an injected release version when the binary was built with explicit metadata
- otherwise the build-time git commit embedded in the binary
- exit code `0`

### Initialize a board

Run `workboard init [path]`.

Expect:
- `project.yaml`
- `agents/`
- `tickets/`
- `indexes/`
- `queues/`
- `templates/`

### Create a ticket

Run `workboard new [path] "<title>" [--priority <priority>] [--parent <ticket-id>] [--depends-on <ticket-id>]...`.

Expect:
- the next `T-####` ticket directory
- `ticket.md`, `spec.md`, `plan.md`, `result.md`
- empty `claims/` and `events/` directories

Current defaults:
- path `.`
- priority `P2`
- status `backlog`
- requester `human-requester`

Parent rules:
- `--parent` must reference an existing ticket
- the new child's `parent` field becomes canonical for that relationship
- the parent ticket's `children` list is updated as a synchronized mirror
- parent cycles are rejected

Dependency rules:
- every `--depends-on` target must already exist
- duplicate dependency IDs are normalized away and stored in lexical order
- dependency cycles are rejected

### List and filter tickets

Run `workboard list [path] [--status <status>] [--priority <priority>] [--unclaimed] [--depends-on <ticket-id>] [--descendant-of <ticket-id>] [--format <table|json|paths|paths0>]`.

Expect:
- direct reads of canonical ticket, claim, and event files without requiring generated indexes
- different filters to combine with logical AND
- `--depends-on` to match direct dependencies only
- `--descendant-of` to match transitive descendants without including the ancestor
- `--unclaimed` to exclude active winning implementation claims while ignoring expired and non-implementation claims
- priority-order sorting from `project.yaml`, followed by lexical ticket ID
- `table` output by default, stable `json`, absolute newline-delimited ticket directories from `paths`, and absolute NUL-delimited ticket directories from `paths0`
- no canonical or derived writes

Use it for broad routing before choosing a ticket. Once one result becomes the focus, claim that ticket before deeper inspection.

Use standard text tools for content matching across all tickets:

```bash
rg -n -i "authentication" tickets/
```

Compose protocol-aware selection with generic text search when the board path or filters matter:

```bash
workboard list . --status ready --unclaimed --format paths0 |
  xargs -0 rg -n -i "authentication"
```

Workboard should only add a future `search` operation for capabilities beyond ordinary text matching, such as semantic or hybrid retrieval. Any embeddings or vector index must remain an opt-in derived accelerator rather than protocol state.

### Edit ticket dependencies or parent relationships

Run `workboard edit [path] <ticket-id> [--depends-on <ticket-id>...] [--parent <ticket-id> | --clear-parent]`.

Expect:
- the ticket's `dependencies` list is replaced when `--depends-on` is provided
- the ticket's canonical `parent` field is set with `--parent` or cleared with `--clear-parent`
- the old and new parent tickets' `children` mirrors are synchronized when the relationship changes
- `updated_at` is refreshed
- the command fails if the target ticket is missing, any referenced ticket is missing, both parent flags are provided, or the resulting dependency or parent graph would contain a cycle

### Claim a ticket

Run `workboard claim [path] <ticket-id> [--actor <actor-id>] [--type <agent|human>] [--ttl-minutes <minutes>] [--intent <value>]...`.

Expect:
- the actor's claim file to be created or replaced under `tickets/<id>/claims/`
- a `claim-acquired` event to be appended under `tickets/<id>/events/`
- the command to fail if no actor id can be resolved or the ticket does not exist

Use it:
- as soon as you decide a specific ticket is the one you are going to investigate or work on, even if the next step is read-only
- with explicit non-implementation intents such as `investigate` or `review` when you want the claim to reflect analysis or review work instead of coding
- leave `--actor` empty in normal Codex runs so the default actor name stays attached to the claim; only set it when you deliberately need a custom actor naming scheme for parallel processes or handoffs

Current defaults:
- path `.`
- actor id from `--actor`, `WORKBOARD_ACTOR_ID`, or in Codex `CODEX_THREAD_ID` as `codex-<thread8>`
- actor type `agent`
- ttl minutes from `project.yaml`
- intent `implement` when none are provided

### Append a ticket event

Run `workboard event [path] <ticket-id> [--actor <actor-id>] [--type <agent|human>] --kind <kind> --summary <text> [--payload <key=value>]...`.

Expect:
- one new canonical event file to be appended under `tickets/<id>/events/`
- required `--kind` and `--summary`
- actor id resolved from `--actor`, `WORKBOARD_ACTOR_ID`, or in Codex `CODEX_THREAD_ID` as `codex-<thread8>`
- optional `--type`, defaulting to `agent`
- repeatable `--payload` entries stored as literal string values
- duplicate payload keys to fail without writing an event
- the command to fail if no actor id can be resolved or the ticket does not exist
- prefer leaving `--actor` unset when the ticket is already using the default claim actor so events stay attributed to the same per-thread actor id

### Release a ticket claim

Run `workboard release [path] <ticket-id> [--actor <actor-id>]`.

Expect:
- the actor's active claim to be marked `released`
- a `claim-released` event to be appended under `tickets/<id>/events/`
- the command to fail if no actor id can be resolved or the actor has no active claim on the ticket
- if the claim used the default actor id, omit `--actor` here too so release resolves the same actor automatically

### Renew a ticket claim

Run `workboard renew [path] <ticket-id> [--actor <actor-id>] [--ttl-minutes <minutes>]`.

Expect:
- the actor's existing active claim file to keep the same `claim_id`, `acquired_at`, `actor_type`, and `intent`
- only `expires_at` to change, and never to move earlier than the current value
- a `claim-renewed` event to be appended under `tickets/<id>/events/`
- the command to fail if no actor id can be resolved, the actor has no active claim, the claim is expired, or an implementation claim is no longer the winning one

Current defaults:
- path `.`
- actor id from `--actor`, `WORKBOARD_ACTOR_ID`, or in Codex `CODEX_THREAD_ID` as `codex-<thread8>`
- ttl minutes from `project.yaml`
- leave `--actor` unset for routine renewals when the claim was created with the default per-thread actor id; use an explicit actor only for intentionally custom naming schemes

### Rebuild discovery indexes

Run `workboard index [path]`.

Expect:
- regeneration of `indexes/tickets_by_status.json`
- regeneration of `indexes/open_claims.json`
- regeneration of `indexes/agent_picklist.json`
- regeneration of `queues/ready.txt`, `queues/blocked.txt`, and `queues/in_progress.txt`
- expired claims to be treated as inactive in derived discovery views without mutating canonical files

### Diagnose board health

Run `workboard doctor [path]`.

Expect:
- read-only diagnosis of canonical and derived board health
- `doctor ok` when no findings are present
- non-zero exit code when findings are present
- suggestions such as `workboard validate <path>` or `workboard index <path>` when repairs are needed

### Reconcile claims and derived state

Run `workboard reconcile [path]`.

Expect:
- canonical validation to run first and block mutations on validation failures
- expired active claims to be normalized to `expired`
- losing active implementation claims to be normalized to `superseded` as a file-wide claim status when the claim includes `implement` (including mixed-intent claims such as `implement` plus `review`)
- all discovery indexes and queues to be rewritten when claims changed or derived files are stale/missing
- `board already reconciled at <path>` when claim and derived state are already current
- changed-run summaries including `claims normalized: <n>` and `derived files rewritten: 6`
- no automatic `ticket.md` status changes

### Show one ticket

Run `workboard show [path] <ticket-id>`.

Expect:
- a compact summary for one ticket from canonical files
- dependency status and derived readiness
- parent and child relationships
- active claim visibility, including winning and contested implementation claims
- linked `ticket.md`, `spec.md`, `plan.md`, and `result.md` paths
- recent events without requiring existing index files

Use this unclaimed only for quick routing. If you already know this is the ticket you are settling into, claim it first and then inspect it.

### Install the bundled Workboard skill

Run `workboard skill`.

Expect:
- detection of supported personal agent homes at `~/.agents`, `~/.codex`, and `~/.claude`
- installation of the bundled `using-workboard` files into each missing `<home>/skills/using-workboard` target
- a prompt for each existing target directory:
  - `yes` overwrites only the current target
  - `no` skips only the current target
  - `all` overwrites the current target and every remaining existing target in the same run
- non-interactive stdin to fail clearly when an overwrite decision is required

Treat these as expected non-zero outcomes, not surprises:
- every detected target is skipped
- none of the supported agent homes exist on the current machine

### Update ticket documents manually

1. Read `ticket.md` first.
2. Keep `dependencies` accurate in `ticket.md` frontmatter instead of tracking blockers only in narrative text.
3. Treat the child ticket's `parent` field as canonical; if you edit parent-child relationships manually, keep the parent's `children` list synchronized as a sorted mirror.
4. If you edit `dependencies` manually, keep them unique, lexically sorted, and limited to existing ticket IDs.
5. Keep `spec`, `plan`, and `result` references relative to the ticket directory.
6. Keep each linked markdown file's `ticket_id` aligned with the ticket.
7. Update `updated_at` when you materially change ticket state or summary content.
8. Prefer a new event file when you need an audit trail for shared activity.

### Validate before handoff

Run `workboard validate [path]`.

Treat validation failures as protocol issues that need explanation or repair, not as cosmetic lint.
Expect validation to catch missing dependency tickets, dependency cycles, missing parent tickets, parent cycles, and parent-child mirror drift in addition to markdown and YAML problems.
