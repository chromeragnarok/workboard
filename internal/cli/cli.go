package cli

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	CommandClaim     = "claim"
	CommandDoctor    = "doctor"
	CommandEvent     = "event"
	CommandInit      = "init"
	CommandEdit      = "edit"
	CommandHelp      = "help"
	CommandIndex     = "index"
	CommandNew       = "new"
	CommandList      = "list"
	CommandReconcile = "reconcile"
	CommandRenew     = "renew"
	CommandRelease   = "release"
	CommandShow      = "show"
	CommandSkill     = "skill"
	CommandValidate  = "validate"
	CommandVersion   = "version"
)

type Command struct {
	Name             string
	Path             string
	Title            string
	TicketID         string
	Priority         string
	Dependencies     []string
	ParentTicketID   string
	ClearParent      bool
	ActorID          string
	ActorType        string
	EventKind        string
	Summary          string
	PayloadEntries   []string
	TTLMinutes       int
	Intents          []string
	ListStatus       string
	ListPriority     string
	ListUnclaimed    bool
	ListDependsOn    string
	ListDescendantOf string
	ListFormat       string
}

func Parse(args []string) (Command, error) {
	if len(args) == 0 {
		return Command{}, usageError()
	}

	switch args[0] {
	case CommandIndex, CommandInit, CommandValidate:
		return parsePathCommand(args)
	case CommandClaim:
		return parseClaimCommand(args)
	case CommandDoctor:
		return parseDoctorCommand(args)
	case CommandEvent:
		return parseEventCommand(args)
	case CommandEdit:
		return parseEditCommand(args)
	case CommandHelp:
		return parseHelpCommand(args)
	case CommandList:
		return parseListCommand(args)
	case CommandNew:
		return parseNewCommand(args)
	case CommandReconcile:
		return parseReconcileCommand(args)
	case CommandRenew:
		return parseRenewCommand(args)
	case CommandRelease:
		return parseReleaseCommand(args)
	case CommandShow:
		return parseShowCommand(args)
	case CommandSkill:
		return parseSkillCommand(args)
	case CommandVersion, "--version":
		return parseVersionCommand(args)
	default:
		return Command{}, usageError()
	}
}

func parseListCommand(args []string) (Command, error) {
	command := Command{Name: CommandList, Path: ".", ListFormat: "table"}
	positionals := make([]string, 0, 1)
	seen := make(map[string]bool)

	for idx := 1; idx < len(args); idx++ {
		arg := args[idx]
		switch arg {
		case "--status", "--priority", "--depends-on", "--descendant-of", "--format":
			if seen[arg] || idx+1 >= len(args) || strings.TrimSpace(args[idx+1]) == "" || strings.HasPrefix(args[idx+1], "--") {
				return Command{}, listUsageError()
			}
			seen[arg] = true
			value := args[idx+1]
			idx++
			switch arg {
			case "--status":
				command.ListStatus = value
			case "--priority":
				command.ListPriority = value
			case "--depends-on":
				command.ListDependsOn = value
			case "--descendant-of":
				command.ListDescendantOf = value
			case "--format":
				if !validListFormat(value) {
					return Command{}, listUsageError()
				}
				command.ListFormat = value
			}
		case "--unclaimed":
			if seen[arg] {
				return Command{}, listUsageError()
			}
			seen[arg] = true
			command.ListUnclaimed = true
		default:
			if strings.HasPrefix(arg, "--") {
				return Command{}, listUsageError()
			}
			positionals = append(positionals, arg)
		}
	}

	if len(positionals) > 1 {
		return Command{}, listUsageError()
	}
	if len(positionals) == 1 {
		if strings.TrimSpace(positionals[0]) == "" {
			return Command{}, listUsageError()
		}
		command.Path = positionals[0]
	}

	return command, nil
}

func validListFormat(value string) bool {
	switch value {
	case "table", "json", "paths", "paths0":
		return true
	default:
		return false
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
		case "--parent":
			if idx+1 >= len(args) {
				return Command{}, newUsageError()
			}
			command.ParentTicketID = args[idx+1]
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
		case "--parent":
			if idx+1 >= len(args) {
				return Command{}, editUsageError()
			}
			command.ParentTicketID = args[idx+1]
			idx++
		case "--clear-parent":
			command.ClearParent = true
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

	if strings.TrimSpace(command.TicketID) == "" {
		return Command{}, editUsageError()
	}
	if command.ClearParent && strings.TrimSpace(command.ParentTicketID) != "" {
		return Command{}, editUsageError()
	}
	if len(command.Dependencies) == 0 && strings.TrimSpace(command.ParentTicketID) == "" && !command.ClearParent {
		return Command{}, editUsageError()
	}

	return command, nil
}

func parseClaimCommand(args []string) (Command, error) {
	command := Command{Name: CommandClaim, Path: "."}
	positionals := make([]string, 0, 2)

	for idx := 1; idx < len(args); idx++ {
		arg := args[idx]
		switch arg {
		case "--actor":
			if idx+1 >= len(args) {
				return Command{}, claimUsageError()
			}
			command.ActorID = args[idx+1]
			idx++
		case "--type":
			if idx+1 >= len(args) {
				return Command{}, claimUsageError()
			}
			command.ActorType = args[idx+1]
			idx++
		case "--ttl-minutes":
			if idx+1 >= len(args) {
				return Command{}, claimUsageError()
			}
			value, err := strconv.Atoi(args[idx+1])
			if err != nil || value <= 0 {
				return Command{}, claimUsageError()
			}
			command.TTLMinutes = value
			idx++
		case "--intent":
			if idx+1 >= len(args) {
				return Command{}, claimUsageError()
			}
			command.Intents = append(command.Intents, args[idx+1])
			idx++
		default:
			if strings.HasPrefix(arg, "--") {
				return Command{}, claimUsageError()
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
		return Command{}, claimUsageError()
	}

	if strings.TrimSpace(command.TicketID) == "" {
		return Command{}, claimUsageError()
	}

	return command, nil
}

func parseDoctorCommand(args []string) (Command, error) {
	if len(args) > 2 {
		return Command{}, doctorUsageError()
	}

	command := Command{Name: CommandDoctor, Path: "."}
	if len(args) == 2 {
		command.Path = args[1]
	}

	return command, nil
}

func parseReconcileCommand(args []string) (Command, error) {
	if len(args) > 2 {
		return Command{}, reconcileUsageError()
	}

	command := Command{Name: CommandReconcile, Path: "."}
	if len(args) == 2 {
		command.Path = args[1]
	}

	return command, nil
}

func parseEventCommand(args []string) (Command, error) {
	command := Command{Name: CommandEvent, Path: "."}
	positionals := make([]string, 0, 2)

	for idx := 1; idx < len(args); idx++ {
		arg := args[idx]
		switch arg {
		case "--actor":
			if idx+1 >= len(args) {
				return Command{}, eventUsageError()
			}
			command.ActorID = args[idx+1]
			idx++
		case "--type":
			if idx+1 >= len(args) {
				return Command{}, eventUsageError()
			}
			command.ActorType = args[idx+1]
			if command.ActorType != "agent" && command.ActorType != "human" {
				return Command{}, eventUsageError()
			}
			idx++
		case "--kind":
			if idx+1 >= len(args) {
				return Command{}, eventUsageError()
			}
			command.EventKind = args[idx+1]
			idx++
		case "--summary":
			if idx+1 >= len(args) {
				return Command{}, eventUsageError()
			}
			command.Summary = args[idx+1]
			idx++
		case "--payload":
			if idx+1 >= len(args) {
				return Command{}, eventUsageError()
			}
			payloadEntry := args[idx+1]
			separatorIndex := strings.Index(payloadEntry, "=")
			if separatorIndex <= 0 || strings.TrimSpace(payloadEntry[:separatorIndex]) == "" {
				return Command{}, eventUsageError()
			}
			command.PayloadEntries = append(command.PayloadEntries, payloadEntry)
			idx++
		default:
			if strings.HasPrefix(arg, "--") {
				return Command{}, eventUsageError()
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
		return Command{}, eventUsageError()
	}

	if strings.TrimSpace(command.TicketID) == "" ||
		strings.TrimSpace(command.EventKind) == "" ||
		strings.TrimSpace(command.Summary) == "" {
		return Command{}, eventUsageError()
	}

	return command, nil
}

func parseReleaseCommand(args []string) (Command, error) {
	command := Command{Name: CommandRelease, Path: "."}
	positionals := make([]string, 0, 2)

	for idx := 1; idx < len(args); idx++ {
		arg := args[idx]
		switch arg {
		case "--actor":
			if idx+1 >= len(args) {
				return Command{}, releaseUsageError()
			}
			command.ActorID = args[idx+1]
			idx++
		default:
			if strings.HasPrefix(arg, "--") {
				return Command{}, releaseUsageError()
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
		return Command{}, releaseUsageError()
	}

	if strings.TrimSpace(command.TicketID) == "" {
		return Command{}, releaseUsageError()
	}

	return command, nil
}

func parseRenewCommand(args []string) (Command, error) {
	command := Command{Name: CommandRenew, Path: "."}
	positionals := make([]string, 0, 2)

	for idx := 1; idx < len(args); idx++ {
		arg := args[idx]
		switch arg {
		case "--actor":
			if idx+1 >= len(args) {
				return Command{}, renewUsageError()
			}
			command.ActorID = args[idx+1]
			idx++
		case "--ttl-minutes":
			if idx+1 >= len(args) {
				return Command{}, renewUsageError()
			}
			value, err := strconv.Atoi(args[idx+1])
			if err != nil || value <= 0 {
				return Command{}, renewUsageError()
			}
			command.TTLMinutes = value
			idx++
		default:
			if strings.HasPrefix(arg, "--") {
				return Command{}, renewUsageError()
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
		return Command{}, renewUsageError()
	}

	if strings.TrimSpace(command.TicketID) == "" {
		return Command{}, renewUsageError()
	}

	return command, nil
}

func parseShowCommand(args []string) (Command, error) {
	command := Command{Name: CommandShow, Path: "."}
	positionals := make([]string, 0, 2)

	for idx := 1; idx < len(args); idx++ {
		arg := args[idx]
		if strings.HasPrefix(arg, "--") {
			return Command{}, showUsageError()
		}
		positionals = append(positionals, arg)
	}

	switch len(positionals) {
	case 1:
		command.TicketID = positionals[0]
	case 2:
		command.Path = positionals[0]
		command.TicketID = positionals[1]
	default:
		return Command{}, showUsageError()
	}

	if strings.TrimSpace(command.TicketID) == "" {
		return Command{}, showUsageError()
	}

	return command, nil
}

func parseSkillCommand(args []string) (Command, error) {
	if len(args) != 1 {
		return Command{}, skillUsageError()
	}

	return Command{Name: CommandSkill}, nil
}

func parseHelpCommand(args []string) (Command, error) {
	if len(args) != 1 {
		return Command{}, helpUsageError()
	}

	return Command{Name: CommandHelp}, nil
}

func parseVersionCommand(args []string) (Command, error) {
	if len(args) != 1 {
		return Command{}, versionUsageError()
	}

	return Command{Name: CommandVersion}, nil
}

func HelpText() string {
	return strings.Join([]string{
		"usage: workboard <claim|doctor|edit|event|help|index|init|list|new|reconcile|renew|release|show|skill|validate|version> ...",
		"",
		"available commands:",
		"  claim     acquire a claim for a ticket",
		"  doctor    inspect board health without mutating files",
		"  edit      update ticket fields supported by the CLI",
		"  event     append an event to a ticket",
		"  help      show available commands",
		"  index     rebuild derived indexes and queues",
		"  init      create a new workboard scaffold",
		"  list      select tickets from canonical state",
		"  new       create a new ticket",
		"  reconcile normalize claim state and rebuild derived files",
		"  renew     extend an active claim without resetting priority",
		"  release   release an active claim",
		"  show      display a compact ticket summary",
		"  skill     install the bundled using-workboard skill",
		"  validate  validate canonical workboard files",
		"  version   show build version",
	}, "\n")
}

func usageError() error {
	return fmt.Errorf("%s", HelpText())
}

func newUsageError() error {
	return fmt.Errorf("usage: workboard new [path] <title> [--priority <priority>] [--parent <ticket-id>] [--depends-on <ticket-id>]")
}

func listUsageError() error {
	return fmt.Errorf("usage: workboard list [path] [--status <status>] [--priority <priority>] [--unclaimed] [--depends-on <ticket-id>] [--descendant-of <ticket-id>] [--format <table|json|paths|paths0>]")
}

func editUsageError() error {
	return fmt.Errorf("usage: workboard edit [path] <ticket-id> [--depends-on <ticket-id>] [--parent <ticket-id> | --clear-parent]")
}

func claimUsageError() error {
	return fmt.Errorf("usage: workboard claim [path] <ticket-id> [--actor <actor-id>] [--type <agent|human>] [--ttl-minutes <minutes>] [--intent <value>]")
}

func doctorUsageError() error {
	return fmt.Errorf("usage: workboard doctor [path]")
}

func reconcileUsageError() error {
	return fmt.Errorf("usage: workboard reconcile [path]")
}

func eventUsageError() error {
	return fmt.Errorf("usage: workboard event [path] <ticket-id> [--actor <actor-id>] [--type <agent|human>] --kind <kind> --summary <text> [--payload <key=value>]...")
}

func renewUsageError() error {
	return fmt.Errorf("usage: workboard renew [path] <ticket-id> [--actor <actor-id>] [--ttl-minutes <minutes>]")
}

func releaseUsageError() error {
	return fmt.Errorf("usage: workboard release [path] <ticket-id> [--actor <actor-id>]")
}

func skillUsageError() error {
	return fmt.Errorf("usage: workboard skill")
}

func helpUsageError() error {
	return fmt.Errorf("usage: workboard help")
}

func versionUsageError() error {
	return fmt.Errorf("usage: workboard version")
}

func showUsageError() error {
	return fmt.Errorf("usage: workboard show [path] <ticket-id>")
}
