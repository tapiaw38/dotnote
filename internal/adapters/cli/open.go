package cli

import (
	"context"
	"errors"
	"strings"

	"dotnote/internal/platform/config"
	"dotnote/internal/platform/notelink"
)

const InvalidNoteLink = "invalid-note-link"

type OpenArguments struct {
	Reference   string
	ProfileArgs []string
}

func ExtractOpen(args []string) (OpenArguments, bool, error) {
	var result OpenArguments
	for i := 0; i < len(args); i++ {
		switch {
		case args[i] == "--user-data-dir":
			if i+1 >= len(args) {
				return result, false, nil
			}
			result.ProfileArgs = append(result.ProfileArgs, args[i], args[i+1])
			i++
		case args[i] == "open":
			if HelpRequested(args[i+1:]) {
				return OpenArguments{}, false, nil
			}
			if i+1 >= len(args) {
				return result, true, errors.New("Usage: dotnote open <note>")
			}
			i++
			result.Reference = args[i]
			return extractOpenTail(args[i+1:], result)
		case len(args[i]) >= len("dotnote:") && strings.EqualFold(args[i][:len("dotnote:")], "dotnote:"):
			if i+1 < len(args) {
				return OpenArguments{}, true, errors.New("A dotnote: address must be the last argument.")
			}
			result.Reference = args[i]
			return result, true, nil
		default:
			return OpenArguments{}, false, nil
		}
	}
	return OpenArguments{}, false, nil
}

func extractOpenTail(args []string, result OpenArguments) (OpenArguments, bool, error) {
	for i := 0; i < len(args); i++ {
		if args[i] != "--user-data-dir" || i+1 >= len(args) {
			return OpenArguments{}, true, errors.New("Usage: dotnote [--user-data-dir DIR] open <note>")
		}
		result.ProfileArgs = append(result.ProfileArgs, args[i], args[i+1])
		i++
	}
	return result, true, nil
}

func ExitCode(err error) int {
	var failure commandError
	if errors.As(err, &failure) {
		return failure.code
	}
	return 1
}

func ResolveOpen(ctx context.Context, profile config.Profile, reference string) (string, error) {
	if len(reference) > notelink.MaxBytes {
		return InvalidNoteLink, nil
	}
	if len(reference) >= len("dotnote:") && strings.EqualFold(reference[:len("dotnote:")], "dotnote:") {
		if link, ok := notelink.Parse(reference); ok {
			return link.String(), nil
		}
		return InvalidNoteLink, nil
	}
	if link, ok := notelink.Parse("dotnote:" + reference); ok {
		return link.String(), nil
	}
	r := runner{backend: NewExecutor(profile)}
	id, err := r.resolve(ctx, reference)
	if err != nil {
		return "", err
	}
	return "dotnote:" + id, nil
}
