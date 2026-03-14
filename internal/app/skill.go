package app

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	bundledskills "github.com/chromeragnarok/workboard/skills"
)

const bundledSkillName = "using-workboard"

func runSkill(stdout io.Writer) error {
	files, err := bundledskills.UsingWorkboardFiles()
	if err != nil {
		return fmt.Errorf("load bundled %s skill: %w", bundledSkillName, err)
	}

	targets, err := detectSkillTargets()
	if err != nil {
		return err
	}
	if len(targets) == 0 {
		return fmt.Errorf("no supported skill homes found; checked ~/.agents, ~/.codex, and ~/.claude")
	}

	installedCount := 0
	for _, target := range targets {
		exists, err := pathExists(target)
		if err != nil {
			return fmt.Errorf("stat %s: %w", target, err)
		}
		if exists {
			fmt.Fprintf(stdout, "%s already installed at %s\n", bundledSkillName, target)
			continue
		}

		if err := installBundledSkill(target, files); err != nil {
			return err
		}

		fmt.Fprintf(stdout, "installed %s to %s\n", bundledSkillName, target)
		installedCount++
	}

	if installedCount == 0 {
		return fmt.Errorf("%s is already installed in all detected skill directories", bundledSkillName)
	}

	return nil
}

func detectSkillTargets() ([]string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("resolve home directory: %w", err)
	}

	candidates := []string{
		filepath.Join(home, ".agents"),
		filepath.Join(home, ".codex"),
		filepath.Join(home, ".claude"),
	}

	targets := make([]string, 0, len(candidates))
	seen := make(map[string]struct{}, len(candidates))
	for _, candidate := range candidates {
		info, err := os.Stat(candidate)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("stat %s: %w", candidate, err)
		}
		if !info.IsDir() {
			continue
		}

		target := filepath.Join(candidate, "skills", bundledSkillName)
		if _, exists := seen[target]; exists {
			continue
		}

		seen[target] = struct{}{}
		targets = append(targets, target)
	}

	return targets, nil
}

func pathExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

func installBundledSkill(target string, files []bundledskills.File) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return fmt.Errorf("create %s: %w", filepath.Dir(target), err)
	}
	if err := os.Mkdir(target, 0o755); err != nil {
		return fmt.Errorf("create %s: %w", target, err)
	}

	for _, file := range files {
		path := filepath.Join(target, filepath.FromSlash(file.Path))
		if err := writeFileAtomically(path, file.Contents, 0o644); err != nil {
			return fmt.Errorf("write %s: %w", path, err)
		}
	}

	return nil
}

func writeFileAtomically(path string, contents []byte, perm os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	tempFile, err := os.CreateTemp(filepath.Dir(path), ".workboard-*")
	if err != nil {
		return err
	}

	tempName := tempFile.Name()
	defer os.Remove(tempName)

	if _, err := tempFile.Write(contents); err != nil {
		tempFile.Close()
		return err
	}
	if err := tempFile.Chmod(perm); err != nil {
		tempFile.Close()
		return err
	}
	if err := tempFile.Close(); err != nil {
		return err
	}

	return os.Rename(tempName, path)
}
