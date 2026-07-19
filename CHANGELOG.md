# Changelog

All notable changes to this project will be documented in this file.

Workboard follows a lightweight Keep a Changelog style and uses SemVer with
pre-1.0 expectations. Until `1.0.0`, minor releases may still include breaking
changes when the file protocol or CLI contract needs to evolve, but those
changes should be called out clearly.

## [Unreleased]

### Added

- Protocol-aware `workboard list` discovery with canonical-state filters and
  deterministic table, JSON, newline-path, and NUL-path output for composition
  with standard text and Unix-style tooling

## [v0.2.0] - 2026-03-28

### Added

- Explicit parent-child ticket relationship workflows with `workboard new
  --parent`, `workboard edit --parent`, and `workboard edit --clear-parent`
- Canonical child-side `parent` tracking with synchronized parent `children`
  mirrors in `ticket.md`
- `workboard show` output for parent and child relationships

### Changed

- `workboard validate` now rejects missing parent tickets, parent cycles, and
  parent-child mirror drift
- The bundled `using-workboard` skill and README now document the parent-child
  relationship model and CLI workflows

## [v0.1.0] - 2026-03-22

### Added

- The initial public CLI surface for board setup and ticket workflow:
  `help`, `version`, `init`, `new`, `show`, `edit`, `claim`, `renew`,
  `release`, `event`, `index`, `doctor`, `reconcile`, `validate`, and `skill`
- A file-native protocol centered on canonical project, ticket, claim, and
  event files with derived indexes and queues that can be regenerated
- Deterministic claim handling, including claim acquisition, renewal, release,
  reconciliation, and surfaced contested implementation claims
- Agent-oriented actor resolution using `--actor`, `WORKBOARD_ACTOR_ID`, and in
  Codex, `CODEX_THREAD_ID`
- `.workboard` root redirect support so repositories can point at a shared
  board directory outside the source tree
- Public repository docs including the README refresh, MIT license,
  contributor guide, and code of conduct

### Notes

- This is the first public release of Workboard.
- The project remains intentionally pre-1.0 while the file protocol and CLI
  contract continue to harden.
