package profiledata_test

import (
	"context"
	"errors"
	"testing"

	"dotnote/internal/adapters/datasources/profilefiles/mocks"
	"dotnote/internal/adapters/datasources/repositories"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/profiledata"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestUsecases(t *testing.T) {
	failure := errors.New("disk failed")
	ctx := context.Background()
	tests := map[string]struct {
		prepare func(*mocks.MockRepository)
		execute func(profiledata.Usecases) apperrors.ApplicationError
		code    string
	}{
		"when settings cannot be read": {
			prepare: func(r *mocks.MockRepository) { r.EXPECT().Read("workspace-settings.json").Return(nil, failure) },
			execute: func(u profiledata.Usecases) apperrors.ApplicationError {
				_, err := u.GetWorkspaceSettings.Execute(ctx, profiledata.GetWorkspaceSettingsInput{})
				return err
			},
			code: "profile:read:internal",
		},
		"when the font list is invalid": {
			prepare: func(r *mocks.MockRepository) { r.EXPECT().Read("workspace-settings.json").Return(nil, nil) },
			execute: func(u profiledata.Usecases) apperrors.ApplicationError {
				_, err := u.UpdateWorkspaceSettings.Execute(ctx, profiledata.UpdateWorkspaceSettingsInput{Patch: map[string]any{"fontFamily": "bad,"}})
				return err
			},
			code: "profile:font:invalid",
		},
		"when UI state is corrupt": {
			prepare: func(r *mocks.MockRepository) { r.EXPECT().Read("ui-state.json").Return([]byte("broken"), nil) },
			execute: func(u profiledata.Usecases) apperrors.ApplicationError {
				_, err := u.GetUIState.Execute(ctx, profiledata.GetUIStateInput{})
				return err
			},
			code: "profile:read:internal",
		},
		"when UI state cannot be written": {
			prepare: func(r *mocks.MockRepository) {
				r.EXPECT().Read("ui-state.json").Return([]byte(`{"a":1}`), nil)
				r.EXPECT().Write("ui-state.json", []byte("{\n  \"a\": 1,\n  \"b\": 2\n}\n")).Return(failure)
			},
			execute: func(u profiledata.Usecases) apperrors.ApplicationError {
				_, err := u.UpdateUIState.Execute(ctx, profiledata.UpdateUIStateInput{Patch: map[string]any{"b": 2}})
				return err
			},
			code: "profile:write:internal",
		},
		"when a completed step is repeated": {
			prepare: func(r *mocks.MockRepository) {
				r.EXPECT().Read("onboarding.json").Return([]byte(`{"hidden":false,"completed":["note"]}`), nil)
				r.EXPECT().Write("onboarding.json", []byte(`{"hidden":false,"completed":["note"]}`)).Return(nil)
			},
			execute: func(u profiledata.Usecases) apperrors.ApplicationError {
				_, err := u.UpdateOnboarding.Execute(ctx, profiledata.UpdateOnboardingInput{Complete: "note"})
				return err
			},
		},
		"when onboarding cannot be read": {
			prepare: func(r *mocks.MockRepository) { r.EXPECT().Read("onboarding.json").Return(nil, failure) },
			execute: func(u profiledata.Usecases) apperrors.ApplicationError {
				_, err := u.GetOnboarding.Execute(ctx, profiledata.GetOnboardingInput{})
				return err
			},
			code: "profile:read:internal",
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			repository := mocks.NewMockRepository(gomock.NewController(t))
			tc.prepare(repository)
			factory := appcontext.NewFactory(&repositories.Repositories{Profile: repository}, nil, appcontext.Config{})

			err := tc.execute(profiledata.NewUsecases(factory))

			if tc.code == "" {
				assert.Nil(t, err)
				return
			}
			if assert.NotNil(t, err) {
				assert.Equal(t, tc.code, err.Code())
			}
		})
	}
}
