# Protocol-Aware List Discovery Design

## Goal

Add a read-only `workboard list` command that selects tickets using Workboard's canonical protocol semantics and emits output designed for people, scripts, and composition with existing text-search tools.

Workboard will not implement generic text matching or invoke `rg`, `ack`, `grep`, `jq`, `fzf`, or `xargs`. Exact text search remains the responsibility of those tools. Workboard's responsibility is to identify the correct ticket set by parsing canonical files and applying readiness, claim, dependency, and hierarchy rules.

## Command surface

```text
workboard list [path] [--status <status>] [--priority <priority>] [--unclaimed] [--depends-on <ticket-id>] [--descendant-of <ticket-id>] [--format <table|json|paths|paths0>]
```

- `path` defaults to `.` and supports the existing `.workboard` redirect.
- Each value-taking filter may appear at most once. Duplicate flags are invalid usage.
- Different filters combine with logical AND.
- `--status` and `--priority` require values configured in `project.yaml`.
- `--depends-on` matches tickets with a direct canonical dependency on the given ticket.
- `--descendant-of` matches every transitive descendant of the given parent, excluding the ancestor itself.
- Dependency and ancestor targets must exist even when the valid query would otherwise return no rows.
- `--unclaimed` matches tickets without an active, unexpired winning implementation claim. Non-implementation claims do not exclude a ticket.
- Listing reads canonical files and current claim expiry directly. It neither requires nor rewrites derived indexes.

## Ordering

Results sort by project-configured priority order and then lexical ticket ID. All formats use the same order.

## Output formats

`table` is the default. It prints a header and one tabwriter-aligned row per result with these columns:

```text
ID  STATUS  PRIORITY  READY  CLAIM  TITLE
```

`CLAIM` is the winning implementation claimant's actor ID or `-`. `READY` is `yes` or `no` using the existing projected readiness rules.

`json` emits one object followed by a newline:

```json
{
  "tickets": [
    {
      "id": "T-0001",
      "title": "Add passwordless login",
      "status": "ready",
      "priority": "P1",
      "ready": true,
      "blocked_reasons": [],
      "dependencies": [],
      "parent": "",
      "children": [],
      "winning_claim_actor": "",
      "contested": false,
      "path": "/absolute/board/tickets/T-0001"
    }
  ]
}
```

Empty arrays are encoded as `[]`, not `null`. The payload intentionally omits a generation timestamp so equivalent canonical state yields stable output.

`paths` emits one absolute ticket-directory path per line. `paths0` emits the same paths separated and terminated by NUL bytes. Empty result sets emit zero bytes in both path formats. Ticket directories, rather than only `ticket.md`, are returned so recursive tools can inspect the ticket summary, specification, plan, result, claims, and events together.

## Architecture

The CLI parser owns syntax validation and stores list options on `cli.Command`. Application-level validation checks project statuses, priorities, and referenced tickets after resolving the board root.

`internal/app/list.go` owns filtering and rendering. It reuses the existing canonical `projectBoard` projection so readiness and winning-claim semantics remain identical to `show`, indexes, queues, and doctor. It does not read generated indexes.

The list renderer uses only Go's standard library. There are no new runtime dependencies and no external process execution.

## Error behavior

- Invalid syntax, duplicate flags, missing values, or an unknown format return usage status `2`.
- Unknown configured status/priority and missing dependency/ancestor targets return operational status `1` with a specific message.
- Invalid canonical board data returns status `1` through the existing projection errors.
- An empty valid result is successful and produces the format-specific empty representation.

## Documentation and bundled skill

The README and bundled `using-workboard` skill will document:

- `list` as the protocol-aware discovery operation;
- broad listing as unclaimed work, followed by claim-first behavior once a ticket is selected;
- canonical-state semantics and filter behavior;
- `paths`/`paths0` composition with `rg` or equivalent tools;
- the principle that generic text search belongs to established external tooling;
- the principle that Workboard should only introduce a future `search` operation for capabilities beyond ordinary text matching, such as semantic or hybrid retrieval;
- the requirement that any future vector index remain optional, derived, disposable, and non-canonical.

Required skill touchpoints are `skills/using-workboard/SKILL.md` and `skills/using-workboard/references/current-cli.md`. The embedded skill bundle picks up these files automatically.

## Testing

- Parser tests cover defaults, every flag, duplicate flags, missing values, invalid formats, and help text.
- Application tests cover deterministic ordering, AND filtering, direct dependencies, transitive descendants, expired and non-implementation claims, `.workboard` redirects, all output formats, empty results, and invalid filter values.
- Existing `go test ./...` remains the regression gate.

