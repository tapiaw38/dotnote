package library_test

import (
	"context"
	"errors"
	"testing"

	"dotnote/internal/adapters/datasources/repositories"
	libraryRepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/adapters/datasources/repositories/library/mocks"
	"dotnote/internal/adapters/integrations"
	indexMocks "dotnote/internal/adapters/integrations/indexstatus/mocks"
	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/library"

	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

var errStorage = errors.New("disk failed")

type execution func(context.Context, library.Usecases) apperrors.ApplicationError

func run[I, O any](execute func(library.Usecases) func(context.Context, I) (O, apperrors.ApplicationError), input I) execution {
	return func(ctx context.Context, usecases library.Usecases) apperrors.ApplicationError {
		_, err := execute(usecases)(ctx, input)
		return err
	}
}

func updateAgainst(repository *mocks.MockRepository, lib *domain.Library) {
	repository.EXPECT().UpdateLibrary(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, change func(*domain.Library) (bool, error)) error {
			_, err := change(lib)
			return err
		})
}

func sample() *domain.Library {
	book := "book"
	return &domain.Library{
		Notebooks: []domain.Notebook{{ID: book, Name: "Book"}, {ID: "child", Name: "Child", ParentID: &book}},
		Notes:     []domain.Note{{ID: "n", NotebookID: &book, Title: "N", Tags: []string{}, Status: domain.NoteStatusActive, UpdatedAt: 1}},
	}
}

func onUpdate(repository *mocks.MockRepository) { updateAgainst(repository, sample()) }

func updateFails(repository *mocks.MockRepository) {
	repository.EXPECT().UpdateLibrary(gomock.Any(), gomock.Any()).Return(errStorage)
}

func textFails(repository *mocks.MockRepository) {
	repository.EXPECT().UpdateNoteText(gomock.Any(), "n", gomock.Any(), gomock.Any()).Return(errStorage)
}

func loadFails(repository *mocks.MockRepository) {
	repository.EXPECT().GetLibrary(gomock.Any()).Return(nil, errStorage)
}

func untouched(*mocks.MockRepository) {}

func TestUsecases_Errors(t *testing.T) {
	missing := "missing"
	child := "child"
	badStatus := "Later"
	tests := map[string]struct {
		prepare func(*mocks.MockRepository)
		execute execution
		code    string
	}{
		"load library": {loadFails, run(func(u library.Usecases) func(context.Context, library.LoadLibraryInput) (*library.LoadLibraryOutput, apperrors.ApplicationError) {
			return u.LoadLibrary.Execute
		}, library.LoadLibraryInput{}), "library:load:internal"},
		"list templates": {loadFails, run(func(u library.Usecases) func(context.Context, library.ListTemplatesInput) (*library.ListTemplatesOutput, apperrors.ApplicationError) {
			return u.ListTemplates.Execute
		}, library.ListTemplatesInput{}), "library:load:internal"},
		"get a note that does not exist": {func(r *mocks.MockRepository) {
			r.EXPECT().GetNote(gomock.Any(), libraryRepo.GetNoteFilterOptions{ID: "n"}).Return(nil, nil)
		}, run(func(u library.Usecases) func(context.Context, library.GetNoteInput) (*library.GetNoteOutput, apperrors.ApplicationError) {
			return u.GetNote.Execute
		}, library.GetNoteInput{NoteID: "n"}), "note:get:not-found"},
		"create note with an unknown status": {untouched, run(func(u library.Usecases) func(context.Context, library.CreateNoteInput) (*library.CreateNoteOutput, apperrors.ApplicationError) {
			return u.CreateNote.Execute
		}, library.CreateNoteInput{Note: library.NoteFields{ID: "x", Status: badStatus}}), "note:status:invalid"},
		"create a duplicated note": {onUpdate, run(func(u library.Usecases) func(context.Context, library.CreateNoteInput) (*library.CreateNoteOutput, apperrors.ApplicationError) {
			return u.CreateNote.Execute
		}, library.CreateNoteInput{Note: library.NoteFields{ID: "n", Status: "Active"}}), "note:create:conflict"},
		"create note from a missing template": {onUpdate, run(func(u library.Usecases) func(context.Context, library.CreateNoteFromTemplateInput) (*library.CreateNoteFromTemplateOutput, apperrors.ApplicationError) {
			return u.CreateNoteFromTemplate.Execute
		}, library.CreateNoteFromTemplateInput{TemplateID: missing}), "template:get:not-found"},
		"update note": {textFails, run(func(u library.Usecases) func(context.Context, library.UpdateNoteInput) (*library.UpdateNoteOutput, apperrors.ApplicationError) {
			return u.UpdateNote.Execute
		}, library.UpdateNoteInput{NoteID: "n"}), "note:update:internal"},
		"update note body": {textFails, run(func(u library.Usecases) func(context.Context, library.UpdateNoteBodyInput) (*library.UpdateNoteBodyOutput, apperrors.ApplicationError) {
			return u.UpdateNoteBody.Execute
		}, library.UpdateNoteBodyInput{NoteID: "n"}), "note:update:internal"},
		"save note edit": {textFails, run(func(u library.Usecases) func(context.Context, library.SaveNoteEditInput) (*library.SaveNoteEditOutput, apperrors.ApplicationError) {
			return u.SaveNoteEdit.Execute
		}, library.SaveNoteEditInput{NoteID: "n"}), "note:update:internal"},
		"set unknown status": {untouched, run(func(u library.Usecases) func(context.Context, library.SetNoteStatusInput) (*library.SetNoteStatusOutput, apperrors.ApplicationError) {
			return u.SetNoteStatus.Execute
		}, library.SetNoteStatusInput{NoteID: "n", Status: badStatus}), "note:status:invalid"},
		"set tags on a missing note": {onUpdate, run(func(u library.Usecases) func(context.Context, library.SetNoteTagsInput) (*library.SetNoteTagsOutput, apperrors.ApplicationError) {
			return u.SetNoteTags.Execute
		}, library.SetNoteTagsInput{NoteID: missing}), "note:get:not-found"},
		"pin note": {updateFails, run(func(u library.Usecases) func(context.Context, library.SetNotePinnedInput) (*library.SetNotePinnedOutput, apperrors.ApplicationError) {
			return u.SetNotePinned.Execute
		}, library.SetNotePinnedInput{NoteID: "n"}), "note:update:internal"},
		"trash a missing note": {onUpdate, run(func(u library.Usecases) func(context.Context, library.TrashNoteInput) (*library.TrashNoteOutput, apperrors.ApplicationError) {
			return u.TrashNote.Execute
		}, library.TrashNoteInput{NoteID: missing}), "note:get:not-found"},
		"restore a missing note": {onUpdate, run(func(u library.Usecases) func(context.Context, library.RestoreNoteInput) (*library.RestoreNoteOutput, apperrors.ApplicationError) {
			return u.RestoreNote.Execute
		}, library.RestoreNoteInput{NoteID: missing}), "note:get:not-found"},
		"restore a missing revision": {onUpdate, run(func(u library.Usecases) func(context.Context, library.RestoreRevisionInput) (*library.RestoreRevisionOutput, apperrors.ApplicationError) {
			return u.RestoreRevision.Execute
		}, library.RestoreRevisionInput{NoteID: "n", Index: 3}), "revision:get:not-found"},
		"mark a missing note unread": {onUpdate, run(func(u library.Usecases) func(context.Context, library.MarkNoteAgentUnreadInput) (*library.MarkNoteAgentUnreadOutput, apperrors.ApplicationError) {
			return u.MarkNoteAgentUnread.Execute
		}, library.MarkNoteAgentUnreadInput{NoteID: missing}), "note:get:not-found"},
		"move note to a missing notebook": {onUpdate, run(func(u library.Usecases) func(context.Context, library.MoveNoteInput) (*library.MoveNoteOutput, apperrors.ApplicationError) {
			return u.MoveNote.Execute
		}, library.MoveNoteInput{NoteID: "n", NotebookID: &missing}), "notebook:get:not-found"},
		"publish a missing note": {onUpdate, run(func(u library.Usecases) func(context.Context, library.SetNotePublishedInput) (*library.SetNotePublishedOutput, apperrors.ApplicationError) {
			return u.SetNotePublished.Execute
		}, library.SetNotePublishedInput{NoteID: missing}), "note:get:not-found"},
		"patch a stale note": {onUpdate, run(func(u library.Usecases) func(context.Context, library.PatchNoteInput) (*library.PatchNoteOutput, apperrors.ApplicationError) {
			return u.PatchNote.Execute
		}, library.PatchNoteInput{NoteID: "n", Patch: library.NotePatch{Version: new(float64)}}), "note:update:conflict"},
		"duplicate a missing note": {onUpdate, run(func(u library.Usecases) func(context.Context, library.DuplicateNoteInput) (*library.DuplicateNoteOutput, apperrors.ApplicationError) {
			return u.DuplicateNote.Execute
		}, library.DuplicateNoteInput{NoteID: missing}), "note:get:not-found"},
		"delete a missing note": {onUpdate, run(func(u library.Usecases) func(context.Context, library.DeleteNoteInput) (*library.DeleteNoteOutput, apperrors.ApplicationError) {
			return u.DeleteNote.Execute
		}, library.DeleteNoteInput{NoteID: missing}), "note:get:not-found"},
		"bulk update without notes": {untouched, run(func(u library.Usecases) func(context.Context, library.BulkUpdateInput) (*library.BulkUpdateOutput, apperrors.ApplicationError) {
			return u.BulkUpdate.Execute
		}, library.BulkUpdateInput{}), "note:selection:invalid"},
		"bulk update with an unknown action": {untouched, run(func(u library.Usecases) func(context.Context, library.BulkUpdateInput) (*library.BulkUpdateOutput, apperrors.ApplicationError) {
			return u.BulkUpdate.Execute
		}, library.BulkUpdateInput{NoteIDs: []string{"n"}, Operation: library.BulkOperation{Kind: "burn"}}), "note:bulk-action:invalid"},
		"bulk restore without notes": {untouched, run(func(u library.Usecases) func(context.Context, library.BulkRestoreInput) (*library.BulkRestoreOutput, apperrors.ApplicationError) {
			return u.BulkRestore.Execute
		}, library.BulkRestoreInput{}), "note:restore:invalid"},
		"reorder a note twice": {onUpdate, run(func(u library.Usecases) func(context.Context, library.ReorderNotesInput) (*library.ReorderNotesOutput, apperrors.ApplicationError) {
			return u.ReorderNotes.Execute
		}, library.ReorderNotesInput{NoteIDs: []string{"n", "n"}}), "note:order:invalid"},
		"add a duplicated notebook": {onUpdate, run(func(u library.Usecases) func(context.Context, library.AddNotebookInput) (*library.AddNotebookOutput, apperrors.ApplicationError) {
			return u.AddNotebook.Execute
		}, library.AddNotebookInput{Notebook: library.NotebookFields{ID: "book"}}), "notebook:create:conflict"},
		"rename a missing notebook": {onUpdate, run(func(u library.Usecases) func(context.Context, library.RenameNotebookInput) (*library.RenameNotebookOutput, apperrors.ApplicationError) {
			return u.RenameNotebook.Execute
		}, library.RenameNotebookInput{NotebookID: missing}), "notebook:get:not-found"},
		"move a notebook into its child": {onUpdate, run(func(u library.Usecases) func(context.Context, library.MoveNotebookInput) (*library.MoveNotebookOutput, apperrors.ApplicationError) {
			return u.MoveNotebook.Execute
		}, library.MoveNotebookInput{NotebookID: "book", ParentID: &child}), "notebook:move:invalid"},
		"set the icon of a missing notebook": {onUpdate, run(func(u library.Usecases) func(context.Context, library.SetNotebookIconInput) (*library.SetNotebookIconOutput, apperrors.ApplicationError) {
			return u.SetNotebookIcon.Execute
		}, library.SetNotebookIconInput{NotebookID: missing}), "notebook:get:not-found"},
		"delete a missing notebook": {onUpdate, run(func(u library.Usecases) func(context.Context, library.DeleteNotebookInput) (*library.DeleteNotebookOutput, apperrors.ApplicationError) {
			return u.DeleteNotebook.Execute
		}, library.DeleteNotebookInput{NotebookID: missing}), "notebook:get:not-found"},
		"reorder next to a missing notebook": {onUpdate, run(func(u library.Usecases) func(context.Context, library.ReorderNotebookInput) (*library.ReorderNotebookOutput, apperrors.ApplicationError) {
			return u.ReorderNotebook.Execute
		}, library.ReorderNotebookInput{NotebookID: "child", BeforeID: &missing}), "notebook:target:not-found"},
		"create a missing notebook template": {untouched, run(func(u library.Usecases) func(context.Context, library.CreateNotebookFromTemplateInput) (*library.CreateNotebookFromTemplateOutput, apperrors.ApplicationError) {
			return u.CreateNotebookFromTemplate.Execute
		}, library.CreateNotebookFromTemplateInput{TemplateID: missing}), "notebook-template:get:not-found"},
		"save template": {updateFails, run(func(u library.Usecases) func(context.Context, library.SaveTemplateInput) (*library.SaveTemplateOutput, apperrors.ApplicationError) {
			return u.SaveTemplate.Execute
		}, library.SaveTemplateInput{}), "library:save:internal"},
		"delete a missing template": {onUpdate, run(func(u library.Usecases) func(context.Context, library.DeleteTemplateInput) (*library.DeleteTemplateOutput, apperrors.ApplicationError) {
			return u.DeleteTemplate.Execute
		}, library.DeleteTemplateInput{TemplateID: missing}), "template:get:not-found"},
		"search with a broken index and library": {func(r *mocks.MockRepository) {
			r.EXPECT().ListNotes(gomock.Any(), gomock.Any()).Return(nil, errStorage)
			loadFails(r)
		}, run(func(u library.Usecases) func(context.Context, library.SearchNotesInput) (*library.SearchNotesOutput, apperrors.ApplicationError) {
			return u.SearchNotes.Execute
		}, library.SearchNotesInput{}), "library:load:internal"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			repository := mocks.NewMockRepository(ctrl)
			index := indexMocks.NewMockMonitor(ctrl)
			index.EXPECT().Report(gomock.Any()).AnyTimes()
			tc.prepare(repository)
			factory := appcontext.NewFactory(&repositories.Repositories{Library: repository}, &integrations.Integrations{IndexStatus: index}, appcontext.Config{})

			err := tc.execute(context.Background(), library.NewUsecases(factory))

			if assert.NotNil(t, err) {
				assert.Equal(t, tc.code, err.Code())
			}
		})
	}
}

func TestUsecases_IndexStatusAndNotebookTemplates(t *testing.T) {
	ctrl := gomock.NewController(t)
	repository := mocks.NewMockRepository(ctrl)
	index := indexMocks.NewMockMonitor(ctrl)
	index.EXPECT().Message().Return("")
	repository.EXPECT().Notice().Return("rebuilt")
	usecases := library.NewUsecases(appcontext.NewFactory(&repositories.Repositories{Library: repository}, &integrations.Integrations{IndexStatus: index}, appcontext.Config{}))

	status, err := usecases.IndexStatus.Execute(context.Background(), library.IndexStatusInput{})
	assert.Nil(t, err)
	assert.Equal(t, "rebuilt", status.Data)

	templates, err := usecases.ListNotebookTemplates.Execute(context.Background(), library.ListNotebookTemplatesInput{})
	assert.Nil(t, err)
	assert.NotEmpty(t, templates.Data)
}
