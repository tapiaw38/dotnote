package cli

import (
	"context"
	"fmt"
	"strings"

	"dotnote/internal/usecases/terminal"
)

func (r runner) create(ctx context.Context, args arguments) error {
	if len(args.values) != 1 || strings.TrimSpace(args.values[0]) == "" {
		return commandError{message: "Usage: dotnote new <title> [--notebook NAME] [--tag TAG] [--json]", code: 2}
	}
	body, err := r.input(true)
	if err != nil {
		return err
	}
	var output terminal.CreateNoteOutput
	response, err := r.backend.Create(ctx, args.values[0], body, args.notebook, args.tags)
	if err = decodeResponse(response, err, &output); err != nil {
		return err
	}
	if args.json {
		return r.json(map[string]any{"note": output.Data})
	}
	id := output.Data.ID
	if r.terminal {
		id = safeOutput(id)
	}
	_, err = fmt.Fprintln(r.out, id)
	return err
}
