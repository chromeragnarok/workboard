# Community Docs Design

## Goal

Add the minimum public-repo community docs needed after the initial license and README pass: a contributor guide, a code of conduct, and a small README pointer so new contributors can find them.

## Recommended Approach

Keep the scope intentionally small and maintainer-friendly:

- add a root `CONTRIBUTING.md` focused on setup, expectations, and pull request hygiene
- add a root `CODE_OF_CONDUCT.md` based on Contributor Covenant 2.1
- add one short README section pointing contributors at the two new docs

Why this approach:
- it improves GitHub community profile signals with low maintenance overhead
- it gives outside contributors a clear starting point without overcommitting the project to heavyweight governance
- it fits the current maturity of Workboard, which is still optimizing for protocol stability over community process breadth

Not chosen:
- a larger governance bundle with support, security, and maintainer policy docs, because that would create more ongoing upkeep than this early public phase needs
- a highly customized code of conduct, because a standard well-known template is clearer and easier to maintain

## Content Shape

`CONTRIBUTING.md` should cover:

- the kinds of contributions that are welcome
- local setup and verification commands
- protocol-aware development expectations
- pull request expectations
- the repo-specific rule that CLI behavior changes should update the bundled `using-workboard` skill docs

`CODE_OF_CONDUCT.md` should:

- adopt Contributor Covenant 2.1
- use a private GitHub contact path for reporting instead of publishing a personal email address
- stay close to the standard template so future updates are easy

## Constraints

- keep the files in the repository root so GitHub community tooling can discover them easily
- do not invent support or moderation infrastructure that does not exist yet
- avoid requiring external contributors to understand the maintainers' private Workboard setup

## Verification

Verify with:

- `go test ./...`
- `go run ./cmd/workboard validate /Users/sidhartakusnanto/code/issues/workboard`
- a diff review confirming the new docs stay concise and project-specific
