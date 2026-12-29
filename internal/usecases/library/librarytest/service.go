package librarytest

import (
	"context"
	"time"

	"dotnote/internal/adapters/datasources/repositories"
	libraryRepo "dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/adapters/datasources/templates"
	"dotnote/internal/adapters/integrations"
	"dotnote/internal/adapters/integrations/indexstatus"
	"dotnote/internal/domain"
	"dotnote/internal/platform/appcontext"
	"dotnote/internal/usecases/library"
)

type Service struct {
	Usecases   library.Usecases
	Repository libraryRepo.Repository
	monitor    indexstatus.Monitor
	now        func() time.Time
}

func New(repository libraryRepo.Repository) *Service {
	service := &Service{Repository: repository, monitor: indexstatus.NewMonitor(), now: time.Now}
	service.Usecases = library.NewUsecases(appcontext.NewFactory(
		&repositories.Repositories{Library: repository, Templates: templates.NewRepository()},
		&integrations.Integrations{IndexStatus: service.monitor},
		appcontext.Config{Now: func() time.Time { return service.now() }},
	))
	return service
}

func Wrap(repository libraryRepo.Repository, usecases library.Usecases) *Service {
	return &Service{Repository: repository, Usecases: usecases, now: time.Now}
}

func (s *Service) WithClock(now func() time.Time) { s.now = now }

func (s *Service) LoadLibrary() (*domain.Library, error) {
	output, err := s.Usecases.LoadLibrary.Execute(context.Background(), library.LoadLibraryInput{})
	if err != nil {
		return nil, err
	}
	lib := decodeLibrary(output.Data)
	return &lib, nil
}

func (s *Service) LoadNote(id string) (*domain.Note, error) {
	output, err := s.Usecases.GetNote.Execute(context.Background(), library.GetNoteInput{NoteID: id})
	if err != nil {
		return nil, err
	}
	return note(&output.Data), nil
}

func (s *Service) UpdateLibrary(change func(*domain.Library) error) error {
	return s.Repository.UpdateLibrary(context.Background(), func(lib *domain.Library) (bool, error) {
		return lib.Apply(s.now(), func(current *domain.Library) (bool, error) { return true, change(current) })
	})
}

func (s *Service) CreateNote(value domain.Note) error {
	_, err := s.Usecases.CreateNote.Execute(context.Background(), library.CreateNoteInput{Note: fields(value)})
	return failure(err)
}

func (s *Service) CreateNoteFromTemplate(templateID string, notebookID *string, tags []string, status string) (*domain.Note, error) {
	output, err := s.Usecases.CreateNoteFromTemplate.Execute(context.Background(), library.CreateNoteFromTemplateInput{TemplateID: templateID, NotebookID: notebookID, Tags: tags, Status: status})
	if err != nil {
		return nil, err
	}
	return note(&output.Data), nil
}

func (s *Service) UpdateNote(id, title, body string) error {
	_, err := s.Usecases.UpdateNote.Execute(context.Background(), library.UpdateNoteInput{NoteID: id, Title: title, Body: body})
	return failure(err)
}

func (s *Service) UpdateNoteBody(id, body string) error {
	_, err := s.Usecases.UpdateNoteBody.Execute(context.Background(), library.UpdateNoteBodyInput{NoteID: id, Body: body})
	return failure(err)
}

func (s *Service) SaveNoteEdit(id string, base, edit library.NoteText) (*domain.Note, error) {
	output, err := s.Usecases.SaveNoteEdit.Execute(context.Background(), library.SaveNoteEditInput{NoteID: id, Base: base, Edit: edit})
	if err != nil {
		return nil, err
	}
	if output.Data.Copy == nil {
		return nil, nil
	}
	return note(output.Data.Copy), nil
}

func (s *Service) SetStatus(id, status string) error {
	_, err := s.Usecases.SetNoteStatus.Execute(context.Background(), library.SetNoteStatusInput{NoteID: id, Status: status})
	return failure(err)
}

func (s *Service) SetNoteTags(id string, tags []string) error {
	_, err := s.Usecases.SetNoteTags.Execute(context.Background(), library.SetNoteTagsInput{NoteID: id, Tags: tags})
	return failure(err)
}

func (s *Service) SetPinned(id string, pinned bool) error {
	_, err := s.Usecases.SetNotePinned.Execute(context.Background(), library.SetNotePinnedInput{NoteID: id, Pinned: pinned})
	return failure(err)
}

func (s *Service) MarkAgentUnread(id string, unread bool) error {
	_, err := s.Usecases.MarkNoteAgentUnread.Execute(context.Background(), library.MarkNoteAgentUnreadInput{NoteID: id, Unread: unread})
	return failure(err)
}

func (s *Service) MoveNote(id string, notebookID *string) error {
	_, err := s.Usecases.MoveNote.Execute(context.Background(), library.MoveNoteInput{NoteID: id, NotebookID: notebookID})
	return failure(err)
}

func (s *Service) TrashNote(id string) error {
	_, err := s.Usecases.TrashNote.Execute(context.Background(), library.TrashNoteInput{NoteID: id})
	return failure(err)
}

func (s *Service) RestoreNote(id string) error {
	_, err := s.Usecases.RestoreNote.Execute(context.Background(), library.RestoreNoteInput{NoteID: id})
	return failure(err)
}

func (s *Service) DeleteNote(id string) error {
	_, err := s.Usecases.DeleteNote.Execute(context.Background(), library.DeleteNoteInput{NoteID: id})
	return failure(err)
}

func (s *Service) DuplicateNote(id string) (*domain.Note, error) {
	output, err := s.Usecases.DuplicateNote.Execute(context.Background(), library.DuplicateNoteInput{NoteID: id})
	if err != nil {
		return nil, err
	}
	return note(&output.Data), nil
}

func (s *Service) RestoreRevision(id string, index int) error {
	_, err := s.Usecases.RestoreRevision.Execute(context.Background(), library.RestoreRevisionInput{NoteID: id, Index: index})
	return failure(err)
}

func (s *Service) BulkUpdate(ids []string, operation library.BulkOperation) (library.BulkUndoOutputData, error) {
	output, err := s.Usecases.BulkUpdate.Execute(context.Background(), library.BulkUpdateInput{NoteIDs: ids, Operation: operation})
	if err != nil {
		return library.BulkUndoOutputData{}, err
	}
	return output.Data, nil
}

func (s *Service) BulkRestore(undo library.BulkUndoOutputData) error {
	input := library.BulkRestoreInput{}
	for _, data := range undo.Notes {
		input.Notes = append(input.Notes, fields(decodeNote(data)))
	}
	_, err := s.Usecases.BulkRestore.Execute(context.Background(), input)
	return failure(err)
}

func (s *Service) ReorderNotes(ids []string) error {
	_, err := s.Usecases.ReorderNotes.Execute(context.Background(), library.ReorderNotesInput{NoteIDs: ids})
	return failure(err)
}

func (s *Service) SearchNotes(input library.SearchNotesInput) ([]domain.Note, error) {
	output, err := s.Usecases.SearchNotes.Execute(context.Background(), input)
	if err != nil {
		return nil, err
	}
	return decodeNotes(output.Data), nil
}

func (s *Service) UpdateLibraryIfChanged(change func(*domain.Library) (bool, error)) error {
	return s.Repository.UpdateLibrary(context.Background(), func(lib *domain.Library) (bool, error) {
		return lib.Apply(s.now(), change)
	})
}

func (s *Service) SearchNotesOptions(query string) ([]domain.Note, error) {
	return s.SearchNotes(library.SearchNotesInput{Search: query, Order: "updated-desc"})
}

func (s *Service) PatchNote(id string, patch library.NotePatch) (*domain.Note, error) {
	output, err := s.Usecases.PatchNote.Execute(context.Background(), library.PatchNoteInput{NoteID: id, Patch: patch})
	if err != nil {
		return nil, err
	}
	return note(&output.Data), nil
}

func (s *Service) SetNotePublished(id string, published *domain.Published) error {
	input := library.SetNotePublishedInput{NoteID: id}
	if published != nil {
		fields := library.PublishedFields(*published)
		input.Published = &fields
	}
	_, err := s.Usecases.SetNotePublished.Execute(context.Background(), input)
	return failure(err)
}

func (s *Service) OnIndexError(listener func(string)) { s.monitor.SetListener(listener) }

func (s *Service) IndexStatus() string {
	output, err := s.Usecases.IndexStatus.Execute(context.Background(), library.IndexStatusInput{})
	if err != nil {
		return ""
	}
	return output.Data
}
