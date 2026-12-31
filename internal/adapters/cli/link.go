package cli

import (
	"context"
	"errors"
	"fmt"
)

func (r runner) link(ctx context.Context, args arguments) error {
	if len(args.values) != 1 {
		return commandError{message: "Usage: dotnote link <note> [--copy]", code: 2}
	}
	id, err := r.resolve(ctx, args.values[0])
	if err != nil {
		return err
	}
	link := noteLink(id)
	if link == "" {
		return errors.New("This note does not have a valid link.")
	}
	if args.copyLink {
		return copyNoteLink(ctx, link)
	}
	_, err = fmt.Fprintln(r.out, link)
	return err
}
