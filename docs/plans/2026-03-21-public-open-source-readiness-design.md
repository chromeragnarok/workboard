# Public Open Source Readiness Design

## Goal

Prepare the repository for a public open-source launch by adding a top-level MIT license and reshaping the README so first-time visitors can quickly understand what Workboard is, why it exists, and how to try it.

## Recommended Approach

Keep the change intentionally small and trust-building:

- add a standard top-level `LICENSE` file using the MIT template
- rewrite the top of `README.md` as a public-facing landing page
- keep accurate CLI and operational details, but move them lower into reference-oriented sections
- state project maturity clearly so early adopters understand the current scope

Why this approach:
- fixes the biggest public-repo gap immediately by making reuse terms explicit
- improves newcomer comprehension without splitting docs across multiple files yet
- preserves the detailed CLI reference current users already rely on
- avoids adding contributor-process surface area that would create new maintainer obligations right away

Not chosen:
- a README-only refresh without a license, because a public repository still needs explicit reuse terms
- a large docs split into multiple files, because that creates more maintenance surface before the public launch even happens
- adding contribution and governance documents in the same pass, because they are useful later but not required for the first trustworthy public release

## README Shape

The README should lead with:

1. a concise one-paragraph description of Workboard
2. a short "why" section describing the filesystem-first protocol and agent-oriented workflow
3. a quickstart that gets someone from clone to `workboard init` and `workboard new`
4. a short explanation of canonical files versus derived indexes
5. a realistic project-status note

After that, keep the detailed command surface and install notes in lower sections so the file still works as an operator reference.

## Constraints

- Keep examples aligned with the current repository module path: `github.com/chromeragnarok/workboard`
- Do not claim unsupported CLI behavior
- Preserve the current install instructions that rely on `make build`, `make install-home`, and `make install-local`
- Avoid promising support processes, release guarantees, or governance that do not exist yet

## Verification

Verify the change with:

- `go test ./...`
- a README review that confirms the top section reads as onboarding before reference material
- `go run ./cmd/workboard validate /Users/sidhartakusnanto/code/issues/workboard` after updating the Workboard ticket files for this task
