package cli

import (
	"io"

	"dotnote/internal/domain"
)

func (r runner) input(optional bool) (string, error) {
	if optional && r.stdinTerminal {
		return "", nil
	}
	body, err := io.ReadAll(io.LimitReader(r.stdin, domain.MaxNoteBytes+1))
	if err != nil {
		return "", err
	}
	if len(body) > domain.MaxNoteBytes {
		return "", commandError{message: "Note input exceeds the 4 MiB size limit.", code: 1}
	}
	return string(body), nil
}
