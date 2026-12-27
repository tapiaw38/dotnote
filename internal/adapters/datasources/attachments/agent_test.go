package attachments

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"
	"time"

	"dotnote/internal/domain"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAddWithCommitRollsBackOnlyNewFiles(t *testing.T) {
	store := New(t.TempDir())
	failure := errors.New("commit failed")
	var created string
	_, _, err := store.AddWithCommit("fresh.txt", []byte("fresh"), func(id, _ string) error {
		created = id
		return failure
	})
	require.ErrorIs(t, err, failure)
	_, err = store.Read(created)
	require.Error(t, err)

	id, _, err := store.Add("existing.txt", []byte("existing"))
	require.NoError(t, err)
	_, _, err = store.AddWithCommit("other.txt", []byte("existing"), func(got, _ string) error {
		require.Equal(t, id, got)
		return failure
	})
	require.ErrorIs(t, err, failure)
	data, err := store.Read(id)
	require.NoError(t, err)
	assert.Equal(t, []byte("existing"), data)
}

func TestAddWithCommitSerializesDeduplicatedWriters(t *testing.T) {
	store := New(t.TempDir())
	entered := make(chan struct{})
	release := make(chan struct{})
	firstDone := make(chan error, 1)
	secondDone := make(chan string, 1)
	go func() {
		_, _, err := store.AddWithCommit("same.txt", []byte("shared"), func(_, _ string) error {
			close(entered)
			<-release
			return errors.New("reject")
		})
		firstDone <- err
	}()
	<-entered
	go func() {
		id, _, err := store.Add("same.txt", []byte("shared"))
		if err != nil {
			secondDone <- ""
			return
		}
		secondDone <- id
	}()
	select {
	case <-secondDone:
		t.Fatal("a concurrent writer completed before rollback")
	case <-time.After(30 * time.Millisecond):
	}
	close(release)
	require.Error(t, <-firstDone)
	id := <-secondDone
	require.NotEmpty(t, id)
	data, err := store.Read(id)
	require.NoError(t, err)
	assert.Equal(t, []byte("shared"), data)
}

func TestReferenceNameRequiresAnActualAttachmentLink(t *testing.T) {
	store := New(t.TempDir())
	id, _, err := store.Add("a.txt", []byte("text"))
	require.NoError(t, err)
	reference := (domain.Attachment{ID: id, Name: "report [draft].txt"}).MarkdownReference()
	tests := map[string]struct {
		body  string
		found bool
		name  string
	}{
		"reference":        {"prefix " + reference, true, "report [draft].txt"},
		"inline code":      {"`" + reference + "`", false, ""},
		"fenced code":      {"```md\n" + reference + "\n```", false, ""},
		"plain identifier": {"dotnote-asset:" + id, false, ""},
		"other attachment": {strings.Replace(reference, id, strings.Repeat("a", 64)+".txt", 1), false, ""},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			got, found := store.ReferenceName(tc.body, id)
			assert.Equal(t, tc.found, found)
			assert.Equal(t, tc.name, got)
		})
	}
}

func TestMatchesImageExtension(t *testing.T) {
	store := New(t.TempDir())
	pixel := image.NewRGBA(image.Rect(0, 0, 1, 1))
	pixel.Set(0, 0, color.RGBA{R: 255, A: 255})
	encode := func(write func(*bytes.Buffer) error) []byte {
		var out bytes.Buffer
		require.NoError(t, write(&out))
		return out.Bytes()
	}
	pngData := encode(func(out *bytes.Buffer) error { return png.Encode(out, pixel) })
	jpegData := encode(func(out *bytes.Buffer) error { return jpeg.Encode(out, pixel, nil) })
	gifData := encode(func(out *bytes.Buffer) error { return gif.Encode(out, pixel, nil) })
	webpData, err := base64.StdEncoding.DecodeString("UklGRjwAAABXRUJQVlA4IDAAAADQAQCdASoBAAEAAgA0JaACdLoB+AADsAD+8MQL/yC5YXXI1/8gP+QH/ID/+PIAAAA=")
	require.NoError(t, err)
	tests := map[string]struct {
		name string
		data []byte
		want bool
	}{
		"png":                         {"x.png", pngData, true},
		"jpeg alias":                  {"x.jpeg", jpegData, true},
		"gif":                         {"x.gif", gifData, true},
		"webp":                        {"x.webp", webpData, true},
		"png masquerading as jpeg":    {"x.jpeg", pngData, false},
		"text masquerading as png":    {"x.png", []byte("not an image"), false},
		"truncated png header":        {"x.png", pngData[:24], false},
		"image with a text extension": {"x.txt", pngData, false},
		"ordinary file":               {"x.txt", []byte("text"), true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, store.MatchesImageExtension(tc.name, tc.data))
		})
	}
}
