# Current CLI

This repository's current CLI surface is `help`, `init`, `new`, `edit`, `claim`, `renew`, `release`, `skill`, and `validate`. Verify a newer binary before using other verbs.

## Commands

- `workboard help`
  - Takes no positional arguments.
  - Prints the top-level usage line plus the available command list.
  - Returns exit code `0`.
- `workboard init [path]`
  - Default path is `.`.
  - Creates the board scaffold at the board root or redirected board from `.workboard`.
  - Refuses to overwrite existing canonical files.
- `workboard new [path] <title> [--priority <priority>] [--depends-on <ticket-id>]...`
  - Default path is `.`.
  - Default priority is `P2`.
  - Reads allowed priorities from `project.yaml` and fails on unknown values.
  - Allocates the next ticket ID from existing `tickets/T-####` directories.
  - Each dependency ticket must already exist.
  - Duplicate dependency IDs are normalized away and stored in lexical order.
  - Fails if the resulting dependency graph would contain a cycle.
- `workboard edit [path] <ticket-id> --depends-on <ticket-id>...`
  - Default path is `.`.
  - Replaces the ticket's `dependencies` list with the provided values.
  - Refreshes `updated_at`.
  - Fails if the target ticket is missing, any dependency ticket is missing, or the resulting dependency graph would contain a cycle.
- `workboard claim [path] <ticket-id> --actor <actor-id> [--type <agent|human>] [--ttl-minutes <minutes>] [--intent <value>]...`
  - Default path is `.`.
  - `--actor` is required.
  - Defaults `--type` to `agent`.
  - Defaults `--ttl-minutes` from `project.yaml`.
  - Defaults `--intent` to `implement` when none are provided.
  - Writes or replaces the actor claim file and appends a `claim-acquired` event.
- `workboard renew [path] <ticket-id> --actor <actor-id> [--ttl-minutes <minutes>]`
  - Default path is `.`.
  - `--actor` is required.
  - Defaults `--ttl-minutes` from `project.yaml`.
  - Keeps `claim_id`, `acquired_at`, `actor_type`, and `intent` unchanged.
  - Updates only `expires_at`, never shortening a live claim.
  - Appends a `claim-renewed` event.
  - Fails when the actor has no active claim, the claim is expired, or an implementation claim is no longer winning.
- `workboard release [path] <ticket-id> --actor <actor-id>`
  - Default path is `.`.
  - `--actor` is required.
  - Marks the actor's active claim as released.
  - Appends a `claim-released` event.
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

## Path Resolution

- The CLI resolves the provided path to an absolute path first.
- If `<path>/.workboard` exists, the file must contain exactly one non-empty path.
- Absolute `.workboard` targets are used as-is.
- Relative `.workboard` targets are resolved from the directory containing `.workboard`.
- When working inside an application repository that points to a shared board, use the project root path and let the CLI resolve the redirect.

## Validation Coverage

- strict YAML parsing for `project.yaml`, agents, claims, and events
- strict frontmatter parsing for ticket markdown documents
- duplicate agent IDs and ticket IDs
- ticket status and priority membership against `project.yaml`
- dependency target existence and dependency cycle detection
- `spec`, `plan`, and `result` path sanity
- matching `ticket_id` values in linked markdown docs
- UTC timestamp parsing for tickets, claims, and events

## Not Implemented Here Today

- `show`
- `event`
- `index`
- `doctor`
- `reconcile`
