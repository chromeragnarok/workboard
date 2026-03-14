# Current CLI

This repository's current CLI surface is `init`, `new`, `edit`, `skill`, and `validate`. Verify a newer binary before using other verbs.

## Commands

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
- `workboard skill`
  - Takes no positional arguments.
  - Detects supported personal agent homes at `~/.agents`, `~/.codex`, and `~/.claude`.
  - Installs the bundled `using-workboard` skill into each missing `<home>/skills/using-workboard` target.
  - Leaves existing installs untouched and reports them.
  - Fails when every detected target already has the skill or when none of the supported homes exist.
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
- `claim`
- `release`
- `event`
- `index`
- `doctor`
- `reconcile`
