package wailsadapter

import (
	"context"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/webpage"
)

type WebPageAPI struct {
	usecases webpage.Usecases
	access   *profileAccess
}

func NewWebPageAPI(usecases webpage.Usecases) *WebPageAPI {
	return newWebPageAPI(usecases, &profileAccess{})
}

func newWebPageAPI(usecases webpage.Usecases, access *profileAccess) *WebPageAPI {
	return &WebPageAPI{usecases: usecases, access: access}
}

func (a *WebPageAPI) PageTitle(request PageTitleRequest) (*webpage.GetPageTitleOutput, error) {
	return respond(a.access, func(ctx context.Context) (*webpage.GetPageTitleOutput, apperrors.ApplicationError) {
		return a.usecases.GetPageTitle.Execute(ctx, webpage.GetPageTitleInput{URL: request.URL})
	})
}

func (a *WebPageAPI) GitHubSnippet(request GitHubSnippetRequest) (*webpage.GetGitHubSnippetOutput, error) {
	return respond(a.access, func(ctx context.Context) (*webpage.GetGitHubSnippetOutput, apperrors.ApplicationError) {
		return a.usecases.GetGitHubSnippet.Execute(ctx, webpage.GetGitHubSnippetInput{URL: request.URL})
	})
}
