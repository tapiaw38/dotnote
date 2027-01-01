package engine

import (
	"context"
	"errors"

	"dotnote/internal/domain"
	"dotnote/internal/platform/synccodec"
	"dotnote/internal/platform/synccrypto"
)

func (e *Engine) openChanges(ctx context.Context, state domain.SyncState, userID string, key synccrypto.LibraryKey, changes []RemoteChange) ([]opened, error) {
	bases, err := e.store.ListSyncBases(ctx)
	if err != nil {
		return nil, err
	}
	lib, err := e.store.GetLibrary(ctx)
	if err != nil {
		return nil, err
	}
	index := identityMap(key, lib, bases)
	baseRev := map[string]int64{}
	for _, base := range bases {
		baseRev[base.Kind+"\x00"+base.ID] = base.Revision
	}
	objects, err := e.downloadObjects(ctx, state.LibraryID, changes)
	if err != nil {
		return nil, err
	}
	items := make([]opened, 0, len(changes))
	for _, change := range changes {
		item, err := openOne(key, userID, state.LibraryID, change, objects, index, baseRev)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (e *Engine) downloadObjects(ctx context.Context, libraryID string, changes []RemoteChange) (map[string][]byte, error) {
	ids := []string{}
	seen := map[string]bool{}
	for _, change := range changes {
		if change.Deleted || change.ObjectID == "" || seen[change.ObjectID] {
			continue
		}
		seen[change.ObjectID] = true
		ids = append(ids, change.ObjectID)
	}
	out := map[string][]byte{}
	for start := 0; start < len(ids); start += 100 {
		end := start + 100
		if end > len(ids) {
			end = len(ids)
		}
		batch, err := e.client.Download(ctx, libraryID, ids[start:end])
		if err != nil {
			err = classify(err)
			if errors.Is(err, ErrObjectMissing) {
				return nil, temporary()
			}
			return nil, err
		}
		for _, object := range batch {
			out[object.ID] = object.Data
		}
	}
	if len(out) != len(ids) {
		return nil, temporary()
	}
	return out, nil
}

func openOne(key synccrypto.LibraryKey, userID, libraryID string, change RemoteChange, objects map[string][]byte, index map[string]domain.SyncKey, baseRev map[string]int64) (opened, error) {
	if change.Deleted {
		found, ok := index[change.EntityID]
		if !ok {
			return opened{change: change, ignore: true}, nil
		}
		if change.Revision < baseRev[found.Kind+"\x00"+found.ID] {
			return opened{}, pause("library_changed")
		}
		return opened{change: change, kind: found.Kind, id: found.ID}, nil
	}
	blob, ok := objects[change.ObjectID]
	if !ok {
		return opened{}, temporary()
	}
	plain, err := synccrypto.Open(key, synccrypto.ObjectAAD{UserID: userID, LibraryID: libraryID, EntityID: change.EntityID, ObjectID: change.ObjectID, Revision: uint64(change.Revision)}, blob)
	if err != nil {
		return opened{}, pause("content")
	}
	raw, err := synccrypto.Decompress(plain)
	if err != nil {
		return opened{}, pause("content")
	}
	kind, id, err := synccodec.Peek(raw)
	if errors.Is(err, synccodec.ErrUnsupportedFormat) {
		return opened{}, pause("format")
	}
	if err != nil {
		return opened{}, pause("content")
	}
	if key.EntityID(kind, id) != change.EntityID {
		return opened{}, pause("content")
	}
	if change.Revision < baseRev[kind+"\x00"+id] {
		return opened{}, pause("library_changed")
	}
	item := opened{change: change, kind: kind, id: id, content: string(raw)}
	switch kind {
	case synccodec.KindNote:
		note, err := synccodec.DecodeNote(raw, id)
		if err != nil {
			return opened{}, decodePause(err)
		}
		item.note = &note
	case synccodec.KindNotebook:
		book, err := synccodec.DecodeNotebook(raw, id)
		if err != nil {
			return opened{}, decodePause(err)
		}
		item.book = &book
	case synccodec.KindTemplate:
		tmpl, err := synccodec.DecodeTemplate(raw, id)
		if err != nil {
			return opened{}, decodePause(err)
		}
		item.tmpl = &tmpl
	}
	return item, nil
}

func decodePause(err error) error {
	if errors.Is(err, synccodec.ErrUnsupportedFormat) {
		return pause("format")
	}
	return pause("content")
}
