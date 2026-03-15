package workboard_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestMakeBuildAndInstallHome(t *testing.T) {
	repoRoot, err := os.Getwd()
	if err != nil {
		t.Fatalf("get working directory: %v", err)
	}

	tempHome := t.TempDir()
	goPath := commandOutput(t, repoRoot, "", "go", "env", "GOPATH")
	goModCache := commandOutput(t, repoRoot, "", "go", "env", "GOMODCACHE")
	env := []string{
		"HOME=" + tempHome,
		"GOPATH=" + goPath,
		"GOMODCACHE=" + goModCache,
	}

	runCommand(t, repoRoot, env, "make", "build")

	builtBinary := filepath.Join(repoRoot, "bin", "workboard")
	assertFileExists(t, builtBinary)

	runCommand(t, repoRoot, env, "make", "install-home")

	installedBinary := filepath.Join(tempHome, "bin", "workboard")
	assertFileExists(t, installedBinary)

	boardRoot := filepath.Join(t.TempDir(), "board")
	runCommand(t, repoRoot, env, installedBinary, "init", boardRoot)
	runCommand(t, repoRoot, env, installedBinary, "validate", boardRoot)
}

func TestMakeBuildReportsVersionAndHelp(t *testing.T) {
	repoRoot, err := os.Getwd()
	if err != nil {
		t.Fatalf("get working directory: %v", err)
	}

	tempHome := t.TempDir()
	goPath := commandOutput(t, repoRoot, "", "go", "env", "GOPATH")
	goModCache := commandOutput(t, repoRoot, "", "go", "env", "GOMODCACHE")
	env := []string{
		"HOME=" + tempHome,
		"GOPATH=" + goPath,
		"GOMODCACHE=" + goModCache,
	}

	runCommand(t, repoRoot, env, "make", "build")

	builtBinary := filepath.Join(repoRoot, "bin", "workboard")
	versionOutput := commandOutput(t, repoRoot, "", builtBinary, "version")
	if !strings.HasPrefix(versionOutput, "workboard ") {
		t.Fatalf("expected built binary version output, got %q", versionOutput)
	}
	if versionOutput == "workboard dev" {
		t.Fatalf("expected build to embed a commit fallback, got %q", versionOutput)
	}

	aliasOutput := commandOutput(t, repoRoot, "", builtBinary, "--version")
	if aliasOutput != versionOutput {
		t.Fatalf("expected --version to match version output, got %q want %q", aliasOutput, versionOutput)
	}

	helpOutput := commandOutput(t, repoRoot, "", builtBinary, "help")
	if !strings.HasPrefix(helpOutput, versionOutput+"\n\nusage: workboard") {
		t.Fatalf("expected help to start with version output, got %q", helpOutput)
	}
}

func runCommand(t *testing.T, dir string, extraEnv []string, name string, args ...string) {
	t.Helper()

	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), extraEnv...)

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("run %s %v: %v\n%s", name, args, err, output)
	}
}

func commandOutput(t *testing.T, dir string, home string, name string, args ...string) string {
	t.Helper()

	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	if home != "" {
		cmd.Env = append(os.Environ(), "HOME="+home)
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("run %s %v: %v\n%s", name, args, err, output)
	}

	return strings.TrimSpace(string(output))
}

func assertFileExists(t *testing.T, path string) {
	t.Helper()

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat %s: %v", path, err)
	}
	if info.IsDir() {
		t.Fatalf("expected %s to be a file", path)
	}
	if info.Mode()&0o111 == 0 {
		t.Fatalf("expected %s to be executable, mode=%v", path, info.Mode())
	}
}
