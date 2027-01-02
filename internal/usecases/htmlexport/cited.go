package htmlexport

import (
	"context"

	"dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/platform/appcontext"
)

type citedAttachments struct {
	app *appcontext.Context
}

func citedReader(app *appcontext.Context) AttachmentReader {
	if app == nil || app.Repositories == nil || app.Repositories.Attachments == nil {
		return nil
	}
	return citedAttachments{app: app}
}

func (c citedAttachments) Resolve(id string) (string, bool, error) {
	return attachments.ResolveCited(c.app.Repositories.Attachments, c.lookup, id)
}

func (c citedAttachments) Read(id string) ([]byte, error) {
	return c.app.Repositories.Attachments.Read(id)
}

func (c citedAttachments) lookup(sourceID string) (string, bool, error) {
	if c.app.Repositories.Library == nil {
		return "", false, nil
	}
	return c.app.Repositories.Library.AttachmentAlias(context.Background(), sourceID)
}
