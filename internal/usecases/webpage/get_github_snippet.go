package webpage

import (
	"context"
	"errors"

	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

//go:generate mockgen -source=get_github_snippet.go -destination=mocks/get_github_snippet_mock.go -package=mocks

type (
	GetGitHubSnippetUsecase interface {
		Execute(context.Context, GetGitHubSnippetInput) (*GetGitHubSnippetOutput, apperrors.ApplicationError)
	}

	getGitHubSnippetUsecase struct {
		contextFactory appcontext.Factory
	}

	GetGitHubSnippetInput struct {
		URL string
	}

	GetGitHubSnippetOutput struct {
		Data SnippetOutputData `json:"data"`
	}
)

func NewGetGitHubSnippetUsecase(contextFactory appcontext.Factory) GetGitHubSnippetUsecase {
	return &getGitHubSnippetUsecase{contextFactory: contextFactory}
}

func (u *getGitHubSnippetUsecase) Execute(ctx context.Context, input GetGitHubSnippetInput) (*GetGitHubSnippetOutput, apperrors.ApplicationError) {
	link, err := domain.ParseGitHubFileLink(input.URL)
	if err != nil {
		return nil, apperrors.NewApplicationError(mappings.WebPageFileLinkInvalidError, err)
	}
	if err := link.Validate(); err != nil {
		return nil, apperrors.NewApplicationError(mappings.WebPageLineRangeError, err)
	}
	file, err := u.contextFactory().Integrations.Web.File(ctx, link.RawURL())
	if err != nil {
		return nil, requestError(err, mappings.WebPageFileMissingError)
	}
	snippet, err := link.Snippet(file)
	if errors.Is(err, domain.ErrSnippetNotText) {
		return nil, apperrors.NewApplicationError(mappings.WebPageFileNotTextError, err)
	}
	if err != nil {
		return nil, apperrors.NewApplicationError(mappings.WebPageLineRangeError, err)
	}
	return &GetGitHubSnippetOutput{Data: toSnippetOutputData(snippet)}, nil
}
