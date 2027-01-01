package wailsadapter

import (
	"context"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/attachments"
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
