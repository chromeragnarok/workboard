# CLI Version Reporting Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add `workboard version`, `workboard --version`, and version-aware help output with explicit build-version support plus commit fallback for plain builds.

**Architecture:** Introduce one small internal version resolver that prefers a linker-injected version string and otherwise derives a short commit from Go build info. Keep CLI parsing and help text changes in the existing `internal/cli` and `internal/app` layers so version output stays consistent across direct version commands, help output, and built binaries.

**Tech Stack:** Go 1.26, `runtime/debug` build info, existing `internal/cli` parser tests, existing `internal/app` command tests, Makefile-based builds.

---

### Task 1: Add the shared version resolver

**Files:**
- Create: `internal/version/version.go`
- Create: `internal/version/version_test.go`
- Modify: `Makefile`

**Step 1: Write the failing test**

```go
func TestResolvePrefersInjectedVersion(t *testing.T) {
	got := Resolve("v1.2.3", []BuildSetting{{Key: "vcs.revision", Value: "abcdef1234567890"}})
	if got != "workboard v1.2.3" {
		t.Fatalf("expected injected version, got %q", got)
	}
}
```

Add sibling tests for a 12-character `vcs.revision` fallback and the final `workboard dev` fallback.

**Step 2: Run test to verify it fails**

Run: `go test ./internal/version`
Expected: FAIL because the package and resolver do not exist yet.

**Step 3: Write minimal implementation**

```go
var Build = ""

func Resolve(build string, settings []BuildSetting) string {
	if strings.TrimSpace(build) != "" {
		return "workboard " + build
	}
	if revision := revisionFrom(settings); revision != "" {
		return "workboard " + shortRevision(revision)
	}
	return "workboard dev"
}
```

Also add the small `runtime/debug` adapter used by production code and wire `Makefile` so `make build VERSION=v1.2.3` injects `internal/version.Build`.

**Step 4: Run test to verify it passes**

Run: `go test ./internal/version`
Expected: PASS

**Step 5: Commit**

```bash
git add Makefile internal/version/version.go internal/version/version_test.go
git commit -m "feat: add cli version resolver"
```

### Task 2: Wire version output into the CLI and app

**Files:**
- Modify: `internal/cli/cli.go`
- Modify: `internal/cli/cli_test.go`
- Modify: `internal/app/app.go`
- Modify: `internal/app/app_test.go`

**Step 1: Write the failing test**

```go
func TestParseVersionAlias(t *testing.T) {
	command, err := Parse([]string{"--version"})
	if err != nil {
		t.Fatalf("expected parse to succeed: %v", err)
	}
	if command.Name != CommandVersion {
		t.Fatalf("expected version command, got %q", command.Name)
	}
}
```

Add sibling tests that:
- reject `workboard version extra`
- verify the top-level help text lists `version`
- verify app execution prints the supplied version string for both `version` and `help`

**Step 2: Run test to verify it fails**

Run: `go test ./internal/cli ./internal/app`
Expected: FAIL because the parser, help text, and app dispatch do not know about the new command yet.

**Step 3: Write minimal implementation**

```go
const CommandVersion = "version"

case "--version", CommandVersion:
	return Command{Name: CommandVersion}, nil
```

Update app dispatch to print the resolved version string for `version` and prepend it to `help` output while keeping subcommand-specific usage text unchanged.

**Step 4: Run test to verify it passes**

Run: `go test ./internal/cli ./internal/app`
Expected: PASS

**Step 5: Commit**

```bash
git add internal/cli/cli.go internal/cli/cli_test.go internal/app/app.go internal/app/app_test.go
git commit -m "feat: add workboard version command"
```

### Task 3: Verify built-binary behavior and update docs

**Files:**
- Modify: `build_test.go`
- Modify: `README.md`
- Modify: `skills/using-workboard/SKILL.md`
- Modify: `skills/using-workboard/references/current-cli.md`

**Step 1: Write the failing test**

```go
func TestMakeBuildBinaryReportsVersion(t *testing.T) {
	runCommand(t, repoRoot, env, "make", "build")
	versionOutput := commandOutput(t, repoRoot, "", builtBinary, "version")
	if !strings.HasPrefix(versionOutput, "workboard ") {
		t.Fatalf("expected workboard version output, got %q", versionOutput)
	}
}
```

Extend the existing build/install coverage so the built binary also proves `help` includes the same version line.

**Step 2: Run test to verify it fails**

Run: `go test ./...`
Expected: FAIL because the built binary does not yet expose version reporting.

**Step 3: Write minimal implementation**

Update the README and bundled Workboard skill docs so they advertise:
- `workboard version`
- `workboard --version`
- help output including the current binary version
- `make build VERSION=<value>` for explicit release stamping

**Step 4: Run test to verify it passes**

Run: `go test ./...`
Expected: PASS

Run: `go run ./cmd/workboard version`
Expected: one `workboard <version>` line

Run: `go run ./cmd/workboard help`
Expected: the first line shows the current version and the command list includes `version`

**Step 5: Commit**

```bash
git add build_test.go README.md skills/using-workboard/SKILL.md skills/using-workboard/references/current-cli.md
git commit -m "docs: describe cli version reporting"
```
