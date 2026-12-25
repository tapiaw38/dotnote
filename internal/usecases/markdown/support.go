package markdown

import (
	"net/url"

	"dotnote/internal/adapters/markdown"
	"dotnote/internal/platform/appcontext"
)

func linkedImageResolver(app *appcontext.Context, noteID string) markdown.ImageResolver {
	if app.FolderSync == nil {
		return func(string) (string, bool) { return "", false }
	}
	images := app.FolderSync.NoteImages(noteID)
	return func(dest string) (string, bool) {
		image, err := images(dest, true)
		if err != nil {
			return "", false
		}
		query := url.Values{"note": {noteID}, "src": {dest}, "v": {image.Version}}
		return "/linked-media?" + query.Encode(), true
	}
}
