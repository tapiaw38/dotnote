package wailsadapter

import (
	"context"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/usecases/attachments"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type (
	AttachmentAPI struct {
		usecases attachments.Usecases
		access   *profileAccess
	}

	AddAttachmentRequest struct {
		Name string `json:"name"`
		Data []byte `json:"data"`
	}

	AttachFileRequest struct {
		Path string `json:"path"`
	}

	SaveAttachmentRequest struct {
		URI  string `json:"uri"`
		Name string `json:"name"`
	}
)

func NewAttachmentAPI(usecases attachments.Usecases) *AttachmentAPI {
	return newAttachmentAPI(usecases, &profileAccess{})
}

func newAttachmentAPI(usecases attachments.Usecases, access *profileAccess) *AttachmentAPI {
	return &AttachmentAPI{usecases: usecases, access: access}
}

func (a *AttachmentAPI) AddAttachment(request AddAttachmentRequest) (*attachments.AddAttachmentOutput, error) {
	return respond(a.access, func(ctx context.Context) (*attachments.AddAttachmentOutput, apperrors.ApplicationError) {
		return a.usecases.AddAttachment.Execute(ctx, attachments.AddAttachmentInput{Name: request.Name, Content: request.Data})
	})
}

func (a *AttachmentAPI) AttachFile(request AttachFileRequest) (*attachments.AttachFileOutput, error) {
	return respond(a.access, func(ctx context.Context) (*attachments.AttachFileOutput, apperrors.ApplicationError) {
		return a.usecases.AttachFile.Execute(ctx, attachments.AttachFileInput{Path: request.Path})
	})
}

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
