package foldersync_test

import (
	"context"
	"errors"
	"testing"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/usecases/foldersync"
	"dotnote/internal/usecases/foldersync/engine"
	"dotnote/internal/usecases/foldersync/engine/mocks"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestUsecases_Errors(t *testing.T) {
	ctx := context.Background()
	failure := errors.New("/home/u/project: permission denied")
	notLinked := apperrors.NewApplicationError(mappings.FolderSyncNotLinkedError, nil)
	tests := map[string]struct {
		prepare func(*mocks.MockEngine)
		execute func(foldersync.Usecases) apperrors.ApplicationError
		code    string
	}{
		"enable": {
			prepare: func(e *mocks.MockEngine) { e.EXPECT().Enable("/f", "b", nil).Return(nil, failure) },
			execute: func(u foldersync.Usecases) apperrors.ApplicationError {
				_, err := u.Enable.Execute(ctx, foldersync.EnableInput{Folder: "/f", NotebookID: "b"})
				return err
			},
			code: "foldersync:operation:internal",
		},
		"disable": {
			prepare: func(e *mocks.MockEngine) { e.EXPECT().Disable("b").Return(nil, notLinked) },
			execute: func(u foldersync.Usecases) apperrors.ApplicationError {
				_, err := u.Disable.Execute(ctx, foldersync.DisableInput{NotebookID: "b"})
				return err
			},
			code: "foldersync:link:not-found",
		},
		"recreate a file of a paused link": {
			prepare: func(e *mocks.MockEngine) {
				e.EXPECT().RecreateFile("b", "n").Return(nil, &engine.PausedError{NotebookID: "b"})
			},
			execute: func(u foldersync.Usecases) apperrors.ApplicationError {
				_, err := u.RecreateFile.Execute(ctx, foldersync.RecreateFileInput{NotebookID: "b", NoteID: "n"})
				return err
			},
			code: "foldersync:paused:locked",
		},
		"skip note": {
			prepare: func(e *mocks.MockEngine) { e.EXPECT().SkipNote("b", "n").Return(nil, notLinked) },
			execute: func(u foldersync.Usecases) apperrors.ApplicationError {
				_, err := u.SkipNote.Execute(ctx, foldersync.SkipNoteInput{NotebookID: "b", NoteID: "n"})
				return err
			},
			code: "foldersync:link:not-found",
		},
		"check relink": {
			prepare: func(e *mocks.MockEngine) {
				e.EXPECT().CheckRelink(engine.RelinkRequest{NotebookID: "b", Folder: "/f"}).Return(engine.RelinkPreview{}, notLinked)
			},
			execute: func(u foldersync.Usecases) apperrors.ApplicationError {
				_, err := u.CheckRelink.Execute(ctx, foldersync.CheckRelinkInput{NotebookID: "b", Folder: "/f"})
				return err
			},
			code: "foldersync:link:not-found",
		},
		"relink": {
			prepare: func(e *mocks.MockEngine) {
				e.EXPECT().Relink(engine.RelinkRequest{NotebookID: "b", Folder: "/f"}, gomock.Nil()).Return(engine.LinkResult{}, failure)
			},
			execute: func(u foldersync.Usecases) apperrors.ApplicationError {
				_, err := u.Relink.Execute(ctx, foldersync.RelinkInput{NotebookID: "b", Folder: "/f"})
				return err
			},
			code: "foldersync:operation:internal",
		},
		"suggest": {
			prepare: func(e *mocks.MockEngine) { e.EXPECT().Suggest("b").Return(nil, notLinked) },
			execute: func(u foldersync.Usecases) apperrors.ApplicationError {
				_, err := u.Suggest.Execute(ctx, foldersync.SuggestInput{NotebookID: "b"})
				return err
			},
			code: "foldersync:link:not-found",
		},
		"sync now": {
			prepare: func(e *mocks.MockEngine) { e.EXPECT().SyncNow().Return(failure) },
			execute: func(u foldersync.Usecases) apperrors.ApplicationError {
				_, err := u.SyncNow.Execute(ctx, foldersync.SyncNowInput{})
				return err
			},
			code: "foldersync:operation:internal",
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			mock := mocks.NewMockEngine(gomock.NewController(t))
			tc.prepare(mock)
			factory := appcontext.NewFactory(nil, nil, appcontext.Config{}, appcontext.WithFolderSync(mock))

			err := tc.execute(foldersync.NewUsecases(factory))

			if assert.NotNil(t, err) {
				assert.Equal(t, tc.code, err.Code())
				assert.NotContains(t, err.Message(), "/home/")
			}
		})
	}
}
