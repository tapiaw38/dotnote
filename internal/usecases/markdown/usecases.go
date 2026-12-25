package markdown

import "dotnote/internal/platform/appcontext"

type Usecases struct {
	Render     RenderUsecase
	Outline    OutlineUsecase
	RenderNote RenderNoteUsecase
}

func NewUsecases(contextFactory appcontext.Factory) Usecases {
	return Usecases{
		Render:     NewRenderUsecase(contextFactory),
		Outline:    NewOutlineUsecase(contextFactory),
		RenderNote: NewRenderNoteUsecase(contextFactory),
	}
}
