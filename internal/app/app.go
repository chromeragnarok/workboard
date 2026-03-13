package app

import (
	"fmt"
	"io"
	"path/filepath"
	"sort"

	"github.com/chromeragnarok/workboard/internal/cli"
	"github.com/chromeragnarok/workboard/internal/fsstore"
	workboardtemplates "github.com/chromeragnarok/workboard/internal/templates"
	"github.com/chromeragnarok/workboard/internal/validate"
)

func Run(args []string, stdout io.Writer, stderr io.Writer) int {
	command, err := cli.Parse(args)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	switch command.Name {
	case cli.CommandInit:
		if err := runInit(command.Path, stdout, stderr); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	case cli.CommandValidate:
		if err := runValidate(command.Path, stdout, stderr); err != nil {
			return 1
		}
		return 0
	default:
		fmt.Fprintf(stderr, "unknown command %q\n", command.Name)
		return 2
	}
}

func runInit(root string, stdout io.Writer, stderr io.Writer) error {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return fmt.Errorf("resolve path: %w", err)
	}

	files, err := workboardtemplates.ScaffoldFiles(filepath.Base(absRoot))
	if err != nil {
		return err
	}

	if err := fsstore.InitBoard(absRoot, files); err != nil {
		return err
	}

	fmt.Fprintf(stdout, "initialized workboard at %s\n", absRoot)
	return nil
}

func runValidate(root string, stdout io.Writer, stderr io.Writer) error {
	problems, err := validate.Root(root)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return err
	}
	if len(problems) == 0 {
		fmt.Fprintln(stdout, "validation ok")
		return nil
	}

	sort.Slice(problems, func(i, j int) bool {
		if problems[i].Path == problems[j].Path {
			return problems[i].Message < problems[j].Message
		}
		return problems[i].Path < problems[j].Path
	})

	for _, problem := range problems {
		fmt.Fprintf(stderr, "%s: %s\n", problem.Path, problem.Message)
	}
	return fmt.Errorf("validation failed")
}
