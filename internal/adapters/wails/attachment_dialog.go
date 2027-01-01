//go:build !android && !ios

package wailsadapter

import (
	"context"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/usecases/attachments"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

func (a *AttachmentAPI) SaveAttachment(request SaveAttachmentRequest) (*attachments.SaveAttachmentOutput, error) {
	return respond(a.access, func(ctx context.Context) (*attachments.SaveAttachmentOutput, apperrors.ApplicationError) {
		return a.usecases.SaveAttachment.Execute(ctx, attachments.SaveAttachmentInput{URI: request.URI, Name: request.Name, ChoosePath: a.chooseSavePath})
	})
}

func (a *AttachmentAPI) PickAttachment() (*attachments.AttachFileOutput, error) {
	return respond(a.access, func(ctx context.Context) (*attachments.AttachFileOutput, apperrors.ApplicationError) {
		if a.access.ctx == nil {
			return nil, apperrors.NewApplicationError(mappings.DesktopNotReadyError, nil)
		}
		path, err := runtime.OpenFileDialog(a.access.ctx, runtime.OpenDialogOptions{Title: "Attach file"})
		if err != nil {
			return nil, apperrors.NewApplicationError(mappings.AttachmentFileReadError, err)
		}
		if path == "" {
			return &attachments.AttachFileOutput{}, nil
		}
		return a.usecases.AttachFile.Execute(ctx, attachments.AttachFileInput{Path: path})
	})
}

func (a *AttachmentAPI) chooseSavePath(defaultName string) (string, error) {
	if a.access.ctx == nil {
		return "", apperrors.NewApplicationError(mappings.DesktopNotReadyError, nil)
	}
	return runtime.SaveFileDialog(a.access.ctx, runtime.SaveDialogOptions{Title: "Save attachment", DefaultFilename: defaultName})
}

func (a *AttachmentAPI) start(ctx context.Context) {
	runtime.OnFileDrop(ctx, func(_, _ int, paths []string) { runtime.EventsEmit(ctx, "dotnote:file-drop", paths) })
}
