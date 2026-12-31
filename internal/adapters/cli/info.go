package cli

import (
	"context"
	"fmt"
	"strings"

	"dotnote/internal/usecases/library"
)

func (r runner) info(ctx context.Context, args arguments) error {
	if len(args.values) != 1 || (args.field != "" && args.json) {
		return commandError{message: "Usage: dotnote info <note> [--field FIELD | --json]", code: 2}
	}
	fields, err := noteFields(args.field)
	if err != nil {
		return err
	}
	if len(fields) > 1 {
		return commandError{message: "--field accepts only one field name.", code: 2}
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
	data := noteMetadata(note.Data)
	if args.json {
		return r.json(data)
	}
	if len(fields) == 1 {
		text, err := fieldText(data[fields[0]])
		if err != nil {
			return err
		}
		_, err = fmt.Fprintln(r.out, text)
		return err
	}
	for _, field := range strings.Split(noteFieldChoices, ", ") {
		text, err := fieldText(data[field])
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(r.out, "%s: %s\n", field, text); err != nil {
			return err
		}
	}
	return nil
}
