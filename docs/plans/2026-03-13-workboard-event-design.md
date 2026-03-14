# workboard event command Design

## Goal

Add a narrow `workboard event` command that appends a canonical ticket event file for activity that is not already handled by specialized commands like `claim`, `renew`, and `release`.

## Recommended Approach

Implement `event` as a generic append-only writer:

```bash
workboard event [path] <ticket-id> --actor <actor-id> [--type <agent|human>] --kind <kind> --summary <text> [--payload <key=value>]...
```

Why this approach:
- matches the existing `Event` model and validator without schema changes
- fills the current CLI gap for append-only ticket activity
- preserves protocol simplicity by writing one event file and nothing else

Not chosen:
- constraining `--kind` to a built-in taxonomy, because the workflow is still young and the generic writer is easier to evolve safely
- parsing payload values as typed scalars or JSON/YAML, because literal strings keep the CLI and on-disk behavior predictable for the MVP

## CLI Contract

- `workboard event` is a real top-level command.
- Command shape: `workboard event [path] <ticket-id> --actor <actor-id> [--type <agent|human>] --kind <kind> --summary <text> [--payload <key=value>]...`
- `path` defaults to `.`
- `--type` defaults to `agent`
- `--payload` is repeatable
- each payload value is stored as the literal string after the first `=`
- `--actor`, `--kind`, and `--summary` are required
- missing tickets fail without writing anything
- success appends one canonical event file and prints a concise confirmation line

## Canonical Behavior

- Resolve the board root using the same path and `.workboard` redirect rules as the existing commands.
- Verify `tickets/<id>/ticket.md` exists before attempting any writes.
- Build one `Event` record with:
  - `version: 1`
  - a fresh opaque `event_id`
  - `ticket_id` from the CLI argument
  - `timestamp` set to the current UTC time
  - `actor.id` from `--actor`
  - `actor.type` from `--type`, defaulting to `agent`
  - `kind` and `summary` from the CLI flags
  - `payload` as a string-valued map built from repeated `--payload key=value`
- `--payload` requires the first `=` separator and a non-empty key. Values may be empty.
- Duplicate payload keys fail instead of silently overwriting earlier values.
- Append exactly one YAML file under `tickets/<id>/events/` using the existing filename pattern and collision handling.
- Do not mutate `ticket.md`, claims, or derived indexes.

## Error Handling

- Invalid CLI usage returns usage status:
  - missing `--actor`, `--kind`, or `--summary`
  - invalid `--type`
  - malformed `--payload` without `=` or with an empty key
- Domain failures return a non-zero app error without partial writes:
  - target ticket does not exist
  - board root cannot be resolved
  - duplicate payload keys were provided

## Testing

Add tests that prove:

- the parser accepts valid `event` invocations
- the parser rejects missing required flags, bad `--type`, and malformed payload entries
- the app writes one event with the expected actor, kind, summary, payload, and filename pattern
- `.workboard` redirects work for `event`
- missing tickets and duplicate payload keys fail without writes
- successful `workboard event` output remains compatible with `workboard validate`

## Documentation

Update:

- `README.md`
- `skills/using-workboard/SKILL.md`
- `skills/using-workboard/references/current-cli.md`

so the documented CLI surface and workflow guidance match the new append-only event command.
