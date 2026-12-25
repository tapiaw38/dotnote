package attachments_test

import (
	"context"
	"errors"
	"os"
	"testing"

	attachmentsRepo "dotnote/internal/adapters/datasources/attachments"
	"dotnote/internal/adapters/datasources/attachments/mocks"
	"dotnote/internal/adapters/datasources/repositories"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/attachments"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestUsecases(t *testing.T) {
	ctx := context.Background()
	id := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa.png"
	tests := map[string]struct {
		prepare func(*mocks.MockRepository)
		execute func(attachments.Usecases) (string, apperrors.ApplicationError)
		want    string
		code    string
	}{
		"when an image is added its label is escaped": {
			prepare: func(r *mocks.MockRepository) {
				r.EXPECT().Add("p [1].png", []byte("x")).Return(id, "p [1].png", nil)
			},
			execute: func(u attachments.Usecases) (string, apperrors.ApplicationError) {
				output, err := u.AddAttachment.Execute(ctx, attachments.AddAttachmentInput{Name: "p [1].png", Content: []byte("x")})
				if err != nil {
					return "", err
				}
				return output.Data, nil
			},
			want: "![p \\[1\\].png](dotnote-asset:" + id + ")",
		},
		"when the file is too large": {
			prepare: func(r *mocks.MockRepository) {
				r.EXPECT().ReadSource("/f").Return(nil, attachmentsRepo.ErrInvalidSource)
			},
			execute: func(u attachments.Usecases) (string, apperrors.ApplicationError) {
				_, err := u.AttachFile.Execute(ctx, attachments.AttachFileInput{Path: "/f"})
				return "", err
			},
			code: "attachment:file:invalid",
		},
		"when the store fails": {
			prepare: func(r *mocks.MockRepository) {
				r.EXPECT().Add("a", gomock.Any()).Return("", "", errors.New("failed"))
			},
			execute: func(u attachments.Usecases) (string, apperrors.ApplicationError) {
				_, err := u.AddAttachment.Execute(ctx, attachments.AddAttachmentInput{Name: "a"})
				return "", err
			},
			code: "attachment:add:internal",
		},
		"when the attachment is missing": {
			prepare: func(r *mocks.MockRepository) { r.EXPECT().Read(id).Return(nil, os.ErrNotExist) },
			execute: func(u attachments.Usecases) (string, apperrors.ApplicationError) {
				_, err := u.SaveAttachment.Execute(ctx, attachments.SaveAttachmentInput{URI: "dotnote-asset:" + id})
				return "", err
			},
			code: "attachment:get:not-found",
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			repository := mocks.NewMockRepository(gomock.NewController(t))
			tc.prepare(repository)
			factory := appcontext.NewFactory(&repositories.Repositories{Attachments: repository}, nil, appcontext.Config{})

			got, err := tc.execute(attachments.NewUsecases(factory))

			assert.Equal(t, tc.want, got)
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
