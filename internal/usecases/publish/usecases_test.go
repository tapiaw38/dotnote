package publish_test

import (
	"context"
	"errors"
	"testing"

	"dotnote/internal/adapters/datasources/repositories"
	libraryMocks "dotnote/internal/adapters/datasources/repositories/library/mocks"
	"dotnote/internal/adapters/integrations"
	"dotnote/internal/adapters/integrations/github"
	githubMocks "dotnote/internal/adapters/integrations/github/mocks"
	secretMocks "dotnote/internal/adapters/integrations/keyring/mocks"
	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/publish"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

type publishMocks struct {
	library *libraryMocks.MockRepository
	github  *githubMocks.MockClient
	secrets *secretMocks.MockSecrets
}

func TestUsecases_Errors(t *testing.T) {
	ctx := context.Background()
	failure := errors.New("failed")
	published := &domain.Note{ID: "n", Published: &domain.Published{GistID: "g"}}
	connected := func(m publishMocks) { m.secrets.EXPECT().Get("github-token").Return("token", nil) }
	publishNote := func(u publish.Usecases) apperrors.ApplicationError {
		_, err := u.Publish.Execute(ctx, publish.PublishInput{NoteID: "n", HTML: "<p></p>"})
		return err
	}
	tests := map[string]struct {
		prepare func(publishMocks)
		execute func(publish.Usecases) apperrors.ApplicationError
		code    string
	}{
		"when the token has spaces": {
			prepare: func(publishMocks) {},
			execute: func(u publish.Usecases) apperrors.ApplicationError {
				_, err := u.Connect.Execute(ctx, publish.ConnectInput{Token: "a b"})
				return err
			},
			code: "publish:token:invalid",
		},
		"when the keyring cannot delete": {
			prepare: func(m publishMocks) { m.secrets.EXPECT().Delete("github-token").Return(failure) },
			execute: func(u publish.Usecases) apperrors.ApplicationError {
				_, err := u.Disconnect.Execute(ctx, publish.DisconnectInput{})
				return err
			},
			code: "publish:disconnect:internal",
		},
		"when GitHub is not connected": {
			prepare: func(m publishMocks) { m.secrets.EXPECT().Get("github-token").Return("", failure) },
			execute: publishNote,
			code:    "publish:connection:forbidden",
		},
		"when the gist is gone": {
			prepare: func(m publishMocks) {
				connected(m)
				m.library.EXPECT().GetNote(gomock.Any(), gomock.Any()).Return(published, nil)
				m.github.EXPECT().UpdateGist(gomock.Any(), "token", "g", gomock.Any()).Return(github.GistResult{}, &github.APIError{Status: 404})
			},
			execute: publishNote,
			code:    "publish:gist:not-found",
		},
		"when unpublishing a private note": {
			prepare: func(m publishMocks) {
				connected(m)
				m.library.EXPECT().GetNote(gomock.Any(), gomock.Any()).Return(&domain.Note{ID: "n"}, nil)
			},
			execute: func(u publish.Usecases) apperrors.ApplicationError {
				_, err := u.Unpublish.Execute(ctx, publish.UnpublishInput{NoteID: "n"})
				return err
			},
			code: "publish:state:conflict",
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			m := publishMocks{libraryMocks.NewMockRepository(ctrl), githubMocks.NewMockClient(ctrl), secretMocks.NewMockSecrets(ctrl)}
			tc.prepare(m)
			factory := appcontext.NewFactory(&repositories.Repositories{Library: m.library}, &integrations.Integrations{GitHub: m.github, GitHubSecrets: m.secrets}, appcontext.Config{})

			err := tc.execute(publish.NewUsecases(factory))

			if assert.NotNil(t, err) {
				assert.Equal(t, tc.code, err.Code())
			}
		})
	}
}
