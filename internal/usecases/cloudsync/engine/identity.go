package engine

import (
	"dotnote/internal/domain"
	"dotnote/internal/platform/synccrypto"
)

func identityMap(key synccrypto.LibraryKey, lib *domain.Library, bases []domain.SyncBase) map[string]domain.SyncKey {
	index := map[string]domain.SyncKey{}
	add := func(kind, id string) {
		index[key.EntityID(kind, id)] = domain.SyncKey{Kind: kind, ID: id}
	}
	for _, base := range bases {
		add(base.Kind, base.ID)
	}
	for _, note := range lib.Notes {
		add(domain.SyncKindNote, note.ID)
	}
	for _, book := range lib.Notebooks {
		add(domain.SyncKindNotebook, book.ID)
	}
	for _, tmpl := range lib.Templates {
		add(domain.SyncKindTemplate, tmpl.ID)
	}
	return index
}
