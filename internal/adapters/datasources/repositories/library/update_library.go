package library

import (
	"context"

	"dotnote/internal/adapters/datasources/libraryformat"
	"dotnote/internal/domain"
)

func (r *repository) UpdateLibrary(ctx context.Context, change func(*domain.Library) (bool, error)) error {
	r.writeMu.Lock()
	defer r.writeMu.Unlock()
	lib, err := r.GetLibrary(ctx)
	if err != nil {
		return err
	}
	before := noteIDSet(lib.Notes)
	changed, err := change(lib)
	if err != nil || !changed {
		return err
	}
	encoded, err := libraryformat.MarshalLibrary(lib)
	if err != nil {
		return err
	}
	if err := libraryformat.ValidateJSON(encoded); err != nil {
		return &InvalidDataError{Cause: err}
	}
	return r.saveChanges(ctx, lib, before)
}

func noteIDSet(notes []domain.Note) map[string]struct{} {
	ids := make(map[string]struct{}, len(notes))
	for i := range notes {
		ids[notes[i].ID] = struct{}{}
	}
	return ids
}

func removedNoteIDs(before map[string]struct{}, after []domain.Note) []string {
	kept := noteIDSet(after)
	removed := []string{}
	for id := range before {
		if _, ok := kept[id]; !ok {
			removed = append(removed, id)
		}
	}
	return removed
}
