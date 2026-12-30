package commandsocket

import (
	"context"
	"errors"
	"io"
)

var errRequestTooLarge = errors.New("Terminal command request exceeds the 16 MiB limit.")

type limitedReader struct {
	reader    io.Reader
	remaining int64
}

func (r *limitedReader) Read(p []byte) (int, error) {
	if r.remaining <= 0 {
		return 0, errRequestTooLarge
	}
	if int64(len(p)) > r.remaining {
		p = p[:r.remaining]
	}
	n, err := r.reader.Read(p)
	r.remaining -= int64(n)
	return n, err
}

func connectionContext() context.Context { return context.Background() }
