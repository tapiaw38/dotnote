package cli

import (
	"fmt"
	"io"
)

type commandHelp struct{ name, params, description string }

var commandHelpEntries = []commandHelp{
	{"ls", "[search] [--notebook NAME] [--tag TAG] [--status STATUS] [--limit N] [--fields FIELDS] [--json]", "List notes and filter results."},
	{"info", "<note> [--field FIELD | --json]", "Show note metadata without the body."},
	{"link", "<note> [--copy]", "Print a note link or copy it to the clipboard. This does not share the notebook."},
	{"cat", "<note> [--json]", "Print the note body as Markdown."},
	{"show", "<note>", "Render the note for the terminal."},
	{"new", "<title> [--notebook NAME] [--tag TAG] [--json]", "Create a note from standard input."},
	{"append", "<note>", "Append Markdown from standard input."},
	{"edit", "<note>", "Edit with VISUAL or EDITOR and sync saves."},
	{"open", "<note>", "Open a note in the desktop app."},
	{"mcp", "", "Start the Dotnote MCP server over standard input and output."},
	{"help", "[command]", "Show general help or help for a command."},
}

func HelpRequested(args []string) bool {
	for index := 0; index < len(args); index++ {
		switch args[index] {
		case "--":
			return false
		case "--user-data-dir":
			index++
		case "--help", "-h":
			return true
		}
	}
	return false
}

func runHelp(args arguments, out, stderr io.Writer) int {
	command := args.command
	if command == "help" {
		if len(args.values) > 1 {
			fmt.Fprintln(stderr, "Usage: dotnote help [command]")
			return 2
		}
		if len(args.values) == 1 {
			command = args.values[0]
		} else if !args.help {
			command = ""
		}
	}
	if command == "" {
		fmt.Fprintln(out, "Usage: dotnote [--user-data-dir DIR] <command> [options]")
		fmt.Fprintln(out, "Commands:")
		for _, entry := range commandHelpEntries {
			fmt.Fprintf(out, "  %-7s %s\n", entry.name, entry.description)
		}
		fmt.Fprintln(out, "Run dotnote help <command> for details.")
		return 0
	}
	for _, entry := range commandHelpEntries {
		if command == entry.name {
			fmt.Fprintf(out, "Usage: dotnote [--user-data-dir DIR] %s\n\n%s\n", commandUsage(entry), entry.description)
			printCommandOptions(out, command)
			return 0
		}
	}
	fmt.Fprintln(stderr, "Unknown command:", singleLine(command))
	return 2
}

func commandUsage(entry commandHelp) string {
	if entry.params == "" {
		return entry.name
	}
	return entry.name + " " + entry.params
}

func printCommandOptions(out io.Writer, command string) {
	switch command {
	case "ls":
		printListHelp(out)
	case "info":
		fmt.Fprintln(out, "Fields: "+noteFieldChoices+".")
		fmt.Fprintln(out, "Example: dotnote info bbb2b78d --field id")
	case "link":
		fmt.Fprintln(out, "Example: dotnote link bbb2b78d --copy")
	}
}
