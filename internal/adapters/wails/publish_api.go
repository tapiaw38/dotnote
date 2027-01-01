//go:build !android && !ios

package wailsadapter

import (
	"context"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/publish"
)

type (
	PublishAPI struct {
		usecases publish.Usecases
		access   *profileAccess
	}

	ConnectGitHubRequest struct {
		Token string `json:"token"`
	}

	PublishNoteRequest struct {
		NoteID string `json:"noteId"`
		HTML   string `json:"html"`
	}

	UnpublishNoteRequest struct {
		NoteID string `json:"noteId"`
	}
)

func NewPublishAPI(usecases publish.Usecases) *PublishAPI {
	return newPublishAPI(usecases, &profileAccess{})
}

func newPublishAPI(usecases publish.Usecases, access *profileAccess) *PublishAPI {
	return &PublishAPI{usecases: usecases, access: access}
}

func (a *PublishAPI) State() (*publish.GetStateOutput, error) {
	return respond(a.access, func(ctx context.Context) (*publish.GetStateOutput, apperrors.ApplicationError) {
		return a.usecases.GetState.Execute(ctx, publish.GetStateInput{})
	})
}

func (a *PublishAPI) Connect(request ConnectGitHubRequest) (*publish.ConnectOutput, error) {
	return respond(a.access, func(ctx context.Context) (*publish.ConnectOutput, apperrors.ApplicationError) {
		return a.usecases.Connect.Execute(ctx, publish.ConnectInput{Token: request.Token})
	})
}

func (a *PublishAPI) Disconnect() (*publish.DisconnectOutput, error) {
	return respond(a.access, func(ctx context.Context) (*publish.DisconnectOutput, apperrors.ApplicationError) {
		return a.usecases.Disconnect.Execute(ctx, publish.DisconnectInput{})
	})
}

func (a *PublishAPI) Publish(request PublishNoteRequest) (*publish.PublishOutput, error) {
	return respond(a.access, func(ctx context.Context) (*publish.PublishOutput, apperrors.ApplicationError) {
		return a.usecases.Publish.Execute(ctx, publish.PublishInput{NoteID: request.NoteID, HTML: request.HTML})
	})
}

func (a *PublishAPI) Unpublish(request UnpublishNoteRequest) (*publish.UnpublishOutput, error) {
	return respond(a.access, func(ctx context.Context) (*publish.UnpublishOutput, apperrors.ApplicationError) {
		return a.usecases.Unpublish.Execute(ctx, publish.UnpublishInput{NoteID: request.NoteID})
	})
}
