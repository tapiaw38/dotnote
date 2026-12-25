package publish

import (
	"context"
	"errors"
	"strings"

	libraryRepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/adapters/integrations/github"
	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
)

const (
	secretKey      = "github-token"
	maxTokenLength = 512
	maxHTMLBytes   = 5 << 20
	htmlFile       = "dotnote.html"
	markdownFile   = "dotnote.md"
)

func isConnected(app *appcontext.Context) bool {
	token, err := app.Integrations.GitHubSecrets.Get(secretKey)
	return err == nil && strings.TrimSpace(token) != ""
}

func connectedToken(app *appcontext.Context) (string, apperrors.ApplicationError) {
	token, err := app.Integrations.GitHubSecrets.Get(secretKey)
	if err != nil || strings.TrimSpace(token) == "" {
		return "", apperrors.NewApplicationError(mappings.PublishNotConnectedError, err)
	}
	return strings.TrimSpace(token), nil
}

func activeNote(ctx context.Context, app *appcontext.Context, id string) (*domain.Note, apperrors.ApplicationError) {
	note, err := app.Repositories.Library.GetNote(ctx, libraryRepo.GetNoteFilterOptions{ID: id})
	if err != nil {
		return nil, apperrors.NewApplicationError(mappings.NoteGetQueryError, err)
	}
	if note == nil || note.Trashed() {
		return nil, apperrors.NewApplicationError(mappings.NoteGetNotFoundError, nil)
	}
	return note, nil
}

func setPublished(ctx context.Context, app *appcontext.Context, id string, published *domain.Published) apperrors.ApplicationError {
	err := app.Repositories.Library.UpdateLibrary(ctx, func(lib *domain.Library) (bool, error) {
		note := lib.NoteByID(id)
		if note == nil {
			return false, apperrors.NewApplicationError(mappings.NoteGetNotFoundError, nil)
		}
		note.Published = published
		return true, nil
	})
	return apperrors.Wrap(mappings.NoteUpdateSaveError, err)
}

func githubError(err error) apperrors.ApplicationError {
	var apiError *github.APIError
	switch {
	case errors.As(err, &apiError):
		return apperrors.NewApplicationError(mappings.PublishFailedError, err).WithMessage(apiError.Error())
	case errors.Is(err, github.ErrUnreachable):
		return apperrors.NewApplicationError(mappings.PublishUnreachableError, err)
	case errors.Is(err, github.ErrUnreadable):
		return apperrors.NewApplicationError(mappings.PublishUnreadableError, err)
	}
	return apperrors.Wrap(mappings.PublishFailedError, err)
}

func publicLink(result github.GistResult) string {
	raw := result.RawURLs[htmlFile]
	if strings.HasPrefix(raw, "https://") || strings.HasPrefix(raw, "http://") {
		return "https://htmlpreview.github.io/?" + raw
	}
	if result.HTMLURL != "" {
		return result.HTMLURL
	}
	return "https://gist.github.com/" + result.ID
}

func upload(ctx context.Context, app *appcontext.Context, token string, note domain.Note, gist github.Gist) (domain.Published, apperrors.ApplicationError) {
	previous := note.Published
	if previous == nil || previous.GistID == "" {
		result, err := app.Integrations.GitHub.CreateGist(ctx, token, gist)
		if err != nil {
			return domain.Published{}, githubError(err)
		}
		return domain.Published{GistID: result.ID, URL: publicLink(result)}, nil
	}
	result, err := app.Integrations.GitHub.UpdateGist(ctx, token, previous.GistID, gist)
	if github.IsNotFound(err) {
		return domain.Published{}, apperrors.NewApplicationError(mappings.PublishGistGoneError, err)
	}
	if err != nil {
		return domain.Published{}, githubError(err)
	}
	published := domain.Published{GistID: previous.GistID, URL: publicLink(result)}
	if result.ID != "" {
		published.GistID = result.ID
	}
	if result.RawURLs == nil && previous.URL != "" {
		published.URL = previous.URL
	}
	return published, nil
}
