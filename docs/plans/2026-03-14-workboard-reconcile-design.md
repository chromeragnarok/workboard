# workboard reconcile command Design

## Goal

Add a read-write `workboard reconcile` command that normalizes canonical claim state and regenerates derived discovery files without automatically editing ticket status.

## Recommended Approach

Implement `reconcile` as a narrow repair command:

```bash
workboard reconcile [path]
```

Why this approach:
- closes the gap between `doctor` diagnostics and `index` regeneration without introducing hidden ticket workflow rules
- keeps canonical repair limited to claims, where the repository already has deterministic winner and expiry semantics
- reuses the current projection logic so `reconcile`, `doctor`, `index`, and `show` stay aligned

Not chosen:
- a read-only `reconcile`, because it would overlap too heavily with `doctor` plus `index`
- automatic `ticket.md` status transitions, because the repository does not yet model enough explicit policy to make those edits unsurprising
- a larger shared-package refactor first, because shipping the command matters more than perfect internal shape on the first slice

## Command Scope

- `workboard reconcile` is a real top-level command.
- Command shape: `workboard reconcile [path]`
- `path` defaults to `.`
- resolve the board root using the same path and `.workboard` redirect rules as the existing commands
- validate canonical files first and stop before any writes if validation fails
- repair only canonical claim files plus derived indexes and queues
- do not edit `ticket.md` status, delete claims, or delete events
- exit codes:
  - `0` when reconciliation succeeds, including no-op runs
  - `1` when canonical validation fails or another runtime error occurs
  - `2` for invalid CLI usage

## Reconciliation Rules

Run in four phases:

1. Load and validate canonical state.
2. Reconcile canonical claims.
3. Re-project the board and rewrite derived files.
4. Print a short human-readable summary.

Claim repair rules:
- expired claims with `status: active` become `status: expired`
- losing active implementation claims become `status: superseded`
- winning implementation claims remain `active`
- non-implementation claims remain `active` unless they are expired
- already non-active claims remain unchanged

These terminal statuses are intentional:
- `released` stays reserved for explicit user action through `workboard release`
- `expired` records a lease timeout
- `superseded` records deterministic reconciler conflict resolution

## Output

No-op run:

```text
board already reconciled at /abs/path/to/board
```

Run with changes:

```text
reconciled board at /abs/path/to/board
claims normalized: 2
derived files rewritten: 6
```

The first version should stay concise and deterministic rather than printing per-file diffs.

## Implementation Shape

- extend the CLI parser and app dispatcher with a narrow `reconcile` command
- reuse `validate.Root` for the fail-fast canonical validation gate
- reuse the current claim winner logic based on earliest unexpired implementation claim, tie-breaking by lexical `actor_id`
- add a small app-layer reconciliation helper that:
  - scans ticket claim files
  - determines the winning implementation claim per ticket
  - rewrites only claim files whose status must change
- after claim repair, rebuild the projection fresh and reuse the existing derived writers from `index`
- keep reconciliation behavior in the app layer for now instead of introducing a new package solely for one command

## Testing

Add tests that prove:

- `reconcile` parses with default and explicit paths and appears in help output
- a healthy indexed board returns exit code `0` and prints the no-op message
- canonical validation failures stop reconciliation before any claim or derived-file mutation
- expired active claims are rewritten to `expired` and disappear from open-claim discovery views
- contested implementation claims are resolved by keeping the winner active and rewriting losers to `superseded`
- `.workboard` redirects work for `reconcile`

## Documentation

Update:

- `README.md`
- `skills/using-workboard/SKILL.md`
- `skills/using-workboard/references/current-cli.md`

so the shipped CLI surface documents `reconcile`, its read-write scope, the new terminal claim statuses, and the fact that automatic ticket status transitions remain out of scope for this version.
