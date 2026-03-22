# Releasing Workboard

This document describes how Workboard versions and cuts releases.

## Versioning policy

Workboard uses Semantic Versioning, but the project is currently in the
pre-1.0 phase.

While the project is below `1.0.0`:

- use `v0.x.0` for releases that add meaningful CLI surface or evolve the file
  protocol
- use `v0.x.y` for smaller follow-up releases such as fixes, docs updates, or
  narrowly scoped compatibility corrections
- call out any intentional breaking changes clearly in `CHANGELOG.md`

Workboard should only move to `1.0.0` when the maintainers are ready to make a
stronger stability promise about the filesystem protocol and the primary CLI
contract.

## Release checklist

1. Start from an updated `main`.

```bash
git checkout main
git pull
```

2. Update `CHANGELOG.md` for the release you are about to cut.

3. Run verification.

```bash
go test ./...
```

4. Build the binary with the intended release version injected.

```bash
make build VERSION=v0.1.0
./bin/workboard version
```

Expected output:

```text
workboard v0.1.0
```

5. Create an annotated tag from `main`.

```bash
git tag -a v0.1.0 -m "v0.1.0"
```

6. Push the branch and the tag.

```bash
git push origin main
git push origin v0.1.0
```

7. Verify the tag points at the intended commit.

```bash
git show v0.1.0 --stat
```

## Release notes

If you publish a GitHub release, use the matching `CHANGELOG.md` entry as the
starting point for the release notes so the tag and human-facing summary stay in
sync.
