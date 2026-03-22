# v0.1.0 Release Design

## Goal

Prepare Workboard's first public release as `v0.1.0` by documenting the project's pre-1.0 versioning policy, adding an initial changelog, and making the release tagging process explicit and repeatable.

## Recommended Approach

Keep the first release intentionally lightweight:

- adopt SemVer with `v0.x.y` releases until the file protocol and CLI contract are intentionally declared stable
- add a concise `CHANGELOG.md` with an initial `v0.1.0` entry
- add a `RELEASING.md` document that explains versioning policy and the manual release steps
- add a short README pointer so release/versioning docs are discoverable
- cut the first annotated tag as `v0.1.0` after the docs land on `main`

Why this approach:
- it gives the public repository a real release anchor without overselling stability
- it makes future releases more consistent even without automation
- it avoids introducing CI or packaging systems before the project is ready

Not chosen:
- `v1.0.0`, because the repo still describes itself as early and evolving, and the release surface does not yet communicate a hard stability guarantee
- release automation in this pass, because it adds maintenance surface without being necessary for the first tag
- a policy-only pass without a tag, because the user wants versioning in place now

## Content Shape

`CHANGELOG.md` should:

- explain that the project uses Keep a Changelog style conventions in a lightweight way
- include one `v0.1.0` section dated `2026-03-22`
- summarize the current CLI, protocol, and public repo readiness improvements at a high level

`RELEASING.md` should:

- describe pre-1.0 SemVer expectations
- explain when to use patch, minor, and future major releases
- document the manual steps for building, verifying, tagging, and pushing a release

## Constraints

- keep the docs accurate to the current repo state
- avoid claiming binary distribution or packaging channels that do not exist
- tag the merged `main` commit, not a feature branch commit

## Verification

Verify with:

- `go test ./...`
- `go run ./cmd/workboard validate /Users/sidhartakusnanto/code/issues/workboard`
- `git tag --list | sort -V`
- `git show v0.1.0 --stat` after tagging
