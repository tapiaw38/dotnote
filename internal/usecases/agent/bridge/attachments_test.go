package bridge

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	attachmentstore "dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/domain"
	"dotnote/internal/usecases/agent/core"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func agentPNG(t *testing.T) []byte {
	t.Helper()
	pixel := image.NewRGBA(image.Rect(0, 0, 1, 1))
	pixel.Set(0, 0, color.RGBA{R: 255, A: 255})
	var out bytes.Buffer
	require.NoError(t, png.Encode(&out, pixel))
	return out.Bytes()
}

func agentAttachmentFixture(t *testing.T, body string) (*agentFixture, attachmentstore.Repository, string) {
	t.Helper()
	f := newAgentFixture(t, domain.Note{ID: "n", Title: "Note", Body: body, Status: "Active", UpdatedAt: 1})
	f.configure(true, true)
	f.connect()
	profile := t.TempDir()
	store := attachmentstore.New(profile)
	f.svc.SetAttachments(store)
	return f, store, profile
}

func agentVersion(t *testing.T, f *agentFixture) string {
	t.Helper()
	return f.call("read_note", map[string]any{"noteId": "n"})["version"].(string)
}

func attachmentFiles(t *testing.T, profile string) []os.DirEntry {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(profile, "attachments"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	require.NoError(t, err)
	return entries
}

func TestReadAttachmentScopeTypesAndSize(t *testing.T) {
	f, store, _ := agentAttachmentFixture(t, "")
	pixel := image.NewRGBA(image.Rect(0, 0, 1, 1))
	var jpg, gifData bytes.Buffer
	require.NoError(t, jpeg.Encode(&jpg, pixel, nil))
	require.NoError(t, gif.Encode(&gifData, pixel, nil))
	webp, err := base64.StdEncoding.DecodeString("UklGRjwAAABXRUJQVlA4IDAAAADQAQCdASoBAAEAAgA0JaACdLoB+AADsAD+8MQL/yC5YXXI1/8gP+QH/ID/+PIAAAA=")
	require.NoError(t, err)
	tests := map[string]struct {
		name, kind, mime string
		data             []byte
	}{
		"png":          {"plot.png", "image", "image/png", agentPNG(t)},
		"jpeg":         {"photo.jpg", "image", "image/jpeg", jpg.Bytes()},
		"gif":          {"animation.gif", "image", "image/gif", gifData.Bytes()},
		"webp":         {"image.webp", "image", "image/webp", webp},
		"utf8":         {"notes.txt", "text", "text/plain; charset=utf-8", []byte("Notes: español")},
		"non-utf8":     {"bytes.txt", "metadata", "application/octet-stream", []byte{0xff, 0x00, 0x81}},
		"pdf metadata": {"document.pdf", "metadata", "application/pdf", []byte("private binary contents")},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			id, label, err := store.Add(tc.name, tc.data)
			require.NoError(t, err)
			f.lib.data.Notes[0].Body = (domain.Attachment{ID: id, Name: label}).MarkdownReference()
			out, err := f.svc.Dispatch(f.session, "read_attachment", map[string]any{"noteId": "n", "attachmentId": id})
			require.NoError(t, err)
			result := out.(attachmentReadResult)
			assert.Equal(t, label, result.Name)
			assert.Equal(t, tc.kind, result.Kind)
			assert.Equal(t, tc.mime, result.MIMEType)
			assert.Equal(t, len(tc.data), result.Size)
			if tc.kind == "metadata" {
				assert.Empty(t, result.Data)
			} else {
				assert.Equal(t, tc.data, result.Data)
			}
			activity := f.svc.Get().Activity[0]
			assert.Equal(t, "read", activity.Type)
			require.NotNil(t, activity.NoteID)
			assert.Equal(t, "n", *activity.NoteID)
		})
	}

	private := "private"
	f.lib.data.Notebooks = append(f.lib.data.Notebooks, domain.Notebook{ID: private, Name: "Private"})
	privateID, label, err := store.Add("secret.txt", []byte("hidden content"))
	require.NoError(t, err)
	f.lib.data.Notes = append(f.lib.data.Notes, domain.Note{ID: "private-note", Title: "Hidden", NotebookID: &private, Body: (domain.Attachment{ID: privateID, Name: label}).MarkdownReference()})
	f.lib.data.Notes[0].Body = "public"
	_, foreignErr := f.svc.Dispatch(f.session, "read_attachment", map[string]any{"noteId": "n", "attachmentId": privateID})
	_, missingErr := f.svc.Dispatch(f.session, "read_attachment", map[string]any{"noteId": "n", "attachmentId": strings.Repeat("0", 64) + ".txt"})
	_, privateErr := f.svc.Dispatch(f.session, "read_attachment", map[string]any{"noteId": "private-note", "attachmentId": privateID})
	require.Error(t, foreignErr)
	require.EqualError(t, missingErr, foreignErr.Error())
	require.EqualError(t, privateErr, foreignErr.Error())

	large := bytes.Repeat([]byte("x"), maxAgentAttachmentRead+1)
	largeID, label, err := store.Add("large.txt", large)
	require.NoError(t, err)
	f.lib.data.Notes[0].Body = (domain.Attachment{ID: largeID, Name: label}).MarkdownReference()
	result, err := f.svc.Dispatch(f.session, "read_attachment", map[string]any{"noteId": "n", "attachmentId": largeID})
	require.Nil(t, result)
	require.ErrorContains(t, err, "5 MB")
}

func TestAddAttachmentWritesRevisionAndUnread(t *testing.T) {
	f, store, _ := agentAttachmentFixture(t, "before")
	version := agentVersion(t, f)
	announced := 0
	f.svc.SetLibraryListener(func() { announced++ })
	content := agentPNG(t)
	out, err := f.svc.Dispatch(f.session, "add_attachment", map[string]any{
		"noteId": "n", "version": version, "name": "diagram [a].png", "data": base64.StdEncoding.EncodeToString(content),
	})
	require.NoError(t, err)
	result := out.(map[string]any)
	reference := result["reference"].(string)
	assert.Equal(t, "n", result["id"])
	assert.Equal(t, "before\n\n"+reference, f.lib.data.Notes[0].Body)
	assert.Equal(t, "before", f.lib.data.Notes[0].Revisions[0].Body)
	require.NotNil(t, f.lib.data.Notes[0].AgentUnread)
	assert.True(t, *f.lib.data.Notes[0].AgentUnread)
	assert.Equal(t, "write", f.svc.Get().Activity[0].Type)
	assert.Equal(t, 1, announced)
	ids := store.ReferencedIDs(reference)
	require.Len(t, ids, 1)
	got, err := store.Read(ids[0])
	require.NoError(t, err)
	assert.Equal(t, content, got)

	_, err = f.svc.Dispatch(f.session, "add_attachment", map[string]any{"noteId": "n", "version": version, "name": "same.png", "data": base64.StdEncoding.EncodeToString(content)})
	require.ErrorContains(t, err, "stale")
	got, err = store.Read(ids[0])
	require.NoError(t, err)
	assert.Equal(t, content, got)
}

func TestAddAttachmentRejectsInvalidInputs(t *testing.T) {
	valid := base64.StdEncoding.EncodeToString(agentPNG(t))
	tests := map[string]struct {
		name, data, want string
		extra            map[string]any
	}{
		"empty data":         {"file.txt", "", "base64", nil},
		"malformed base64":   {"file.txt", "bad*", "base64", nil},
		"oversize":           {"file.txt", base64.StdEncoding.EncodeToString(make([]byte, maxAgentAttachmentWrite+1)), "350 KB", nil},
		"spoofed image":      {"image.png", base64.StdEncoding.EncodeToString([]byte("not a png")), "image data", nil},
		"mismatched image":   {"image.gif", valid, "image data", nil},
		"path":               {"../file.png", valid, "file name", nil},
		"windows path":       {`C:\secret.png`, valid, "file name", nil},
		"URL":                {"https://example.invalid/image.png", valid, "file name", nil},
		"unknown path field": {"file.png", valid, "base64", map[string]any{"path": "/tmp/file.png"}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			f, _, profile := agentAttachmentFixture(t, "before")
			input := map[string]any{"noteId": "n", "version": agentVersion(t, f), "name": tc.name, "data": tc.data}
			for key, value := range tc.extra {
				input[key] = value
			}
			out, err := f.svc.Dispatch(f.session, "add_attachment", input)
			require.Nil(t, out)
			require.ErrorContains(t, err, tc.want)
			assert.Equal(t, "before", f.lib.data.Notes[0].Body)
			assert.Empty(t, attachmentFiles(t, profile))
		})
	}
}

func TestAddAttachmentRejectsStaleWithoutCreatingAFile(t *testing.T) {
	f, _, profile := agentAttachmentFixture(t, "before")
	version := agentVersion(t, f)
	f.lib.data.Notes[0].Body = "changed elsewhere"
	_, err := f.svc.Dispatch(f.session, "add_attachment", map[string]any{
		"noteId": "n", "version": version, "name": "new.txt", "data": base64.StdEncoding.EncodeToString([]byte("new file")),
	})
	require.ErrorContains(t, err, "stale")
	assert.Equal(t, "changed elsewhere", f.lib.data.Notes[0].Body)
	assert.Empty(t, f.lib.data.Notes[0].Revisions)
	assert.Nil(t, f.lib.data.Notes[0].AgentUnread)
	assert.Empty(t, attachmentFiles(t, profile))
}

type failingAttachmentLibrary struct{ Library }

func (l failingAttachmentLibrary) Update(func(*domain.Library) error) error {
	return errors.New("storage failed without exposing content")
}

func TestAddAttachmentRollsBackAfterStorageFailure(t *testing.T) {
	for name, existing := range map[string]bool{"new file": false, "deduplicated file": true} {
		t.Run(name, func(t *testing.T) {
			f, store, profile := agentAttachmentFixture(t, "before")
			content := []byte("attachment data")
			var id string
			if existing {
				var err error
				id, _, err = store.Add("file.txt", content)
				require.NoError(t, err)
			}
			version := agentVersion(t, f)
			f.svc.library = failingAttachmentLibrary{Library: f.lib}
			_, err := f.svc.Dispatch(f.session, "add_attachment", map[string]any{"noteId": "n", "version": version, "name": "file.txt", "data": base64.StdEncoding.EncodeToString(content)})
			require.ErrorContains(t, err, "Could not access the attachment")
			assert.Equal(t, "before", f.lib.data.Notes[0].Body)
			if existing {
				got, err := store.Read(id)
				require.NoError(t, err)
				assert.Equal(t, content, got)
				assert.Len(t, attachmentFiles(t, profile), 1)
			} else {
				assert.Empty(t, attachmentFiles(t, profile))
			}
		})
	}
}

func TestAddAttachmentRollbackAndDirectWritePermissions(t *testing.T) {
	content := []byte("previously stored")
	encoded := base64.StdEncoding.EncodeToString(content)
	f, store, profile := agentAttachmentFixture(t, strings.Repeat("x", core.MaxBody))
	id, _, err := store.Add("file.txt", content)
	require.NoError(t, err)
	version := agentVersion(t, f)
	_, err = f.svc.Dispatch(f.session, "add_attachment", map[string]any{"noteId": "n", "version": version, "name": "file.txt", "data": encoded})
	require.Error(t, err)
	got, err := store.Read(id)
	require.NoError(t, err)
	assert.Equal(t, content, got)
	assert.Len(t, attachmentFiles(t, profile), 1)

	_, err = f.svc.Dispatch(f.session, "add_attachment", map[string]any{"noteId": "n", "version": version, "name": "fresh.txt", "data": base64.StdEncoding.EncodeToString([]byte("fresh"))})
	require.Error(t, err)
	assert.Len(t, attachmentFiles(t, profile), 1)
	assert.Len(t, f.lib.data.Notes[0].Body, core.MaxBody)

	f.configure(false, true)
	_, err = f.svc.Dispatch(f.session, "add_attachment", map[string]any{"noteId": "n", "version": version, "name": "file.txt", "data": encoded})
	require.ErrorContains(t, err, "Direct write is disabled")
}
