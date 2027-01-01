package engine

import (
	"context"

	"dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"
)

func (e *Engine) applyOpened(ctx context.Context, state domain.SyncState, cursor int64, items []opened) (bool, error) {
	bases, err := e.store.ListSyncBases(ctx)
	if err != nil {
		return false, err
	}
	inflight, err := e.store.ListSyncInflight(ctx)
	if err != nil {
		return false, err
	}
	starterNotes, starterBooks, err := e.store.StarterIDs(ctx)
	if err != nil {
		return false, err
	}
	first := state.Cursor == 0 && len(bases) == 0
	wanted := wantedBases(bases, items)
	changed := false
	now := float64(e.clock.Now().UnixMilli())
	err = e.store.ApplyRemote(ctx, state.LibraryID, wanted, func(lib *domain.Library, current []domain.SyncBase) (*domain.Library, []domain.SyncBase, int64, []domain.SyncKey, error) {
		before := lib.Clone()
		index := baseIndex(current)
		flight := inflightIndex(inflight)
		next := append([]domain.SyncBase(nil), current...)
		for _, item := range orderOpened(items) {
			if item.ignore {
				continue
			}
			updated, base, err := mergeItem(lib, index, flight, item, now)
			if err != nil {
				return nil, nil, 0, nil, err
			}
			next = replaceBase(next, base)
			index[base.Kind+"\x00"+base.ID] = base
			lib = updated
		}
		if first {
			removeStarters(lib, items, starterNotes, starterBooks)
		}
		lib.RepairSyncReferences()
		changed = !librarySame(before, lib)
		return lib, next, cursor, settledKeys(lib, next), nil
	})
	if err != nil {
		return false, err
	}
	for _, item := range items {
		if item.ignore {
			continue
		}
		for _, flight := range inflight {
			if flight.Kind == item.kind && flight.ID == item.id && flight.ObjectID == item.change.ObjectID && item.change.ObjectID != "" {
				_ = e.store.ClearSyncInflight(ctx, flight.Kind, flight.ID)
			}
		}
	}
	return changed, nil
}

func wantedBases(bases []domain.SyncBase, items []opened) []domain.SyncBase {
	seen := map[string]bool{}
	out := []domain.SyncBase{}
	add := func(kind, id string) {
		key := kind + "\x00" + id
		if kind == "" || seen[key] {
			return
		}
		seen[key] = true
		out = append(out, domain.SyncBase{Kind: kind, ID: id})
	}
	for _, base := range bases {
		add(base.Kind, base.ID)
	}
	for _, item := range items {
		if !item.ignore {
			add(item.kind, item.id)
		}
	}
	return out
}

func baseIndex(bases []domain.SyncBase) map[string]domain.SyncBase {
	index := map[string]domain.SyncBase{}
	for _, base := range bases {
		index[base.Kind+"\x00"+base.ID] = base
	}
	return index
}

func inflightIndex(items []library.SyncInflight) map[string]library.SyncInflight {
	index := map[string]library.SyncInflight{}
	for _, item := range items {
		index[item.Kind+"\x00"+item.ID] = item
	}
	return index
}

func replaceBase(bases []domain.SyncBase, base domain.SyncBase) []domain.SyncBase {
	for i := range bases {
		if bases[i].Kind == base.Kind && bases[i].ID == base.ID {
			bases[i] = base
			return bases
		}
	}
	return append(bases, base)
}

func orderOpened(items []opened) []opened {
	var books, tmpls, notes, deletes []opened
	for _, item := range items {
		if item.ignore {
			continue
		}
		if item.change.Deleted {
			deletes = append(deletes, item)
			continue
		}
		switch item.kind {
		case domain.SyncKindNotebook:
			books = append(books, item)
		case domain.SyncKindTemplate:
			tmpls = append(tmpls, item)
		default:
			notes = append(notes, item)
		}
	}
	out := append([]opened{}, books...)
	out = append(out, tmpls...)
	out = append(out, notes...)
	return append(out, deletes...)
}
