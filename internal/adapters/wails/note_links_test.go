package wailsadapter

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNoteLinkQueueRetainsLastUntilReady(t *testing.T) {
	app := New(t.TempDir())
	app.receiveOpenArguments([]string{"dotnote:01234567-89AB-CDEF-0123-456789ABCDEF"})
	app.receiveOpenArguments([]string{"dotnote://01234567-89ab-cdef-0123-456789abcdef/#L2-L4"})
	event := app.NoteLinksReady()
	require.NotNil(t, event)
	require.Equal(t, "dotnote:01234567-89ab-cdef-0123-456789abcdef#L2-L4", event.Link)
	require.EqualValues(t, 2, event.Sequence)
	require.Nil(t, app.NoteLinksReady())
	next := app.noteLinks.push("invalid-note-link")
	require.EqualValues(t, 3, next.Sequence)
}

func TestInvalidNoteLinkIsNotRetained(t *testing.T) {
	app := New(t.TempDir())
	app.receiveOpenArguments([]string{"dotnote:invalid-private-data"})
	event := app.NoteLinksReady()
	require.Equal(t, "invalid-note-link", event.Link)
}
