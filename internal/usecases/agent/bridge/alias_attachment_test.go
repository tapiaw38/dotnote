package bridge

import (
	"os"
	"path/filepath"
	"testing"

	attachmentstore "dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/domain"

	"github.com/stretchr/testify/require"
)

func TestReadAttachmentReturnsAliasedJPEG(t *testing.T) {
	profile := t.TempDir()
	store := attachmentstore.New(profile)
	source, _, err := store.Add("shot.png", []byte{137, 80, 78, 71, 13, 10, 26, 10, 0, 0, 0, 13, 73, 72, 68, 82, 0, 0, 0, 1, 0, 0, 0, 1, 8, 6, 0, 0, 0, 31, 21, 196, 137})
	require.NoError(t, err)
	jpegBytes := []byte{0xff, 0xd8, 0xff, 0xd9, 0x00}
	stored, _, err := store.Add("shot.jpg", jpegBytes)
	require.NoError(t, err)
	require.NoError(t, os.Remove(filepath.Join(profile, "attachments", source)))
	f := newAgentFixture(t, domain.Note{ID: "n", Title: "Note", Body: "![shot](dotnote-asset:" + source + ")", Status: "Active", UpdatedAt: 1})
	f.configure(true, true)
	f.connect()
	f.svc.SetAttachments(attachmentstore.NewCited(store, func(id string) (string, bool, error) {
		if id == source {
			return stored, true, nil
		}
		return "", false, nil
	}))
	out, err := f.svc.Dispatch(f.session, "read_attachment", map[string]any{"noteId": "n", "attachmentId": source})
	require.NoError(t, err)
	got := out.(attachmentReadResult)
	require.Equal(t, "image/jpeg", got.MIMEType)
}
