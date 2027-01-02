package attachments

import (
	"context"
	"path/filepath"
	"strings"

	attachmentsRepo "dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/platform/appcontext"
)

func resolveSaved(app *appcontext.Context, id string) (string, bool, error) {
	if app == nil || app.Repositories == nil || app.Repositories.Attachments == nil || app.Repositories.Library == nil {
		return id, false, nil
	}
	return attachmentsRepo.ResolveCited(app.Repositories.Attachments, func(sourceID string) (string, bool, error) {
		if app.Repositories.Library == nil {
			return "", false, nil
		}
		return app.Repositories.Library.AttachmentAlias(context.Background(), sourceID)
	}, id)
}

func replaceExtension(name, real string) string {
	ext := filepath.Ext(real)
	if ext == "" {
		return name
	}
	return strings.TrimSuffix(name, filepath.Ext(name)) + ext
}
