package cli

import (
	"context"
	"fmt"
	"strings"

	"dotnote/internal/usecases/library"
)

func (r runner) resolve(ctx context.Context, reference string) (string, error) {
	var result library.ResolveNoteOutput
	response, err := r.backend.Resolve(ctx, reference)
	if err = decodeResponse(response, err, &result); err != nil {
		return "", err
	}
	if result.Data.ID != "" {
		return result.Data.ID, nil
	}
	var message strings.Builder
	message.WriteString("Note not found or ambiguous.")
	for _, candidate := range result.Data.Candidates {
		fmt.Fprintf(&message, "\n%s  %s", safeOutput(candidate.ID), safeOutput(candidate.Title))
	}
	return "", commandError{message: message.String(), code: 3}
}
