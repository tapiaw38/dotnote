package aiassistant_test

import (
	"context"
	"errors"
	"testing"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/usecases/aiassistant"
	"dotnote/internal/usecases/aiassistant/engine"
	"dotnote/internal/usecases/aiassistant/engine/mocks"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestUsecases(t *testing.T) {
	ctx := context.Background()
	busy := apperrors.NewApplicationError(mappings.AIBusyError, nil)
	failure := errors.New("failed")
	tests := map[string]struct {
		prepare func(*mocks.MockEngine)
		execute func(aiassistant.Usecases) apperrors.ApplicationError
		code    string
	}{
		"get": {
			prepare: func(e *mocks.MockEngine) { e.EXPECT().Get().Return(engine.State{}) },
			execute: func(u aiassistant.Usecases) apperrors.ApplicationError {
				_, err := u.GetState.Execute(ctx, aiassistant.GetStateInput{})
				return err
			},
		},
		"save": {
			prepare: func(e *mocks.MockEngine) {
				e.EXPECT().Save(engine.SaveInput{Model: "m"}).Return(engine.State{}, failure)
			},
			execute: func(u aiassistant.Usecases) apperrors.ApplicationError {
				_, err := u.Save.Execute(ctx, aiassistant.SaveInput{Model: "m"})
				return err
			},
			code: "ai:operation:internal",
		},
		"remove": {
			prepare: func(e *mocks.MockEngine) { e.EXPECT().Remove("p").Return(engine.State{}, failure) },
			execute: func(u aiassistant.Usecases) apperrors.ApplicationError {
				_, err := u.Remove.Execute(ctx, aiassistant.RemoveInput{ProviderID: "p"})
				return err
			},
			code: "ai:operation:internal",
		},
		"set suggestions": {
			prepare: func(e *mocks.MockEngine) { e.EXPECT().SetSuggestions(true).Return(engine.State{}, busy) },
			execute: func(u aiassistant.Usecases) apperrors.ApplicationError {
				_, err := u.SetSuggestions.Execute(ctx, aiassistant.SetSuggestionsInput{Enabled: true})
				return err
			},
			code: "ai:request:conflict",
		},
		"test provider": {
			prepare: func(e *mocks.MockEngine) { e.EXPECT().Test(gomock.Any(), "p").Return(busy) },
			execute: func(u aiassistant.Usecases) apperrors.ApplicationError {
				_, err := u.TestProvider.Execute(ctx, aiassistant.TestProviderInput{ProviderID: "p"})
				return err
			},
			code: "ai:request:conflict",
		},
		"rewrite": {
			prepare: func(e *mocks.MockEngine) { e.EXPECT().Rewrite(gomock.Any(), engine.RewriteInput{}).Return("", busy) },
			execute: func(u aiassistant.Usecases) apperrors.ApplicationError {
				_, err := u.Rewrite.Execute(ctx, aiassistant.RewriteInput{})
				return err
			},
			code: "ai:request:conflict",
		},
		"suggest and cancel": {
			prepare: func(e *mocks.MockEngine) {
				e.EXPECT().Suggest(engine.SuggestInput{ID: "s"}).Return("text")
				e.EXPECT().CancelSuggestion("s")
			},
			execute: func(u aiassistant.Usecases) apperrors.ApplicationError {
				if _, err := u.Suggest.Execute(ctx, aiassistant.SuggestInput{ID: "s"}); err != nil {
					return err
				}
				_, err := u.CancelSuggestion.Execute(ctx, aiassistant.CancelSuggestionInput{SuggestionID: "s"})
				return err
			},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			mock := mocks.NewMockEngine(gomock.NewController(t))
			tc.prepare(mock)

			err := tc.execute(aiassistant.NewUsecases(appcontext.NewFactory(nil, nil, appcontext.Config{}, appcontext.WithAI(mock))))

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
