package cli

import (
	"fmt"
	"io"
	"strings"

	"dotnote/internal/domain"
)

const statusChoices = "Active, On hold, Completed, Dropped"

func listQuery(args arguments) (string, error) {
	var filters []string
	add := func(flag, field, value string) error {
		if strings.TrimSpace(value) == "" || strings.ContainsRune(value, '"') {
			return commandError{message: flag + " requires a non-empty value without double quotes.", code: 2}
		}
		filters = append(filters, field+`:"`+value+`"`)
		return nil
	}
	if args.notebook != nil {
		if err := add("--notebook", "notebook", *args.notebook); err != nil {
			return "", err
		}
	}
	for _, tag := range args.tags {
		if err := add("--tag", "tag", tag); err != nil {
			return "", err
		}
	}
	if args.status != nil {
		status := normalizeListStatus(*args.status)
		if status == "" {
			return "", commandError{message: "Invalid --status. Choose " + statusChoices + ".", code: 2}
		}
		if err := add("--status", "status", status); err != nil {
			return "", err
		}
	}
	return strings.Join(append(filters, args.values...), " "), nil
}

func normalizeListStatus(value string) string {
	for _, status := range []domain.NoteStatus{domain.NoteStatusActive, domain.NoteStatusOnHold, domain.NoteStatusCompleted, domain.NoteStatusDropped} {
		if strings.EqualFold(strings.TrimSpace(value), string(status)) {
			return string(status)
		}
	}
	return ""
}

func printListHelp(out io.Writer) {
	fmt.Fprintln(out, "  --notebook NAME  Match the full notebook name.")
	fmt.Fprintln(out, "  --tag TAG        Require a tag. Repeat to require all tags.")
	fmt.Fprintln(out, "  --status STATUS  Match one status: "+statusChoices+".")
	fmt.Fprintln(out, "  --limit N        Return at most N notes, newest updates first.")
	fmt.Fprintln(out, "  --fields FIELDS  Select comma-separated fields; text output is tab-separated.")
	fmt.Fprintln(out, "  --json           Output JSON instead of a table.")
	fmt.Fprintln(out, "Fields: "+noteFieldChoices+".")
	fmt.Fprintln(out, `Example: dotnote ls 'report -is:pinned' --notebook "Team notes" --tag draft --status "On hold"`)
}
