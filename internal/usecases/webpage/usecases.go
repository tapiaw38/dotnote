package webpage

import "dotnote/internal/platform/appcontext"

type Usecases struct {
	GetPageTitle     GetPageTitleUsecase
	GetGitHubSnippet GetGitHubSnippetUsecase
}

func NewUsecases(contextFactory appcontext.Factory) Usecases {
	return Usecases{
		GetPageTitle:     NewGetPageTitleUsecase(contextFactory),
		GetGitHubSnippet: NewGetGitHubSnippetUsecase(contextFactory),
	}
}
