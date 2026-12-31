package cli

import (
	"context"
	"fmt"

	"dotnote/internal/usecases/library"
)

func (r runner) cat(ctx context.Context, args arguments) error {
	if len(args.values) != 1 {
		return commandError{message: "Usage: dotnote cat <note> [--json]", code: 2}
	}
	id, err := r.resolve(ctx, args.values[0])
	if err != nil {
		return err
	}
	var note library.GetNoteOutput
	response, err := r.backend.Read(ctx, id)
	if err = decodeResponse(response, err, &note); err != nil {
		return err
	}
	if args.json {
		note.Data.Origin = nil
		return r.json(map[string]any{"note": note.Data})
	}
	body := note.Data.Body
	if r.terminal {
		body = safeOutput(body)
	}
	_, err = fmt.Fprint(r.out, body)
	return err
}
