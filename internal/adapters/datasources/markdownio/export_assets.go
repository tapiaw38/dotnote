package markdownio

import (
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"dotnote/internal/adapters/markdown"
	"dotnote/internal/platform/fsutil"
)

type exportAssets struct {
	parent  string
	store   AttachmentReader
	written map[string]string
	missing map[string]bool
}

func (a *exportAssets) rewrite(body, noteDir string) (string, error) {
	return markdown.RewriteAttachmentURLs(body, func(id string) (string, error) {
		if a.store == nil {
			return "dotnote-asset:" + id, nil
		}
		file, ok := a.written[id]
		if !ok && !a.missing[id] {
			real := id
			if resolver, ok := a.store.(interface {
				Resolve(string) (string, bool, error)
			}); ok {
				resolved, _, resolveErr := resolver.Resolve(id)
				if resolveErr != nil {
					return "", resolveErr
				}
				real = resolved
			}
			data, err := a.store.Read(real)
			if err != nil {
				if errors.Is(err, os.ErrNotExist) {
					a.missing[id] = true
					return "dotnote-asset:" + id, nil
				}
				return "", err
			}
			if a.parent == "" {
				folder, err := os.MkdirTemp(filepath.Dir(noteDir), "Dotnote Attachments ")
				if err != nil {
					return "", err
				}
				a.parent = folder
			}
			file = filepath.Join(a.parent, real)
			if err := fsutil.WriteFile(file, data); err != nil {
				return "", err
			}
			a.written[id] = file
		}
		if a.missing[id] {
			return "dotnote-asset:" + id, nil
		}
		relative, err := filepath.Rel(noteDir, file)
		if err != nil {
			return "", err
		}
		segments := strings.Split(filepath.ToSlash(relative), "/")
		for i := range segments {
			segments[i] = url.PathEscape(segments[i])
		}
		return strings.Join(segments, "/"), nil
	})
}
