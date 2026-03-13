# workboard project-root redirect Design

## Goal

Allow `workboard` commands run from a project root to transparently target a separate workboard directory when that project root contains a `.workboard` file.

## Command Shape

The existing command surface stays the same:

```bash
workboard init [path]
workboard new [path] "Ticket title" [--priority P1]
workboard validate [path]
```

The new behavior is path resolution only. When the provided path contains `.workboard`, commands operate on the board directory named by that file instead of the provided directory itself.

## `.workboard` file contract

- `.workboard` is optional and lives directly in the provided command path.
- Its contents are a single plain-text path.
- The path may be relative or absolute.
- Relative paths are resolved relative to the directory containing `.workboard`.
- Surrounding whitespace is ignored.
- Empty or malformed contents are treated as errors.

## Behavior

- Resolve the user-provided command path to an absolute path first.
- Look for `<path>/.workboard`.
- If `.workboard` is absent, use the provided path as the board root.
- If `.workboard` is present, read and trim it, then:
  - use the cleaned value directly when it is absolute
  - resolve it against the project root when it is relative
- Use the resolved board root for all command work.
- Do not walk parent directories.
- Do not recursively follow `.workboard` files found at the resolved destination.

## Error Handling

- Fail if the provided path cannot be resolved.
- Fail if `.workboard` exists but cannot be read.
- Fail if `.workboard` is empty or whitespace-only.
- Fail loudly when `.workboard` is malformed rather than silently falling back to the project root.

## Testing

Add app-level tests that prove:

- `new` redirects into a relative target board
- `new` redirects into an absolute target board
- `validate` uses the redirected board root
- malformed `.workboard` contents fail with a targeted error
- explicit board paths without `.workboard` still work as before

## Documentation

Update the README quick-start guidance with a short example showing a project root containing `.workboard` that points at a separate board directory.
