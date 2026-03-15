# workboard CLI version reporting Design

## Goal

Add first-class CLI version reporting so a built `workboard` binary can report its own version through `workboard --version`, `workboard version`, and `workboard help`.

## Recommended Approach

Implement version reporting as a small shared resolver that every CLI entrypoint can use consistently.

Why this approach:
- keeps version formatting and fallback logic in one place
- supports both explicit release versions and commit-based local builds without shelling out at runtime
- lets `help` and `version` stay in sync under tests

Not chosen:
- a `main`-only `--version` special case, because it would bypass the existing CLI and app layers
- requiring `make build` to inject a version every time, because plain `go build` should still produce a meaningful version string

## Version Source Order

Resolve the displayed version in this order:

1. explicit build-time version injected with Go linker flags
2. Go build info `vcs.revision` captured in the binary at build time
3. fallback string `dev` when neither source is available

Formatting rules:
- preserve an injected release version as-is
- shorten `vcs.revision` to a readable 12-character commit prefix
- print one human-readable string for every CLI surface, for example `workboard 79c0811f6621`

## CLI Surface

- add a top-level `version` command
- accept `workboard --version` as a top-level alias for the same behavior
- keep invalid extra args rejected for `workboard version`
- include `version` in the top-level help command list
- include the resolved version directly in `workboard help`

Suggested output shape:

- `workboard version`
  - prints `workboard <resolved-version>` to stdout
  - exits `0`
- `workboard --version`
  - prints the same output as `workboard version`
  - exits `0`
- `workboard help`
  - includes the current resolved version above the usage block so users can see it without running a second command

## Implementation Shape

- add a small internal version package that:
  - stores the build-injected version string
  - reads Go build settings through `runtime/debug.ReadBuildInfo`
  - returns one resolved display string
- extend CLI parsing with a `version` command and `--version` alias
- thread the resolved version into help text instead of hardcoding one static help string
- update app dispatch so the new command writes the same resolved string used by help
- keep the resolver deterministic under tests by allowing tests to supply explicit build-info inputs

## Testing

Add coverage that proves:

- `workboard version` parses and rejects extra args
- `workboard --version` is accepted as an alias
- help text includes both the version line and the `version` command listing
- app execution prints the resolved version for both entrypoints
- injected release versions win over VCS revision fallback
- commit fallback shortens a full revision to 12 characters
- `dev` is used when neither source exists

## Documentation

Update:

- `README.md`
- `skills/using-workboard/SKILL.md`
- `skills/using-workboard/references/current-cli.md`

so the documented CLI surface includes `version`, `--version`, and the fact that local builds fall back to the embedded build commit when no explicit version is provided.
