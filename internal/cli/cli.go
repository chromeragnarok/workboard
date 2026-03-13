package cli

import "fmt"

const (
	CommandInit     = "init"
	CommandValidate = "validate"
)

type Command struct {
	Name string
	Path string
}

func Parse(args []string) (Command, error) {
	if len(args) == 0 {
		return Command{}, fmt.Errorf("usage: workboard <init|validate> [path]")
	}
	if len(args) > 2 {
		return Command{}, fmt.Errorf("usage: workboard <init|validate> [path]")
	}

	path := "."
	if len(args) == 2 {
		path = args[1]
	}

	command := Command{Name: args[0], Path: path}
	switch command.Name {
	case CommandInit, CommandValidate:
		return command, nil
	default:
		return Command{}, fmt.Errorf("usage: workboard <init|validate> [path]")
	}
}
