package backups_test

import (
	"context"
	"errors"
	"testing"

	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/backups"
	"dotnote/internal/usecases/backups/engine"
	"dotnote/internal/usecases/backups/engine/mocks"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestUsecases(t *testing.T) {
	ctx := context.Background()
	failure := errors.New("/home/u/backup: denied")
	tests := map[string]struct {
		prepare func(*mocks.MockEngine)
		execute func(backups.Usecases) apperrors.ApplicationError
		code    string
	}{
		"create": {
			prepare: func(e *mocks.MockEngine) { e.EXPECT().Create(gomock.Any(), "p", true).Return(failure) },
			execute: func(u backups.Usecases) apperrors.ApplicationError {
				_, err := u.CreateBackup.Execute(ctx, backups.CreateBackupInput{Path: "p", Replace: true})
				return err
			},
			code: "backup:create:internal",
		},
		"read": {
			prepare: func(e *mocks.MockEngine) { e.EXPECT().Read(gomock.Any(), "p").Return(nil, failure) },
			execute: func(u backups.Usecases) apperrors.ApplicationError {
				_, err := u.ReadBackup.Execute(ctx, backups.ReadBackupInput{Path: "p"})
				return err
			},
			code: "backup:read:internal",
		},
		"restore notifies the scheduler": {
			prepare: func(e *mocks.MockEngine) {
				e.EXPECT().Restore(gomock.Any(), "p", "profile").Return("recovery", nil)
				e.EXPECT().Restored()
			},
			execute: func(u backups.Usecases) apperrors.ApplicationError {
				_, err := u.RestoreBackup.Execute(ctx, backups.RestoreBackupInput{Path: "p"})
				return err
			},
		},
		"apply": {
			prepare: func(e *mocks.MockEngine) { e.EXPECT().Apply("f").Return(engine.AutomaticStatus{}, failure) },
			execute: func(u backups.Usecases) apperrors.ApplicationError {
				_, err := u.ApplyAutomaticBackup.Execute(ctx, backups.ApplyAutomaticBackupInput{Folder: "f"})
				return err
			},
			code: "backup:automatic:internal",
		},
		"disable": {
			prepare: func(e *mocks.MockEngine) { e.EXPECT().Disable().Return(engine.AutomaticStatus{}, failure) },
			execute: func(u backups.Usecases) apperrors.ApplicationError {
				_, err := u.DisableAutomaticBackup.Execute(ctx, backups.DisableAutomaticBackupInput{})
				return err
			},
			code: "backup:automatic:internal",
		},
		"get and run now": {
			prepare: func(e *mocks.MockEngine) {
				e.EXPECT().Get().Return(engine.AutomaticStatus{})
				e.EXPECT().Now().Return(engine.AutomaticStatus{})
			},
			execute: func(u backups.Usecases) apperrors.ApplicationError {
				if _, err := u.GetAutomaticBackup.Execute(ctx, backups.GetAutomaticBackupInput{}); err != nil {
					return err
				}
				_, err := u.RunAutomaticBackup.Execute(ctx, backups.RunAutomaticBackupInput{})
				return err
			},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			mock := mocks.NewMockEngine(gomock.NewController(t))
			tc.prepare(mock)
			factory := appcontext.NewFactory(nil, nil, appcontext.Config{ProfileDir: "profile"}, appcontext.WithBackups(mock))

			err := tc.execute(backups.NewUsecases(factory))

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
