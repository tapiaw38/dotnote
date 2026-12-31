package cli

import (
	"errors"
	"strconv"
	"strings"
)

type arguments struct {
	command  string
	profile  []string
	values   []string
	json     bool
	help     bool
	notebook *string
	tags     []string
	status   *string
	limit    int
	field    string
	fields   string
	copyLink bool
}

func Wants(args []string) bool {
	for i := 0; i < len(args); i++ {
		if args[i] == "--user-data-dir" {
			i++
			continue
		}
		switch args[i] {
		case "ls", "cat", "new", "append", "edit", "show", "link", "info", "help", "--help", "-h":
			return true
		}
	}
	return false
}

func parse(args []string) (arguments, error) {
	var result arguments
	literal := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if literal {
			result.values = append(result.values, arg)
			continue
		}
		switch {
		case arg == "--":
			literal = true
		case arg == "--user-data-dir":
			if i+1 >= len(args) {
				return result, errors.New("--user-data-dir requires a path")
			}
			i++
			result.profile = append(result.profile, arg, args[i])
		case arg == "--help" || arg == "-h":
			result.help = true
		case arg == "--json":
			result.json = true
		case arg == "--copy":
			result.copyLink = true
		case arg == "--notebook" || arg == "--tag" || arg == "--status" || arg == "--limit" || arg == "--field" || arg == "--fields":
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "--") {
				return result, errors.New(arg + " requires a value")
			}
			i++
			switch arg {
			case "--field":
				if result.field != "" || strings.TrimSpace(args[i]) == "" {
					return result, errors.New("--field requires one field name")
				}
				result.field = args[i]
			case "--fields":
				if result.fields != "" || strings.TrimSpace(args[i]) == "" {
					return result, errors.New("--fields requires one comma-separated list")
				}
				result.fields = args[i]
			case "--tag":
				result.tags = append(result.tags, args[i])
			case "--status":
				if result.status != nil {
					return result, errors.New("--status may be specified only once")
				}
				value := args[i]
				result.status = &value
			case "--limit":
				if result.limit != 0 {
					return result, errors.New("--limit may be specified only once")
				}
				limit, err := strconv.Atoi(args[i])
				if err != nil || limit < 1 {
					return result, errors.New("--limit requires a positive integer")
				}
				result.limit = limit
			case "--notebook":
				if result.notebook != nil {
					return result, errors.New("--notebook may be specified only once")
				}
				value := args[i]
				result.notebook = &value
			}
		case result.command == "":
			result.command = arg
		case strings.HasPrefix(arg, "--"):
			return result, errors.New("Unknown option: " + arg)
		default:
			result.values = append(result.values, arg)
		}
	}
	return result, nil
}
