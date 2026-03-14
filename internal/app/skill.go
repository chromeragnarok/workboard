package app

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	bundledskills "github.com/chromeragnarok/workboard/skills"
)

const bundledSkillName = "using-workboard"

func runSkill(stdin io.Reader, stdout io.Writer) error {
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

	prompter := newOverwritePrompter(stdin, stdout)
	if !prompter.interactive {
		for _, target := range targets {
			exists, err := pathExists(target)
			if err != nil {
				return fmt.Errorf("stat %s: %w", target, err)
			}
			if exists {
				return fmt.Errorf("interactive stdin is required to choose whether to overwrite existing %s installs", bundledSkillName)
			}
		}
	}

	installedCount := 0
	for _, target := range targets {
		exists, err := pathExists(target)
		if err != nil {
			return fmt.Errorf("stat %s: %w", target, err)
		}
		if exists {
			overwrite, err := prompter.shouldOverwrite(target)
			if err != nil {
				return err
			}
			if !overwrite {
				fmt.Fprintf(stdout, "skipped %s at %s\n", bundledSkillName, target)
				continue
			}

			if err := overwriteBundledSkill(target, files); err != nil {
				return err
			}

			fmt.Fprintf(stdout, "overwrote %s at %s\n", bundledSkillName, target)
			installedCount++
			continue
		}

		if err := installBundledSkill(target, files); err != nil {
			return err
		}

		fmt.Fprintf(stdout, "installed %s to %s\n", bundledSkillName, target)
		installedCount++
	}

	if installedCount == 0 {
		return fmt.Errorf("%s was not installed or overwritten in any detected skill directories", bundledSkillName)
	}

	return nil
}

type overwritePrompter struct {
	reader       *bufio.Reader
	stdout       io.Writer
	interactive  bool
	overwriteAll bool
}

func newOverwritePrompter(stdin io.Reader, stdout io.Writer) overwritePrompter {
	return overwritePrompter{
		reader:      bufio.NewReader(stdinReader(stdin)),
		stdout:      stdout,
		interactive: stdinSupportsPrompts(stdin),
	}
}

func (p *overwritePrompter) shouldOverwrite(target string) (bool, error) {
	if p.overwriteAll {
		return true, nil
	}
	if !p.interactive {
		return false, fmt.Errorf("interactive stdin is required to choose whether to overwrite existing %s installs", bundledSkillName)
	}

	for {
		fmt.Fprintf(p.stdout, "%s already exists at %s. Overwrite? [yes/no/all]: ", bundledSkillName, target)

		answer, err := p.reader.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return false, fmt.Errorf("read overwrite response: %w", err)
		}

		answer = strings.ToLower(strings.TrimSpace(answer))
		switch answer {
		case "yes":
			return true, nil
		case "no":
			return false, nil
		case "all":
			p.overwriteAll = true
			return true, nil
		}

		if errors.Is(err, io.EOF) {
			return false, fmt.Errorf("interactive stdin ended before an overwrite choice was provided")
		}

		fmt.Fprintln(p.stdout, "please answer yes, no, or all")
	}
}

func stdinReader(stdin io.Reader) io.Reader {
	if stdin == nil {
		return strings.NewReader("")
	}
	return stdin
}

func stdinSupportsPrompts(stdin io.Reader) bool {
	if stdin == nil {
		return false
	}

	file, ok := stdin.(*os.File)
	if !ok {
		return true
	}

	info, err := file.Stat()
	if err != nil {
		return false
	}

	return info.Mode()&os.ModeCharDevice != 0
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

	return writeBundledSkillFiles(target, files)
}

func overwriteBundledSkill(target string, files []bundledskills.File) error {
	if err := os.MkdirAll(target, 0o755); err != nil {
		return fmt.Errorf("create %s: %w", target, err)
	}

	return writeBundledSkillFiles(target, files)
}

func writeBundledSkillFiles(target string, files []bundledskills.File) error {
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
