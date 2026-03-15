# workboard doctor command Design

## Goal

Add a read-only `workboard doctor` command that inspects canonical and derived board state, reports operational health findings, and suggests concrete follow-up commands without mutating any files.

## Recommended Approach

Implement `doctor` as a board-health report:

```bash
workboard doctor [path]
```

Why this approach:
- matches the repository contract that `doctor` detects broken invariants and reports repair guidance
- stays safely read-only while still being action-oriented through suggested next commands
- complements `validate` instead of duplicating it by covering derived-state drift and claim-health problems

Not chosen:
- a thin wrapper around `validate`, because it would add very little value beyond existing canonical-file checks
- automatic repairs inside `doctor`, because v1 should preserve a sharp boundary between diagnosis and mutation

## Command Scope

- `workboard doctor` is a real top-level command.
- Command shape: `workboard doctor [path]`
- `path` defaults to `.`
- resolve the board root using the same path and `.workboard` redirect rules as the existing commands
- remain read-only: do not mutate canonical files, claims, events, indexes, or queues
- inspect both canonical and derived state
- print a human-readable health report
- print concrete suggested next commands or manual follow-ups when findings are present
- exit codes:
  - `0` when no findings are present
  - `1` when findings are present
  - `2` for invalid CLI usage

## Findings And Output

- output is human-readable text, not JSON, in the first version
- each finding includes:
  - severity: `error` or `warning`
  - scope: board-wide or one `T-####` ticket
  - short message
  - suggested next action

First-slice finding categories:

- `protocol`
  - canonical parse or schema problems already detectable through the current validation path
  - suggested action: run `workboard validate <path>` or inspect the named canonical file directly

- `claim health`
  - contested active implementation claims
  - expired claims still marked `active`
  - suggested action: inspect `tickets/<id>/claims/` and, when appropriate, renew or reclaim the ticket explicitly

- `derived state`
  - missing `indexes/*.json` or `queues/*.txt`
  - stale derived files whose on-disk contents differ from the current regenerated projection
  - suggested action: run `workboard index <path>`

Output shape:

- healthy board: `doctor ok`
- board with findings:
  - header line like `doctor found N issue(s)`
  - one line per finding
  - a short `Suggested next steps:` section with deduplicated follow-up commands

## Severity Rules

- `error`
  - canonical validation failures
  - contested active implementation claims

- `warning`
  - expired claims still marked `active`
  - missing derived files
  - stale derived files

## Implementation Shape

- reuse the current validation path for canonical findings rather than duplicating schema logic
- reuse the current ticket and claim discovery logic to reason about active claims, winning implementation claims, and contested tickets
- compute expected derived indexes and queues in memory and compare them against on-disk files
- keep `doctor`-specific reporting in the app layer with a small report type and formatter rather than pushing display concerns into validation or discovery packages

## Testing

Add tests that prove:

- a healthy board returns exit code `0` and prints `doctor ok`
- canonical validation problems surface as `doctor` findings and return exit code `1`
- expired active claims are reported without mutating claim files
- contested implementation claims are reported
- missing derived files are reported
- stale derived files are reported by diffing against regenerated content
- `.workboard` redirects work for `doctor`

## Documentation

Update:

- `README.md`
- `skills/using-workboard/SKILL.md`
- `skills/using-workboard/references/current-cli.md`

so the shipped CLI surface and troubleshooting guidance include `workboard doctor`, its read-only behavior, and the kinds of next-step commands it suggests.
