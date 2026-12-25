package wailsadapter

import (
	"context"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/markdown"
)

type (
	MarkdownAPI struct {
		usecases markdown.Usecases
		access   *profileAccess
	}

	RenderMarkdownRequest struct {
		Source string `json:"source"`
	}

	OutlineMarkdownRequest struct {
		Source string `json:"source"`
	}

	RenderNoteRequest struct {
		NoteID string `json:"noteId"`
		Source string `json:"source"`
	}
)

func NewMarkdownAPI(usecases markdown.Usecases) *MarkdownAPI {
	return newMarkdownAPI(usecases, &profileAccess{})
}

func newMarkdownAPI(usecases markdown.Usecases, access *profileAccess) *MarkdownAPI {
	return &MarkdownAPI{usecases: usecases, access: access}
}

func (a *MarkdownAPI) Render(request RenderMarkdownRequest) (*markdown.RenderOutput, error) {
	return respondOpen(a.access, func(ctx context.Context) (*markdown.RenderOutput, apperrors.ApplicationError) {
		return a.usecases.Render.Execute(ctx, markdown.RenderInput{Source: request.Source})
	})
}

func (a *MarkdownAPI) Outline(request OutlineMarkdownRequest) (*markdown.OutlineOutput, error) {
	return respondOpen(a.access, func(ctx context.Context) (*markdown.OutlineOutput, apperrors.ApplicationError) {
		return a.usecases.Outline.Execute(ctx, markdown.OutlineInput{Source: request.Source})
	})
}

func (a *MarkdownAPI) RenderNote(request RenderNoteRequest) (*markdown.RenderNoteOutput, error) {
	return respondOpen(a.access, func(ctx context.Context) (*markdown.RenderNoteOutput, apperrors.ApplicationError) {
		return a.usecases.RenderNote.Execute(ctx, markdown.RenderNoteInput{NoteID: request.NoteID, Source: request.Source})
	})
}
