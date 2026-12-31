package wailsadapter

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

type failingCommandHost struct{}

func (failingCommandHost) Start() error { return errors.New("private path") }

func TestCommandHostFailureDoesNotPreventStartup(t *testing.T) {
	called := false
	started := startCommandHost(failingCommandHost{}, func() { called = true })
	require.False(t, started)
	require.True(t, called)
}
