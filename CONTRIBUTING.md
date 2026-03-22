# Contributing to Workboard

Thanks for your interest in Workboard.

Workboard is a file-native ticket management system built for software teams and coding agents. The project is still early, so the best contributions are focused, well-tested, and consistent with the repository's core design priorities: protocol stability, recoverability, cross-platform behavior, and boring reliability.

By participating in this project, you agree to follow the guidelines in [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

## Good contributions

Contributions that fit the project especially well include:

- bug fixes
- validation and recovery improvements
- clearer error messages
- cross-platform fixes
- tests for filesystem edge cases
- documentation improvements
- focused CLI usability improvements that preserve the file protocol

## Before you start

- Keep changes small and focused. A narrow pull request is much easier to review and merge than a mixed bundle of unrelated ideas.
- For larger behavior changes, open an issue or start a discussion in the pull request description before investing heavily in implementation.
- Favor boring, explicit designs over clever abstractions.
- Preserve the on-disk protocol. Canonical files are the source of truth; derived files must stay safe to delete and rebuild.

## Local setup

Workboard is a Go project.

1. Install Go `1.26` or newer.
2. Clone the repository.
3. Build the CLI:

```bash
make build
```

4. Run the test suite:

```bash
go test ./...
```

5. Optionally sanity-check the built CLI:

```bash
./bin/workboard help
./bin/workboard version
```

## Development expectations

Please keep these project constraints in mind when contributing:

- Filesystem state is canonical. Do not move core state into generated indexes or hidden runtime state.
- Derived state such as `indexes/*.json` and `queues/*.txt` must remain safe to delete and regenerate.
- Cross-platform support matters. Use `filepath` utilities and avoid Unix-only assumptions.
- Shared activity should prefer new files over repeated edits to the same shared file.
- File watching, if added or changed, must stay an optimization rather than a correctness dependency.

If you change CLI behavior, file protocol expectations, or supported workflows, update the related documentation in the same pull request:

- [README.md](README.md)
- [skills/using-workboard/SKILL.md](skills/using-workboard/SKILL.md)
- [skills/using-workboard/references/current-cli.md](skills/using-workboard/references/current-cli.md)

If you change behavior, add or update tests alongside the code whenever practical. File-based edge cases are especially valuable.

## Pull requests

When opening a pull request:

- explain what changed and why
- include the verification steps you ran
- mention any behavior or compatibility tradeoffs
- keep the diff focused on one change area
- update documentation when user-facing behavior changes

Docs-only pull requests are welcome too, especially when they make the public repo easier to understand or contribute to.

## Maintainer workflow note

Maintainers may use Workboard itself to track planning and task state, but outside contributors do not need local Workboard board access to propose fixes or documentation updates. A normal pull request is enough.
