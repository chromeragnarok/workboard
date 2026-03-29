# workboard parent-child relationships Design

## Goal

Make parent-child ticket relationships explicit and reliable by treating the child ticket's `parent` field as canonical, while keeping the parent's `children` list synchronized as a read-optimized mirror.

## Command Shape

This feature extends ticket creation and editing:

```bash
workboard new [path] "Ticket title" [--priority P1] [--parent T-0001] [--depends-on T-0002 ...]
workboard edit [path] T-0003 [--parent T-0001 | --clear-parent] [--depends-on T-0002 ...]
```

Rules:

- `--parent` sets or replaces the parent ticket for the target child.
- `--clear-parent` removes the current parent relationship from the child.
- `workboard edit` must support parent-only edits without requiring dependency flags.
- `--parent` and `--clear-parent` are mutually exclusive.

## Behavior

- The child ticket owns the relationship through `ticket.md` frontmatter `parent`.
- The parent ticket keeps a synchronized `children` list for quick inspection and CLI display.
- `workboard new --parent` writes the new child ticket with its `parent` field set and updates the parent ticket's `children` list in the same operation.
- `workboard edit --parent` reparents the child by:
  - removing the child from the old parent's `children` list when needed
  - setting the child's `parent` field
  - adding the child to the new parent's `children` list
- `workboard edit --clear-parent` removes the child's `parent` field and removes the child from the former parent's `children` list.
- Parent-child relationships remain distinct from `dependencies`; setting a parent does not automatically add blockers.
- `workboard show` should surface `parent` and `children` alongside dependency information.

## Data and Protocol Constraints

- Canonical parent-child intent lives on the child ticket in `tickets/*/ticket.md` frontmatter `parent`.
- The parent's `children` field is a synchronized mirror, not an independent source of truth.
- All writes should continue using the existing markdown parser/renderer path so frontmatter stays consistent and recoverable.
- Multi-ticket updates should remain explicit and deterministic; no silent protocol shortcuts.
- Stored `children` lists should be normalized by trimming, de-duplicating, and lexical sorting.

## Validation and Recovery

- A non-null `parent` must reference an existing ticket.
- A ticket cannot parent itself.
- Walking parent links must not form a cycle.
- Validation should compare each ticket's stored `children` list against the mirror inferred from all child `parent` fields and report drift clearly.
- CLI writes should keep both sides synchronized immediately.
- `reconcile` should not silently invent or rewrite canonical parent links; any repair behavior must stay explicit to the operator.

## Error Handling

- `new` and `edit` fail if a referenced parent ticket does not exist.
- `edit` fails if the target ticket does not exist.
- `edit` fails if both `--parent` and `--clear-parent` are provided.
- `new` and `edit` fail on self-parenting or any parent-cycle introduction.
- Failed commands must leave all canonical files unchanged.
- Error messages should mention the ticket IDs involved so repairs are straightforward.

## Testing

- Add CLI parser tests covering `--parent`, `--clear-parent`, and mixed dependency/parent edits.
- Add app-level tests proving:
  - `new --parent` writes the child `parent` and updates the parent `children`
  - `edit --parent` reparents cleanly
  - `edit --clear-parent` removes the relationship cleanly
  - missing parent tickets are rejected
  - self-parent and parent cycles are rejected
  - failed writes do not mutate canonical files
- Add validation coverage for:
  - missing parent tickets
  - parent cycles
  - `children` mirror drift
- Add `show` coverage so parent and child data remain visible in normal CLI workflows.

## Documentation

Update `README.md` and the bundled `skills/using-workboard/` references so they describe the new `--parent` and `--clear-parent` workflows, the child-canonical relationship model, and the validation expectations around parent/child drift.
