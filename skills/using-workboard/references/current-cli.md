# Current CLI

This repository's current CLI surface is limited to `init`, `new`, and `validate`. Verify a newer binary before using other verbs.

## Commands

- `workboard init [path]`
  - Default path is `.`.
  - Creates the board scaffold at the board root or redirected board from `.workboard`.
  - Refuses to overwrite existing canonical files.
- `workboard new [path] <title> [--priority <priority>]`
  - Default path is `.`.
  - Default priority is `P2`.
  - Reads allowed priorities from `project.yaml` and fails on unknown values.
  - Allocates the next ticket ID from existing `tickets/T-####` directories.
- `workboard validate [path]`
  - Default path is `.`.
  - Validates canonical files without mutating them.
  - Prints `validation ok` on success.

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
