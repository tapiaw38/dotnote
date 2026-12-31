package cli

import (
	"context"
	"fmt"
)

func (r runner) append(ctx context.Context, args arguments) error {
	if len(args.values) != 1 {
		return commandError{message: "Usage: dotnote append <note>", code: 2}
	}
	id, err := r.resolve(ctx, args.values[0])
	if err != nil {
		return err
	}
	if r.stdinTerminal {
		_, _ = fmt.Fprintln(r.errOut, "Enter text, then press Ctrl+D to append.")
	}
	body, err := r.input(false)
	if err != nil {
		return err
	}
	response, err := r.backend.Append(ctx, id, body)
	if err = decodeResponse(response, err, &struct{}{}); err != nil {
		return err
	}
	_, err = fmt.Fprintln(r.out, "Appended.")
	return err
}
