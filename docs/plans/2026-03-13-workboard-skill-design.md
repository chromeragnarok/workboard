# workboard skill Design

## Goal

Add a `workboard skill` command that installs the bundled `using-workboard` skill into detected Codex and Claude personal skill directories without overwriting existing installs.

## Command Shape

The first version is intentionally narrow:

```bash
workboard skill
```

It installs only the bundled `using-workboard` skill and does not accept flags yet.

## Behavior

- Resolve the bundled skill assets from the installed binary rather than the source checkout.
- Detect supported agent homes:
  - Codex-compatible homes at `~/.agents` and `~/.codex`
  - Claude home at `~/.claude`
- Treat each detected home as a separate target rooted at `<home>/skills/using-workboard`.
- Create `skills/` when needed, then install the bundled skill files into missing targets.
- If a target already has `using-workboard`, leave it untouched and report that it is already installed.
- If some targets already have the skill and others do not, install only the missing ones and report both outcomes.
- If every detected target already has the skill, exit non-zero with an already-installed message.
- If no supported target homes are detected, exit non-zero with guidance about the supported locations.

## Data and Protocol Constraints

- Embed the bundled skill directory into the binary so `workboard skill` works after installation and does not depend on the repository checkout.
- Copy real files into each destination rather than creating symlinks.
- Use `filepath` helpers consistently so path behavior stays cross-platform.
- Do not merge with, repair, or delete existing installed skill content.

## Error Handling

- Treat invalid usage as a usage error, consistent with the current CLI.
- Fail per target if directory creation or file writes fail, and report the concrete filesystem path in the error.
- Return success only when at least one target was newly installed.
- Return failure when no installation occurred because all detected targets already had the skill or because no supported target homes were found.

## Output

- Print one concise line per detected target, for example:
  - `installed using-workboard to /path/to/.../skills/using-workboard`
  - `using-workboard already installed at /path/to/.../skills/using-workboard`
- Keep stderr focused on usage or installation failures.

## Testing

- Add CLI parser tests for `workboard skill`.
- Add app-level tests that prove:
  - installation succeeds for a detected Codex home
  - installation succeeds for a detected Claude home
  - installation succeeds for both when both are present
  - existing installs are reported without being overwritten
  - the command fails when every detected target already has the skill
  - the command fails when no supported homes are present

## Documentation

Update `README.md` so the current-status section and quick-start guidance mention `workboard skill`, its bundled `using-workboard` behavior, and its partial-install semantics.
