# workboard skill overwrite prompt Design

## Goal

Update `workboard skill` so existing bundled `using-workboard` installs are no longer silently preserved. Instead, the command should prompt the caller to choose whether to overwrite each existing target.

## Command Shape

The command stays intentionally narrow:

```bash
workboard skill
```

No new flags are required for the first version. The overwrite flow is driven by interactive prompts only.

## Behavior

- Detect supported agent homes at `~/.agents`, `~/.codex`, and `~/.claude`, then map each one to `<home>/skills/using-workboard`.
- Missing targets should still install immediately without prompting.
- When a target already exists, prompt once for that target before touching any files.
- Accept these responses:
  - `yes`: overwrite the current target only
  - `no`: skip the current target
  - `all`: overwrite the current target and every remaining existing target in the same run without prompting again
- Re-prompt on unrecognized input so the command is explicit instead of guessing.
- If the run encounters existing targets while stdin is non-interactive, fail with a clear error instead of blocking forever.
- Report one concise line per target describing whether it was installed, overwritten, or skipped.

## Data and Protocol Constraints

- Continue to install real files from the bundled `skills/using-workboard` assets; do not create symlinks.
- Treat each detected target directory as the overwrite unit, not each individual file.
- Use atomic file replacement for bundled files so partial writes remain unlikely.
- Do not delete unrelated files that may already exist inside an installed skill directory; only replace the bundled file set.

## Error Handling

- Invalid CLI usage should still return the existing `workboard skill` usage error.
- A failed overwrite or install should include the concrete filesystem path in the error.
- Return success when at least one target is installed or overwritten, even if others were skipped.
- Return failure when:
  - no supported homes exist
  - every detected target was skipped
  - prompting is required but stdin is not interactive

## Output

- Prompt format should be short and explicit, for example:
  - `using-workboard already exists at /path/to/.../skills/using-workboard. Overwrite? [yes/no/all]: `
- Result lines should remain concise:
  - `installed using-workboard to /path/to/.../skills/using-workboard`
  - `overwrote using-workboard at /path/to/.../skills/using-workboard`
  - `skipped using-workboard at /path/to/.../skills/using-workboard`

## Testing

- Keep the existing parser coverage for `workboard skill`.
- Add app-level tests that prove:
  - missing targets still install without prompts
  - `yes` overwrites only the current existing target
  - `no` preserves the current target and continues
  - `all` overwrites every remaining existing target without prompting again
  - invalid prompt input re-prompts until a valid answer is read
  - non-interactive stdin fails clearly when an overwrite decision is required
  - the command still fails when no supported homes exist

## Documentation

Update the bundled `using-workboard` skill docs so they describe the new overwrite prompt behavior and the `yes`/`no`/`all` choices accurately.
