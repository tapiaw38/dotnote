package engine

import (
	"dotnote/internal/domain"
	"dotnote/internal/platform/synccodec"
)

func settledKeys(lib *domain.Library, bases []domain.SyncBase) []domain.SyncKey {
	index := baseIndex(bases)
	settled := []domain.SyncKey{}
	seen := map[string]bool{}
	consider := func(kind, id string, equal bool, present bool) {
		key := kind + "\x00" + id
		if seen[key] {
			return
		}
		seen[key] = true
		base, ok := index[key]
		if !present && (!ok || base.BaseJSON == "") {
			settled = append(settled, domain.SyncKey{Kind: kind, ID: id})
			return
		}
		if present && ok && equal {
			settled = append(settled, domain.SyncKey{Kind: kind, ID: id})
		}
	}
	for _, note := range lib.Notes {
		base := index[domain.SyncKindNote+"\x00"+note.ID]
		equal := false
		if base.BaseJSON != "" {
			if prior, err := synccodec.DecodeNote([]byte(base.BaseJSON), note.ID); err == nil {
				equal = domain.SyncNoteEqual(prior, note)
			}
		}
		consider(domain.SyncKindNote, note.ID, equal, true)
	}
	for _, book := range lib.Notebooks {
		base := index[domain.SyncKindNotebook+"\x00"+book.ID]
		equal := false
		if base.BaseJSON != "" {
			if prior, err := synccodec.DecodeNotebook([]byte(base.BaseJSON), book.ID); err == nil {
				equal = domain.SyncNotebookEqual(prior, book)
			}
		}
		consider(domain.SyncKindNotebook, book.ID, equal, true)
	}
	for _, tmpl := range lib.Templates {
		base := index[domain.SyncKindTemplate+"\x00"+tmpl.ID]
		equal := false
		if base.BaseJSON != "" {
			if prior, err := synccodec.DecodeTemplate([]byte(base.BaseJSON), tmpl.ID); err == nil {
				equal = domain.SyncTemplateEqual(prior, tmpl)
			}
		}
		consider(domain.SyncKindTemplate, tmpl.ID, equal, true)
	}
	for _, base := range bases {
		consider(base.Kind, base.ID, false, entityPresent(lib, base.Kind, base.ID))
	}
	return settled
}

func entityPresent(lib *domain.Library, kind, id string) bool {
	switch kind {
	case domain.SyncKindNote:
		return lib.NoteByID(id) != nil
	case domain.SyncKindNotebook:
		return lib.NotebookByID(id) != nil
	default:
		return templateByID(lib, id) != nil
	}
}

func librarySame(a, b *domain.Library) bool {
	if len(a.Notes) != len(b.Notes) || len(a.Notebooks) != len(b.Notebooks) || len(a.Templates) != len(b.Templates) {
		return false
	}
	for _, note := range a.Notes {
		other := b.NoteByID(note.ID)
		if other == nil || !domain.SyncNoteEqual(note, *other) {
			return false
		}
	}
	for _, book := range a.Notebooks {
		other := b.NotebookByID(book.ID)
		if other == nil || !domain.SyncNotebookEqual(book, *other) {
			return false
		}
	}
	for _, tmpl := range a.Templates {
		other := templateByID(b, tmpl.ID)
		if other == nil || !domain.SyncTemplateEqual(tmpl, *other) {
			return false
		}
	}
	return true
}
