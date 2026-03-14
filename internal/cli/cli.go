package cli

import (
	"fmt"
	"strings"
)

const (
	CommandInit     = "init"
	CommandEdit     = "edit"
	CommandNew      = "new"
	CommandSkill    = "skill"
	CommandValidate = "validate"
)

type Command struct {
	Name         string
	Path         string
	Title        string
	TicketID     string
	Priority     string
	Dependencies []string
}

func Parse(args []string) (Command, error) {
	if len(args) == 0 {
		return Command{}, usageError()
	}

	switch args[0] {
	case CommandInit, CommandValidate:
		return parsePathCommand(args)
	case CommandEdit:
		return parseEditCommand(args)
	case CommandNew:
		return parseNewCommand(args)
	case CommandSkill:
		return parseSkillCommand(args)
	default:
		return Command{}, usageError()
	}
}

func parsePathCommand(args []string) (Command, error) {
	if len(args) > 2 {
		return Command{}, usageError()
	}

	command := Command{Name: args[0], Path: "."}
	if len(args) == 2 {
		command.Path = args[1]
	}
	return command, nil
}

func parseNewCommand(args []string) (Command, error) {
	command := Command{Name: CommandNew, Path: "."}
	positionals := make([]string, 0, 2)

	for idx := 1; idx < len(args); idx++ {
		arg := args[idx]
		switch arg {
		case "--priority":
			if idx+1 >= len(args) {
				return Command{}, newUsageError()
			}
			command.Priority = args[idx+1]
			idx++
		case "--depends-on":
			if idx+1 >= len(args) {
				return Command{}, newUsageError()
			}
			command.Dependencies = append(command.Dependencies, args[idx+1])
			idx++
		default:
			if strings.HasPrefix(arg, "--") {
				return Command{}, newUsageError()
			}
			positionals = append(positionals, arg)
		}
	}

	switch len(positionals) {
	case 1:
		command.Title = positionals[0]
	case 2:
		command.Path = positionals[0]
		command.Title = positionals[1]
	default:
		return Command{}, newUsageError()
	}

	if strings.TrimSpace(command.Title) == "" {
		return Command{}, newUsageError()
	}

	return command, nil
}

func parseEditCommand(args []string) (Command, error) {
	command := Command{Name: CommandEdit, Path: "."}
	positionals := make([]string, 0, 2)

	for idx := 1; idx < len(args); idx++ {
		arg := args[idx]
		switch arg {
		case "--depends-on":
			if idx+1 >= len(args) {
				return Command{}, editUsageError()
			}
			command.Dependencies = append(command.Dependencies, args[idx+1])
			idx++
		default:
			if strings.HasPrefix(arg, "--") {
				return Command{}, editUsageError()
			}
			positionals = append(positionals, arg)
		}
	}

	switch len(positionals) {
	case 1:
		command.TicketID = positionals[0]
	case 2:
		command.Path = positionals[0]
		command.TicketID = positionals[1]
	default:
		return Command{}, editUsageError()
	}

	if strings.TrimSpace(command.TicketID) == "" || len(command.Dependencies) == 0 {
		return Command{}, editUsageError()
	}

	return command, nil
}

func parseSkillCommand(args []string) (Command, error) {
	if len(args) != 1 {
		return Command{}, skillUsageError()
	}

	return Command{Name: CommandSkill}, nil
}

func usageError() error {
	return fmt.Errorf("usage: workboard <init|new|edit|skill|validate> ...")
}

func newUsageError() error {
	return fmt.Errorf("usage: workboard new [path] <title> [--priority <priority>] [--depends-on <ticket-id>]")
}

func editUsageError() error {
	return fmt.Errorf("usage: workboard edit [path] <ticket-id> --depends-on <ticket-id>")
}

func skillUsageError() error {
	return fmt.Errorf("usage: workboard skill")
}
