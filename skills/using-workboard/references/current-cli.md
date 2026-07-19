# Current CLI

This repository's current CLI surface is `help`, `version`, `doctor`, `index`, `init`, `list`, `new`, `reconcile`, `edit`, `claim`, `event`, `renew`, `release`, `show`, `skill`, and `validate`.

## Contents

- [Claim-First Workflow](#claim-first-workflow)
- [Commands](#commands)
- [Dependency Tracking](#dependency-tracking)
- [Parent-Child Tracking](#parent-child-tracking)
- [Path Resolution](#path-resolution)
- [Discovery Views](#discovery-views)
- [Unix-style composition and search boundaries](#unix-style-composition-and-search-boundaries)
- [Validation Coverage](#validation-coverage)

## Claim-First Workflow

- Broad board discovery can stay unclaimed while you use `workboard list`, scan queues or indexes, or compare candidate tickets.
- Once you choose one ticket for non-trivial attention, claim it before deeper ticket reads, `workboard show`, document inspection, claim or event inspection, investigation, analysis, planning, or review.
- When that claim is for read-only or non-implementation work, pass explicit `--intent` values such as `investigate` or `review`; omitting intent still records `implement`.
- In normal Codex use, leave `--actor` unset so `claim`, `event`, `renew`, and `release` reuse the default per-thread actor id. Only pass an explicit actor when you intentionally maintain your own parallel-process naming scheme.

## Commands

- `workboard help`
  - Takes no positional arguments.
  - Prints the current binary version above the top-level usage line and available command list.
  - Returns exit code `0`.
- `workboard version`
  - Takes no positional arguments.
  - `workboard --version` is a top-level alias for the same output.
  - Prints one `workboard <version>` line.
  - Uses an injected build version when present.
  - Otherwise falls back to the build-time `vcs.revision` embedded in Go build info, shortened to 12 characters.
  - Falls back to `workboard dev` only when neither source is available.
  - Returns exit code `0`.
- `workboard doctor [path]`
  - Default path is `.`.
  - Resolves `.workboard` redirects the same way as the other commands.
  - Stays read-only: it does not mutate canonical files, claims, events, indexes, or queues.
  - Prints `doctor ok` when the board is healthy.
  - Returns exit code `1` when findings are present and exit code `2` for invalid usage.
  - Reports canonical validation failures, contested active implementation claims, expired active claims, and missing or stale derived files.
  - Suggests next commands such as `workboard validate <path>` and `workboard index <path>`.
- `workboard index [path]`
  - Default path is `.`.
  - Rebuilds derived discovery files from canonical tickets, claims, and events.
  - Writes:
    - `indexes/tickets_by_status.json`
    - `indexes/open_claims.json`
    - `indexes/agent_picklist.json`
    - `queues/ready.txt`
    - `queues/blocked.txt`
    - `queues/in_progress.txt`
  - Treats expired claims as inactive in derived views without mutating canonical claim files.
- `workboard reconcile [path]`
  - Default path is `.`.
  - Resolves `.workboard` redirects the same way as the other commands.
  - Validates canonical files first and fails before writing when validation problems are present.
  - Normalizes claim state:
    - expired `active` claims become `expired`
    - losing active implementation claims become `superseded` as a file-wide claim status when the claim includes `implement` (including mixed-intent claims such as `implement` plus `review`)
  - Rewrites:
    - `indexes/tickets_by_status.json`
    - `indexes/open_claims.json`
    - `indexes/agent_picklist.json`
    - `queues/ready.txt`
    - `queues/blocked.txt`
    - `queues/in_progress.txt`
    when claim changes are applied or derived files are stale or missing.
  - Does not automatically edit `ticket.md` status.
  - Prints `board already reconciled at <abs-root>` when no claim or derived repair is needed.
  - Prints changed-run summaries:
    - `reconciled board at <abs-root>`
    - `claims normalized: <n>`
    - `derived files rewritten: 6`
- `workboard init [path]`
  - Default path is `.`.
  - Creates the board scaffold at the board root or redirected board from `.workboard`.
  - Refuses to overwrite existing canonical files.
- `workboard list [path] [--status <status>] [--priority <priority>] [--unclaimed] [--depends-on <ticket-id>] [--descendant-of <ticket-id>] [--format <table|json|paths|paths0>]`
  - Defaults path to `.` and format to `table`.
  - Reads canonical ticket, claim, and event files directly; it neither requires nor rewrites derived indexes.
  - Combines different filters with logical AND.
  - Validates status and priority values against `project.yaml`.
  - `--depends-on` matches a direct dependency and fails when the referenced ticket is missing.
  - `--descendant-of` matches transitive descendants, excludes the ancestor itself, and fails when the ancestor is missing.
  - `--unclaimed` excludes tickets with an active, unexpired winning implementation claim. Expired and non-implementation claims do not exclude a ticket.
  - Sorts by configured priority order and then lexical ticket ID.
  - `table` prints `ID`, `STATUS`, `PRIORITY`, `READY`, `CLAIM`, and `TITLE`.
  - `json` prints a stable `tickets` object without a generation timestamp.
  - `paths` prints one absolute ticket-directory path per line.
  - `paths0` prints absolute ticket-directory paths separated and terminated by NUL bytes.
  - Returns success with format-specific empty output when no tickets match.
- `workboard new [path] <title> [--priority <priority>] [--parent <ticket-id>] [--depends-on <ticket-id>]...`
  - Default path is `.`.
  - Default priority is `P2`.
  - Reads allowed priorities from `project.yaml` and fails on unknown values.
  - Allocates the next ticket ID from existing `tickets/T-####` directories.
  - If `--parent` is set, the referenced ticket must already exist.
  - Stores the relationship canonically on the child ticket's `parent` field and synchronizes the parent's `children` mirror.
  - Fails if the resulting parent graph would contain a cycle.
  - Each dependency ticket must already exist.
  - Duplicate dependency IDs are normalized away and stored in lexical order.
  - Fails if the resulting dependency graph would contain a cycle.
- `workboard edit [path] <ticket-id> [--depends-on <ticket-id>...] [--parent <ticket-id> | --clear-parent]`
  - Default path is `.`.
  - Replaces the ticket's `dependencies` list when `--depends-on` is provided.
  - Sets the ticket's canonical `parent` field when `--parent` is provided.
  - Clears the ticket's canonical `parent` field when `--clear-parent` is provided.
  - Synchronizes the old and new parent tickets' `children` mirrors when a relationship changes.
  - Refreshes `updated_at`.
  - Fails if the target ticket is missing, any referenced ticket is missing, both parent flags are provided, or the resulting dependency or parent graph would contain a cycle.
- `workboard claim [path] <ticket-id> [--actor <actor-id>] [--type <agent|human>] [--ttl-minutes <minutes>] [--intent <value>]...`
  - Default path is `.`.
  - Actor id resolves from `--actor`, `WORKBOARD_ACTOR_ID`, or in Codex `CODEX_THREAD_ID` as `codex-<thread8>`.
  - Prefer omitting `--actor` in normal Codex runs so the claim uses the default per-thread actor id; set it only when you intentionally need custom parallel-process naming.
  - Defaults `--type` to `agent`.
  - Defaults `--ttl-minutes` from `project.yaml`.
  - Defaults `--intent` to `implement` when none are provided.
  - Recommended as soon as a specific ticket becomes the focus, even when the immediate work is investigation or other read-only analysis.
  - Fails when no actor id can be resolved.
  - Writes or replaces the actor claim file and appends a `claim-acquired` event.
- `workboard event [path] <ticket-id> [--actor <actor-id>] [--type <agent|human>] --kind <kind> --summary <text> [--payload <key=value>]...`
  - Default path is `.`.
  - Actor id resolves from `--actor`, `WORKBOARD_ACTOR_ID`, or in Codex `CODEX_THREAD_ID` as `codex-<thread8>`.
  - Prefer omitting `--actor` when the ticket is already using the default claim actor so follow-up events stay on the same per-thread actor id.
  - `--kind` and `--summary` are required.
  - Defaults `--type` to `agent`.
  - `--payload` is repeatable and values are stored as literal strings after the first `=`.
  - Fails when no actor id can be resolved.
  - Fails if the target ticket does not exist.
  - Rejects duplicate payload keys without writing any event file.
  - Appends one canonical event file under `tickets/<id>/events/`.
  - Does not mutate ticket markdown, claims, or derived indexes.
  - Prints `recorded event on <ticket-id> for <actor-id>` on success.
- `workboard renew [path] <ticket-id> [--actor <actor-id>] [--ttl-minutes <minutes>]`
  - Default path is `.`.
  - Actor id resolves from `--actor`, `WORKBOARD_ACTOR_ID`, or in Codex `CODEX_THREAD_ID` as `codex-<thread8>`.
  - Prefer omitting `--actor` for routine renewals of default-actor claims; set it only when you intentionally claimed under a custom actor name.
  - Defaults `--ttl-minutes` from `project.yaml`.
  - Keeps `claim_id`, `acquired_at`, `actor_type`, and `intent` unchanged.
  - Updates only `expires_at`, never shortening a live claim.
  - Appends a `claim-renewed` event.
  - Fails when no actor id can be resolved.
  - Fails when the actor has no active claim, the claim is expired, or an implementation claim is no longer winning.
- `workboard release [path] <ticket-id> [--actor <actor-id>]`
  - Default path is `.`.
  - Actor id resolves from `--actor`, `WORKBOARD_ACTOR_ID`, or in Codex `CODEX_THREAD_ID` as `codex-<thread8>`.
  - Prefer omitting `--actor` for default-actor claims so release resolves the same per-thread actor id automatically.
  - Fails when no actor id can be resolved.
  - Marks the actor's active claim as released.
  - Appends a `claim-released` event.
- `workboard show [path] <ticket-id>`
  - Default path is `.`.
  - Reads canonical ticket, claim, and event files directly and does not require prebuilt indexes.
  - Recommended after claiming when it is part of ticket-specific investigation rather than broad board triage.
  - Prints a compact summary with dependency status, parent and child relationships, derived readiness, winning or contested implementation claim state, linked document paths, and recent events.
- `workboard skill`
  - Takes no positional arguments.
  - Detects supported personal agent homes at `~/.agents`, `~/.codex`, and `~/.claude`.
  - Installs the bundled `using-workboard` skill into each missing `<home>/skills/using-workboard` target.
  - Prompts before overwriting each existing target directory:
    - `yes` overwrites only the current target
    - `no` skips only the current target
    - `all` overwrites the current and remaining existing targets in the same run
  - Fails when every detected target is skipped, when prompting is required but stdin is non-interactive, or when none of the supported homes exist.
- `workboard validate [path]`
  - Default path is `.`.
  - Validates canonical files without mutating them.
  - Prints `validation ok` on success.

## Dependency Tracking

- Dependencies are tracked in `ticket.md` frontmatter, not just in linked prose docs.
- `workboard new` and `workboard edit` normalize duplicate dependency IDs into lexical order.
- Dependency targets must already exist.
- `workboard new`, `workboard edit`, and `workboard validate` reject dependency cycles.

## Parent-Child Tracking

- Parent-child relationships are tracked in `ticket.md` frontmatter too.
- The child ticket's `parent` field is canonical.
- The parent ticket's `children` list is a synchronized mirror for inspection and `workboard show`.
- Parent targets must already exist.
- `workboard new`, `workboard edit`, and `workboard validate` reject parent cycles.
- `workboard validate` reports drift when stored `children` values do not match the child tickets that point at that parent.

## Path Resolution

- The CLI resolves the provided path to an absolute path first.
- If `<path>/.workboard` exists, the file must contain exactly one non-empty path.
- Absolute `.workboard` targets are used as-is.
- Relative `.workboard` targets are resolved from the directory containing `.workboard`.
- When working inside an application repository that points to a shared board, use the project root path and let the CLI resolve the redirect. `workboard list` follows the same redirect behavior.

## Discovery Views

- `workboard list` is the canonical-state discovery interface for status, priority, active implementation-claim state, direct dependencies, and transitive parentage. It remains correct without any files under `indexes/` or `queues/`.
- `tickets_by_status.json` groups projected tickets by authored status while retaining derived fields such as readiness, blocked reasons, active claims, winning claim, contested state, and last activity time.
- `open_claims.json` includes only active, unexpired claims and marks the winning implementation claim plus contested tickets.
- `agent_picklist.json` currently exposes `ready_unclaimed` and `blocked_needing_human` arrays for lightweight agent routing.
- `ready.txt` contains one ready unclaimed ticket ID per line.
- `blocked.txt` contains `T-####<tab><reason>` lines for actionable tickets blocked by dependencies or similar conditions.
- `in_progress.txt` contains `T-####<tab><actor-id>` lines for tickets with an active winning implementation claim.

## Unix-style composition and search boundaries

- Use Workboard for protocol-aware selection and generic text tools such as `rg`, `ack`, or equivalents for content matching.
- Search an entire board directly with `rg -n -i "authentication" tickets/` when no Workboard filter is needed.
- Compose a filtered ticket set with `workboard list . --status ready --unclaimed --format paths0 | xargs -0 rg -n -i "authentication"`.
- Prefer `paths0` over `paths` for machine composition when paths can contain whitespace.
- Workboard must not require an external search executable; the CLI only emits paths or structured data for callers to compose.
- A future semantic or hybrid `search` command is only justified for capabilities ordinary text tools do not provide.
- Any future embeddings or vector index must remain optional, derived, disposable, and non-canonical, with lexical and protocol-aware discovery still usable without it.

## Validation Coverage

- strict YAML parsing for `project.yaml`, agents, claims, and events
- strict frontmatter parsing for ticket markdown documents
- duplicate agent IDs and ticket IDs
- ticket status and priority membership against `project.yaml`
- dependency target existence and dependency cycle detection
- parent target existence, parent cycle detection, and child-mirror drift detection
- `spec`, `plan`, and `result` path sanity
- matching `ticket_id` values in linked markdown docs
- UTC timestamp parsing for tickets, claims, and events
