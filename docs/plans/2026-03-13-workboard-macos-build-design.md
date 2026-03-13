# workboard macOS Build and Install Design

## Goal

Add a small macOS-first build/install workflow so contributors can build `workboard` once and then run it directly as `workboard new` from a PATH directory instead of invoking `go run`.

## Scope

This change only covers local macOS developer workflows.

- Build the CLI from the existing `cmd/workboard` entrypoint.
- Install the binary into either `~/bin` or `/usr/local/bin`.
- Require the user to choose the install location explicitly.
- Keep the implementation easy to inspect and easy to extend later for Linux and Windows.

## Approach

Use a repository-root `Makefile` as the public entrypoint for local build and install tasks.

The Makefile should:
- build the binary to `./bin/workboard`
- expose `install-home` for `~/bin`
- expose `install-local` for `/usr/local/bin`
- expose matching uninstall targets
- keep the default `install` target non-destructive by printing a short instruction to choose one of the explicit install targets

This keeps the workflow boring and predictable:

```bash
make build
make install-home
workboard new ...
```

or:

```bash
make build
sudo make install-local
workboard new ...
```

## UX and Safety

- `make install` must not guess a destination.
- `make install-home` should create `~/bin` if it does not exist.
- `make install-local` should write to `/usr/local/bin/workboard` and may require `sudo`.
- Install steps should copy the already-built binary rather than rebuilding implicitly so the flow stays explicit.
- Output should stay concise and tell the user which file changed.

## Repository Impact

- Add `Makefile` in the repository root.
- Add lightweight test coverage that exercises the Makefile from outside the Go packages.
- Update `README.md` quick-start instructions to show the macOS build/install flow and direct binary usage.

## Testing

Add a tooling-focused test that:
- runs `make build`
- confirms `bin/workboard` exists
- runs `make install-home` with `HOME` redirected to a temporary directory
- confirms the binary lands in `<temp-home>/bin/workboard`
- executes the installed binary and verifies it can run a simple command such as `workboard validate <board>`

Also run the full Go test suite after the focused tooling test passes.

## Out of Scope

- Linux or Windows install targets
- release packaging
- shell completion
- version stamping
- auto-detecting or editing the user's PATH
