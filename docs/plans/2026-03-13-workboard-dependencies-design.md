# workboard dependencies Design

## Goal

Add ticket dependency support so a ticket can explicitly depend on the completion of other tickets, with safe cycle detection and clear CLI workflows for both ticket creation and later edits.

## Command Shape

This feature adds dependency support in two places:

```bash
workboard new [path] "Ticket title" [--priority P1] [--depends-on T-0001 --depends-on T-0002]
workboard edit [path] T-0003 [--depends-on T-0001 --depends-on T-0002]
```

The `--depends-on` flag is repeatable. `workboard edit` is introduced now with dependency editing only, but its command shape should leave room for future ticket attribute updates.

## Behavior

- `workboard new` accepts zero or more dependency ticket IDs.
- Every dependency named during `new` must already exist on disk. Missing tickets cause the command to fail without creating a new ticket.
- `workboard edit` loads an existing ticket and replaces its full dependency list with the provided `--depends-on` values.
- Dependencies are stored only in `ticket.md` frontmatter `dependencies`.
- Stored dependency lists are normalized by trimming, de-duplicating, and lexical sorting so repeated runs are deterministic.
- `workboard edit` updates `updated_at` when the dependency list changes.

## Data and Protocol Constraints

- Canonical dependency state lives only in `tickets/*/ticket.md`.
- No reverse links are written into the depended-on ticket.
- All path handling continues to use `filepath` helpers.
- Manual ticket rewrites should use the existing parser/serializer path so frontmatter remains consistent and recoverable.
- Missing or malformed dependency references must be surfaced explicitly rather than repaired silently.

## Cycle Handling

- Self-dependency is invalid.
- The write path for both `new` and `edit` must construct a dependency graph from all existing tickets plus the proposed dependency list.
- If adding or replacing dependencies would create a cycle, the command fails and leaves canonical files unchanged.
- Validation should also detect cycles that already exist in canonical files so broken state is visible even if it was introduced manually.

## Error Handling

- `new` fails if any dependency ticket does not exist.
- `edit` fails if the target ticket does not exist.
- `edit` fails if any dependency ticket does not exist.
- Both commands fail on self-dependency or any dependency cycle.
- `edit` should fail on invalid usage when no supported edit flag is provided.
- Error messages should mention the ticket IDs involved so the conflict is easy to repair.

## Testing

- Add CLI parser tests for repeatable `--depends-on` handling on both `new` and `edit`.
- Add app-level tests proving:
  - `new` writes normalized dependencies
  - `new` rejects missing dependency tickets
  - `new` rejects cycles
  - `edit` replaces dependencies
  - `edit` updates `updated_at`
  - `edit` rejects missing dependency tickets
  - `edit` rejects cycles
- Add validation tests for cycle detection in existing ticket files.

## Documentation

Update `README.md` so the current CLI examples include dependency flags for `new`, the new `edit` command, and the rule that dependency targets must already exist and must not form cycles.
