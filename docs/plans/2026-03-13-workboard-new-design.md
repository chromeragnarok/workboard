# workboard new Design

## Goal

Add a `workboard new` command that creates a canonical ticket scaffold with an automatically assigned ticket ID and a small, solo-developer-friendly CLI surface.

## Command Shape

The first version of the command uses a positional title plus one optional metadata flag:

```bash
workboard new [path] "Ticket title" [--priority P1]
```

This keeps ticket creation fast for the common case while leaving room to add more flags later without redesigning the ticket format.

## Behavior

- Resolve the board root from the optional `[path]` argument, defaulting to the current directory.
- Scan `tickets/` for directories matching the `T-####` convention and choose the next available numeric ID.
- Create `tickets/<id>/ticket.md`, `spec.md`, `plan.md`, and `result.md`.
- Create empty `tickets/<id>/claims/` and `tickets/<id>/events/` directories.
- Populate `ticket.md` with:
  - `id`: the generated ticket ID
  - `title`: the provided title
  - `status`: `backlog`
  - `priority`: `P2` unless overridden with `--priority`
  - `created_at` and `updated_at`: current UTC time in RFC3339 format
  - `requester`: a stable placeholder value for now
- Populate `spec.md`, `plan.md`, and `result.md` with the generated ticket ID and title-derived document titles.

## Data and Protocol Constraints

- The command writes only canonical ticket files plus the ticket-local `claims/` and `events/` directories.
- Paths are built with `filepath` helpers so behavior stays cross-platform.
- Writes use the existing atomic file writer to keep filesystem behavior boring and predictable.
- Automatic ID assignment is deterministic from the current on-disk state and does not depend on indexes or watchers.

## Error Handling

- Fail if the board path cannot be resolved.
- Fail if the board does not contain a readable `tickets/` directory.
- Fail if a target ticket directory already exists.
- Fail if the requested priority is empty or invalid.
- Report the created ticket ID and absolute ticket path on success.

## Testing

- Add app-level tests that prove:
  - a fresh board can create its first ticket
  - IDs increment from existing ticket directories
  - default and explicit priorities are written correctly
  - validation accepts the newly created ticket scaffold
  - invalid command usage returns a usage error

## Documentation

Update `README.md` so the current-status section and quick-start examples include `workboard new`, its automatic ID behavior, and the `--priority` flag.
