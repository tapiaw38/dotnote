package wailsadapter

import (
	"context"

	apperrors "dotnote/internal/platform/errors"
	"dotnote/internal/usecases/library"
)

type LibraryAPI struct {
	usecases library.Usecases
	access   *profileAccess
}

func NewLibraryAPI(usecases library.Usecases) *LibraryAPI {
	return newLibraryAPI(usecases, &profileAccess{})
}

func newLibraryAPI(usecases library.Usecases, access *profileAccess) *LibraryAPI {
	return &LibraryAPI{usecases: usecases, access: access}
}

func (a *LibraryAPI) IndexStatus() (*library.IndexStatusOutput, error) {
	return respond(a.access, func(ctx context.Context) (*library.IndexStatusOutput, apperrors.ApplicationError) {
		return a.usecases.IndexStatus.Execute(ctx, library.IndexStatusInput{})
	})
}

func (a *LibraryAPI) LoadLibrary() (*library.LoadLibraryOutput, error) {
	return respond(a.access, func(ctx context.Context) (*library.LoadLibraryOutput, apperrors.ApplicationError) {
		return a.usecases.LoadLibrary.Execute(ctx, library.LoadLibraryInput{})
	})
}

func (a *LibraryAPI) ListTemplates() (*library.ListTemplatesOutput, error) {
	return respond(a.access, func(ctx context.Context) (*library.ListTemplatesOutput, apperrors.ApplicationError) {
		return a.usecases.ListTemplates.Execute(ctx, library.ListTemplatesInput{})
	})
}

func (a *LibraryAPI) ListNotebookTemplates() (*library.ListNotebookTemplatesOutput, error) {
	return respond(a.access, func(ctx context.Context) (*library.ListNotebookTemplatesOutput, apperrors.ApplicationError) {
		return a.usecases.ListNotebookTemplates.Execute(ctx, library.ListNotebookTemplatesInput{})
	})
}

func (a *LibraryAPI) SearchNotes(request SearchNotesRequest) (*library.SearchNotesOutput, error) {
	return respond(a.access, func(ctx context.Context) (*library.SearchNotesOutput, apperrors.ApplicationError) {
		return a.usecases.SearchNotes.Execute(ctx, library.SearchNotesInput{NotebookID: request.NotebookID, Search: request.Search, Tag: request.Tag, Status: request.Status, PinnedOnly: request.PinnedOnly, Order: request.Order})
	})
}

func (a *LibraryAPI) ListBacklinks(request ListBacklinksRequest) (*library.ListBacklinksOutput, error) {
	return respond(a.access, func(ctx context.Context) (*library.ListBacklinksOutput, apperrors.ApplicationError) {
		return a.usecases.ListBacklinks.Execute(ctx, library.ListBacklinksInput{NoteID: request.NoteID})
	})
}

func (a *LibraryAPI) CreateNote(request CreateNoteRequest) (*library.CreateNoteOutput, error) {
	return respond(a.access, func(ctx context.Context) (*library.CreateNoteOutput, apperrors.ApplicationError) {
		return a.usecases.CreateNote.Execute(ctx, library.CreateNoteInput{Note: NoteRequest(request).fields()})
	})
}

func (a *LibraryAPI) CreateNoteFromTemplate(request CreateNoteFromTemplateRequest) (*library.CreateNoteFromTemplateOutput, error) {
	return respond(a.access, func(ctx context.Context) (*library.CreateNoteFromTemplateOutput, apperrors.ApplicationError) {
		return a.usecases.CreateNoteFromTemplate.Execute(ctx, library.CreateNoteFromTemplateInput{TemplateID: request.TemplateID, NotebookID: request.NotebookID, Tags: request.Tags, Status: request.Status})
	})
}

func (a *LibraryAPI) UpdateNote(request UpdateNoteRequest) (*library.UpdateNoteOutput, error) {
	return respond(a.access, func(ctx context.Context) (*library.UpdateNoteOutput, apperrors.ApplicationError) {
		return a.usecases.UpdateNote.Execute(ctx, library.UpdateNoteInput{NoteID: request.NoteID, Title: request.Title, Body: request.Body})
	})
}

func (a *LibraryAPI) UpdateNoteBody(request UpdateNoteBodyRequest) (*library.UpdateNoteBodyOutput, error) {
	return respond(a.access, func(ctx context.Context) (*library.UpdateNoteBodyOutput, apperrors.ApplicationError) {
		return a.usecases.UpdateNoteBody.Execute(ctx, library.UpdateNoteBodyInput{NoteID: request.NoteID, Body: request.Body})
	})
}

func (a *LibraryAPI) SaveNoteEdit(request SaveNoteEditRequest) (*library.SaveNoteEditOutput, error) {
	return respond(a.access, func(ctx context.Context) (*library.SaveNoteEditOutput, apperrors.ApplicationError) {
		return a.usecases.SaveNoteEdit.Execute(ctx, library.SaveNoteEditInput{NoteID: request.NoteID, Base: library.NoteText(request.Base), Edit: library.NoteText(request.Edit)})
	})
}

func (a *LibraryAPI) SetNoteStatus(request SetNoteStatusRequest) (*library.SetNoteStatusOutput, error) {
	return respond(a.access, func(ctx context.Context) (*library.SetNoteStatusOutput, apperrors.ApplicationError) {
		return a.usecases.SetNoteStatus.Execute(ctx, library.SetNoteStatusInput{NoteID: request.NoteID, Status: request.Status})
	})
}

func (a *LibraryAPI) MarkNoteAgentUnread(request MarkNoteAgentUnreadRequest) (*library.MarkNoteAgentUnreadOutput, error) {
	return respond(a.access, func(ctx context.Context) (*library.MarkNoteAgentUnreadOutput, apperrors.ApplicationError) {
		return a.usecases.MarkNoteAgentUnread.Execute(ctx, library.MarkNoteAgentUnreadInput{NoteID: request.NoteID, Unread: request.Unread})
	})
}

func (a *LibraryAPI) SetNotePinned(request SetNotePinnedRequest) (*library.SetNotePinnedOutput, error) {
	return respond(a.access, func(ctx context.Context) (*library.SetNotePinnedOutput, apperrors.ApplicationError) {
		return a.usecases.SetNotePinned.Execute(ctx, library.SetNotePinnedInput{NoteID: request.NoteID, Pinned: request.Pinned})
	})
}

func (a *LibraryAPI) SetNoteTags(request SetNoteTagsRequest) (*library.SetNoteTagsOutput, error) {
	return respond(a.access, func(ctx context.Context) (*library.SetNoteTagsOutput, apperrors.ApplicationError) {
		return a.usecases.SetNoteTags.Execute(ctx, library.SetNoteTagsInput{NoteID: request.NoteID, Tags: request.Tags})
	})
}

func (a *LibraryAPI) DuplicateNote(request DuplicateNoteRequest) (*library.DuplicateNoteOutput, error) {
	return respond(a.access, func(ctx context.Context) (*library.DuplicateNoteOutput, apperrors.ApplicationError) {
		return a.usecases.DuplicateNote.Execute(ctx, library.DuplicateNoteInput{NoteID: request.NoteID})
	})
}

func (a *LibraryAPI) MoveNote(request MoveNoteRequest) (*library.MoveNoteOutput, error) {
	return respond(a.access, func(ctx context.Context) (*library.MoveNoteOutput, apperrors.ApplicationError) {
		return a.usecases.MoveNote.Execute(ctx, library.MoveNoteInput{NoteID: request.NoteID, NotebookID: request.NotebookID})
	})
}

func (a *LibraryAPI) TrashNote(request TrashNoteRequest) (*library.TrashNoteOutput, error) {
	return respond(a.access, func(ctx context.Context) (*library.TrashNoteOutput, apperrors.ApplicationError) {
		return a.usecases.TrashNote.Execute(ctx, library.TrashNoteInput{NoteID: request.NoteID})
	})
}

func (a *LibraryAPI) RestoreNote(request RestoreNoteRequest) (*library.RestoreNoteOutput, error) {
	return respond(a.access, func(ctx context.Context) (*library.RestoreNoteOutput, apperrors.ApplicationError) {
		return a.usecases.RestoreNote.Execute(ctx, library.RestoreNoteInput{NoteID: request.NoteID})
	})
}

func (a *LibraryAPI) DeleteNote(request DeleteNoteRequest) error {
	_, err := respond(a.access, func(ctx context.Context) (*library.DeleteNoteOutput, apperrors.ApplicationError) {
		return a.usecases.DeleteNote.Execute(ctx, library.DeleteNoteInput{NoteID: request.NoteID})
	})
	return err
}

func (a *LibraryAPI) BulkUpdate(request BulkUpdateRequest) (*library.BulkUpdateOutput, error) {
	return respond(a.access, func(ctx context.Context) (*library.BulkUpdateOutput, apperrors.ApplicationError) {
		return a.usecases.BulkUpdate.Execute(ctx, library.BulkUpdateInput{NoteIDs: request.NoteIDs, Operation: request.Operation.operation()})
	})
}

func (a *LibraryAPI) BulkRestore(request BulkRestoreRequest) error {
	_, err := respond(a.access, func(ctx context.Context) (*library.BulkRestoreOutput, apperrors.ApplicationError) {
		return a.usecases.BulkRestore.Execute(ctx, library.BulkRestoreInput{Notes: noteFields(request.Notes)})
	})
	return err
}

func (a *LibraryAPI) AddNotebook(request AddNotebookRequest) error {
	_, err := respond(a.access, func(ctx context.Context) (*library.AddNotebookOutput, apperrors.ApplicationError) {
		return a.usecases.AddNotebook.Execute(ctx, library.AddNotebookInput{Notebook: library.NotebookFields(request)})
	})
	return err
}

func (a *LibraryAPI) RenameNotebook(request RenameNotebookRequest) error {
	_, err := respond(a.access, func(ctx context.Context) (*library.RenameNotebookOutput, apperrors.ApplicationError) {
		return a.usecases.RenameNotebook.Execute(ctx, library.RenameNotebookInput{NotebookID: request.NotebookID, Name: request.Name})
	})
	return err
}

func (a *LibraryAPI) MoveNotebook(request MoveNotebookRequest) error {
	_, err := respond(a.access, func(ctx context.Context) (*library.MoveNotebookOutput, apperrors.ApplicationError) {
		return a.usecases.MoveNotebook.Execute(ctx, library.MoveNotebookInput{NotebookID: request.NotebookID, ParentID: request.ParentID})
	})
	return err
}

func (a *LibraryAPI) DeleteNotebook(request DeleteNotebookRequest) error {
	_, err := respond(a.access, func(ctx context.Context) (*library.DeleteNotebookOutput, apperrors.ApplicationError) {
		return a.usecases.DeleteNotebook.Execute(ctx, library.DeleteNotebookInput{NotebookID: request.NotebookID})
	})
	return err
}

func (a *LibraryAPI) SetNotebookIcon(request SetNotebookIconRequest) error {
	_, err := respond(a.access, func(ctx context.Context) (*library.SetNotebookIconOutput, apperrors.ApplicationError) {
		return a.usecases.SetNotebookIcon.Execute(ctx, library.SetNotebookIconInput{NotebookID: request.NotebookID, Icon: request.Icon})
	})
	return err
}

func (a *LibraryAPI) ReorderNotebook(request ReorderNotebookRequest) (*library.ReorderNotebookOutput, error) {
	return respond(a.access, func(ctx context.Context) (*library.ReorderNotebookOutput, apperrors.ApplicationError) {
		return a.usecases.ReorderNotebook.Execute(ctx, library.ReorderNotebookInput{NotebookID: request.NotebookID, ParentID: request.ParentID, BeforeID: request.BeforeID, AfterID: request.AfterID})
	})
}

func (a *LibraryAPI) ReorderNotes(request ReorderNotesRequest) error {
	_, err := respond(a.access, func(ctx context.Context) (*library.ReorderNotesOutput, apperrors.ApplicationError) {
		return a.usecases.ReorderNotes.Execute(ctx, library.ReorderNotesInput{NoteIDs: request.NoteIDs})
	})
	return err
}

func (a *LibraryAPI) CreateNotebookFromTemplate(request CreateNotebookFromTemplateRequest) (*library.CreateNotebookFromTemplateOutput, error) {
	return respond(a.access, func(ctx context.Context) (*library.CreateNotebookFromTemplateOutput, apperrors.ApplicationError) {
		return a.usecases.CreateNotebookFromTemplate.Execute(ctx, library.CreateNotebookFromTemplateInput{TemplateID: request.TemplateID})
	})
}

func (a *LibraryAPI) SaveTemplate(request SaveTemplateRequest) error {
	_, err := respond(a.access, func(ctx context.Context) (*library.SaveTemplateOutput, apperrors.ApplicationError) {
		return a.usecases.SaveTemplate.Execute(ctx, library.SaveTemplateInput{Template: library.TemplateFields(request)})
	})
	return err
}

func (a *LibraryAPI) DeleteTemplate(request DeleteTemplateRequest) error {
	_, err := respond(a.access, func(ctx context.Context) (*library.DeleteTemplateOutput, apperrors.ApplicationError) {
		return a.usecases.DeleteTemplate.Execute(ctx, library.DeleteTemplateInput{TemplateID: request.TemplateID})
	})
	return err
}

func (a *LibraryAPI) RestoreRevision(request RestoreRevisionRequest) error {
	_, err := respond(a.access, func(ctx context.Context) (*library.RestoreRevisionOutput, apperrors.ApplicationError) {
		return a.usecases.RestoreRevision.Execute(ctx, library.RestoreRevisionInput{NoteID: request.NoteID, Index: request.Index})
	})
	return err
}
