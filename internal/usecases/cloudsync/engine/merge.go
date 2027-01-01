package engine

import (
	"dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"
	"dotnote/internal/platform/synccodec"
	"github.com/google/uuid"
)

func mergeItem(lib *domain.Library, bases map[string]domain.SyncBase, flight map[string]library.SyncInflight, item opened, now float64) (*domain.Library, domain.SyncBase, error) {
	key := item.kind + "\x00" + item.id
	base := bases[key]
	stored := domain.SyncBase{Kind: item.kind, ID: item.id, Revision: item.change.Revision, BaseJSON: item.content}
	if item.change.Deleted {
		stored.BaseJSON = ""
	}
	own := flight[key]
	if own.ObjectID != "" && own.ObjectID == item.change.ObjectID {
		if item.content != "" {
			stored.BaseJSON = item.content
		}
		return lib, stored, nil
	}
	switch item.kind {
	case domain.SyncKindNote:
		return mergeNote(lib, base, item, stored, now)
	case domain.SyncKindNotebook:
		return mergeBook(lib, base, item, stored)
	default:
		return mergeTemplate(lib, base, item, stored)
	}
}

func mergeNote(lib *domain.Library, base domain.SyncBase, item opened, stored domain.SyncBase, now float64) (*domain.Library, domain.SyncBase, error) {
	local := lib.NoteByID(item.id)
	var localCopy *domain.Note
	if local != nil {
		cloned := local.Clone()
		localCopy = &cloned
	}
	prior, err := decodeNoteBase(base)
	if err != nil {
		return nil, domain.SyncBase{}, err
	}
	result := domain.MergeSyncNote(prior, localCopy, item.note, uuid.NewString(), now)
	replaceNote(lib, item.id, result.Note)
	if result.Copy != nil {
		lib.Notes = append(lib.Notes, *result.Copy)
	}
	return lib, stored, nil
}

func mergeBook(lib *domain.Library, base domain.SyncBase, item opened, stored domain.SyncBase) (*domain.Library, domain.SyncBase, error) {
	local := lib.NotebookByID(item.id)
	var localCopy *domain.Notebook
	if local != nil {
		cloned := local.Clone()
		localCopy = &cloned
	}
	prior, err := decodeBookBase(base)
	if err != nil {
		return nil, domain.SyncBase{}, err
	}
	result := domain.MergeSyncNotebook(prior, localCopy, item.book, "")
	replaceBook(lib, item.id, result.Notebook)
	return lib, stored, nil
}

func mergeTemplate(lib *domain.Library, base domain.SyncBase, item opened, stored domain.SyncBase) (*domain.Library, domain.SyncBase, error) {
	local := templateByID(lib, item.id)
	prior, err := decodeTemplateBase(base)
	if err != nil {
		return nil, domain.SyncBase{}, err
	}
	result := domain.MergeSyncTemplate(prior, local, item.tmpl, uuid.NewString())
	replaceTemplate(lib, item.id, result.Template)
	if result.Copy != nil {
		lib.Templates = append(lib.Templates, *result.Copy)
	}
	return lib, stored, nil
}

func decodeNoteBase(base domain.SyncBase) (*domain.Note, error) {
	if base.BaseJSON == "" {
		return nil, nil
	}
	note, err := synccodec.DecodeNote([]byte(base.BaseJSON), base.ID)
	if err != nil {
		return nil, pause("content")
	}
	return &note, nil
}

func decodeBookBase(base domain.SyncBase) (*domain.Notebook, error) {
	if base.BaseJSON == "" {
		return nil, nil
	}
	book, err := synccodec.DecodeNotebook([]byte(base.BaseJSON), base.ID)
	if err != nil {
		return nil, pause("content")
	}
	return &book, nil
}

func decodeTemplateBase(base domain.SyncBase) (*domain.Template, error) {
	if base.BaseJSON == "" {
		return nil, nil
	}
	tmpl, err := synccodec.DecodeTemplate([]byte(base.BaseJSON), base.ID)
	if err != nil {
		return nil, pause("content")
	}
	return &tmpl, nil
}
