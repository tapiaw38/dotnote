package wailsadapter

import (
	"context"
	"errors"
	"testing"

	"dotnote/internal/adapters/datasources/repositories"
	"dotnote/internal/adapters/datasources/repositories/library/mocks"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/attachments"
	"dotnote/internal/usecases/library"
	"dotnote/internal/usecases/profiledata"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

const lockedJSON = `{"code":"profile:access:locked","message":"Another Dotnote process is using this profile."}`

func TestBindingsRejectALockedProfile(t *testing.T) {
	repository := mocks.NewMockRepository(gomock.NewController(t))
	factory := appcontext.NewFactory(&repositories.Repositories{Library: repository}, nil, appcontext.Config{})
	access := &profileAccess{unavailable: true}
	libraryAPI := newLibraryAPI(library.NewUsecases(factory), access)
	settingsAPI := newSettingsAPI(profiledata.NewUsecases(factory), access)
	uiStateAPI := newUIStateAPI(profiledata.NewUsecases(factory), access)
	attachmentAPI := newAttachmentAPI(attachments.NewUsecases(factory), access)

	tests := map[string]func() error{
		"when loading the library": func() error { _, err := libraryAPI.LoadLibrary(); return err },
		"when trashing a note": func() error {
			_, err := libraryAPI.TrashNote(TrashNoteRequest{NoteID: "n"})
			return err
		},
		"when deleting a note":  func() error { return libraryAPI.DeleteNote(DeleteNoteRequest{NoteID: "n"}) },
		"when reading settings": func() error { _, err := settingsAPI.GetWorkspaceSettings(); return err },
		"when writing onboarding": func() error {
			_, err := settingsAPI.UpdateOnboarding(UpdateOnboardingRequest{Complete: "note"})
			return err
		},
		"when writing UI state": func() error { return uiStateAPI.UpdateUIState(UpdateUIStateRequest{}) },
		"when adding an attachment": func() error {
			_, err := attachmentAPI.AddAttachment(AddAttachmentRequest{Name: "a", Data: []byte("a")})
			return err
		},
	}
	for name, call := range tests {
		t.Run(name, func(t *testing.T) {
			assert.EqualError(t, call(), lockedJSON)
		})
	}
}

func TestRespondHidesUnknownCauses(t *testing.T) {
	_, err := respond(&profileAccess{}, func(context.Context) (string, apperrors.ApplicationError) {
		return "", apperrors.AsApplication(errors.New("/home/secret/library.sqlite"))
	})
	assert.EqualError(t, err, `{"code":"common:internal:internal","message":"An unexpected error occurred."}`)
}
