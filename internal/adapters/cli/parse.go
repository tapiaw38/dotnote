package cli

import (
	"errors"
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
}

func Wants(args []string) bool {
	for i := 0; i < len(args); i++ {
		if args[i] == "--user-data-dir" {
			i++
			continue
		}
		switch args[i] {
		case "ls", "cat", "new", "append", "edit", "show", "--help", "-h":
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
		case arg == "--notebook" || arg == "--tag":
			if i+1 >= len(args) {
				return result, errors.New(arg + " requires a value")
			}
			i++
			if arg == "--tag" {
				result.tags = append(result.tags, args[i])
			} else {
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
