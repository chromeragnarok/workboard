# workboard help command Design

## Goal

Add a dedicated `workboard help` command that shows the currently supported top-level commands, and keep that output in sync with the top-level usage shown for missing or unknown commands.

## Behavior

- `workboard help` is a real top-level command.
- `workboard help` takes no extra arguments.
- `workboard help` prints the top-level usage line and an available-commands list to stdout.
- Running `workboard` with no arguments or an unknown top-level command prints the same help text to stderr and exits with usage status.
- Subcommand-specific usage errors stay targeted to the command the user invoked.

## Implementation

- Add a shared top-level help formatter in `internal/cli`.
- Teach the parser to recognize `help`.
- Keep the app-layer command dispatch simple: `help` only prints the shared text and exits successfully.
- Reuse the shared formatter for the generic top-level usage error so the command list stays synchronized in one place.

## Testing

Add tests that prove:

- `workboard help` exits successfully and lists every available command.
- running `workboard` without arguments returns exit code `2` and lists the same commands on stderr.
- the CLI parser accepts `help` with no extra arguments and rejects `help extra`.

## Documentation

Update:

- `README.md`
- `skills/using-workboard/SKILL.md`
- `skills/using-workboard/references/current-cli.md`

so the documented CLI surface matches the shipped behavior.
