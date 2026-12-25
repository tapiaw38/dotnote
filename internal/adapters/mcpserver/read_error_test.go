package mcpserver

import (
	"io"
	"net"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReadErrorTellsASlowBridgeFromAClosedOne(t *testing.T) {
	tests := map[string]struct {
		err  error
		want string
	}{
		"when the bridge is slow":  {err: &net.OpError{Op: "read", Err: os.ErrDeadlineExceeded}, want: "did not respond"},
		"when the bridge closed":   {err: io.EOF, want: "unavailable"},
		"when the bridge reset us": {err: &net.OpError{Op: "read", Err: io.ErrClosedPipe}, want: "unavailable"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			assert.ErrorContains(t, readError(tc.err), tc.want)
		})
	}
}
