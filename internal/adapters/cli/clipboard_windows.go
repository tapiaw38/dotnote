package cli

import (
	"context"
	"errors"
)

func copyNoteLink(context.Context, string) error {
	return errors.New("Terminal clipboard copying is not available on Windows.")
}
