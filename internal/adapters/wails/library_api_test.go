package wailsadapter

import (
	"testing"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/platform/errors/mappings"
	"dotnote/internal/usecases/library"
	"dotnote/internal/usecases/library/mocks"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestLibraryAPI_MapsRequestsToUsecaseInputs(t *testing.T) {
	book := "book"
	tests := map[string]struct {
		prepare func(*gomock.Controller) library.Usecases
		call    func(*LibraryAPI) error
		err     string
	}{
		"when creating a note": {
			prepare: func(ctrl *gomock.Controller) library.Usecases {
				usecase := mocks.NewMockCreateNoteUsecase(ctrl)
				usecase.EXPECT().Execute(gomock.Any(), library.CreateNoteInput{Note: library.NoteFields{ID: "n", Status: "Active", NotebookID: &book}}).Return(&library.CreateNoteOutput{}, nil)
				return library.Usecases{CreateNote: usecase}
			},
			call: func(api *LibraryAPI) error {
				_, err := api.CreateNote(CreateNoteRequest{ID: "n", Status: "Active", NotebookID: &book})
				return err
			},
		},
		"when saving an edit": {
			prepare: func(ctrl *gomock.Controller) library.Usecases {
				usecase := mocks.NewMockSaveNoteEditUsecase(ctrl)
				usecase.EXPECT().Execute(gomock.Any(), library.SaveNoteEditInput{NoteID: "n", Base: library.NoteText{Body: "a"}, Edit: library.NoteText{Body: "b"}}).Return(&library.SaveNoteEditOutput{}, nil)
				return library.Usecases{SaveNoteEdit: usecase}
			},
			call: func(api *LibraryAPI) error {
				_, err := api.SaveNoteEdit(SaveNoteEditRequest{NoteID: "n", Base: NoteTextRequest{Body: "a"}, Edit: NoteTextRequest{Body: "b"}})
				return err
			},
		},
		"when undoing a bulk update": {
			prepare: func(ctrl *gomock.Controller) library.Usecases {
				usecase := mocks.NewMockBulkRestoreUsecase(ctrl)
				origin := &library.NoteOriginFields{Client: "Codex", Project: "api", Branch: "main", Commit: "abcdef0", At: 42}
				usecase.EXPECT().Execute(gomock.Any(), library.BulkRestoreInput{Notes: []library.NoteFields{{ID: "n", Status: "Active", Origin: origin}}}).Return(&library.BulkRestoreOutput{}, nil)
				return library.Usecases{BulkRestore: usecase}
			},
			call: func(api *LibraryAPI) error {
				origin := &NoteOriginRequest{Client: "Codex", Project: "api", Branch: "main", Commit: "abcdef0", At: 42}
				return api.BulkRestore(BulkRestoreRequest{Notes: []RestoredNoteRequest{{NoteRequest: NoteRequest{ID: "n", Status: "Active"}, Origin: origin}}})
			},
		},
		"when a bulk update fails": {
			prepare: func(ctrl *gomock.Controller) library.Usecases {
				usecase := mocks.NewMockBulkUpdateUsecase(ctrl)
				usecase.EXPECT().Execute(gomock.Any(), library.BulkUpdateInput{NoteIDs: []string{"n"}, Operation: library.BulkOperation{Kind: "move", NotebookID: &book}}).
					Return(nil, apperrors.NewApplicationError(mappings.NotebookGetNotFoundError, nil))
				return library.Usecases{BulkUpdate: usecase}
			},
			call: func(api *LibraryAPI) error {
				_, err := api.BulkUpdate(BulkUpdateRequest{NoteIDs: []string{"n"}, Operation: BulkOperationRequest{Kind: "move", NotebookID: &book}})
				return err
			},
			err: `{"code":"notebook:get:not-found","message":"Notebook not found."}`,
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			err := tc.call(NewLibraryAPI(tc.prepare(gomock.NewController(t))))
			if tc.err == "" {
				assert.NoError(t, err)
				return
			}
			assert.EqualError(t, err, tc.err)
		})
	}
}
