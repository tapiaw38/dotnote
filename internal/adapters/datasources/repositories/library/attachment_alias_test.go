package library_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAttachmentAliasRoundTrip(t *testing.T) {
	repository := openRepository(t)
	ctx := context.Background()
	source := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.png"
	stored := "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb.jpg"
	got, found, err := repository.AttachmentAlias(ctx, source)
	require.NoError(t, err)
	require.False(t, found)
	require.Empty(t, got)
	require.NoError(t, repository.SaveAttachmentAlias(ctx, source, stored))
	got, found, err = repository.AttachmentAlias(ctx, source)
	require.NoError(t, err)
	require.True(t, found)
	require.Equal(t, stored, got)
}
