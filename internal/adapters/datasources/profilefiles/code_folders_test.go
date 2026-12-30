package profilefiles_test

import (
	"testing"

	"dotnote/internal/adapters/datasources/profilefiles"
	"dotnote/internal/domain"

	"github.com/stretchr/testify/require"
)

func TestCodeFoldersRoundTrip(t *testing.T) {
	folders := domain.CodeFolders{"notebook": "/home/user/project"}
	encoded, err := profilefiles.EncodeCodeFolders(folders)
	require.NoError(t, err)
	decoded, err := profilefiles.DecodeCodeFolders(encoded)
	require.NoError(t, err)
	require.Equal(t, folders, decoded)
	missing, err := profilefiles.DecodeCodeFolders(nil)
	require.NoError(t, err)
	require.Empty(t, missing)
	_, err = profilefiles.DecodeCodeFolders([]byte(`{"folders":{"":"/tmp"}}`))
	require.Error(t, err)
}
