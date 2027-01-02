package engine

import (
	"context"
	"errors"
	"sort"
	"strconv"
	"strings"

	"dotnote/internal/adapters/datasources/repositories/library"
	"dotnote/internal/domain"
	"dotnote/internal/platform/synccrypto"
)

type unusedReporter interface {
	ReportUnused(context.Context, string, []UnusedItem) error
}

type UnusedItem struct {
	EntityID string
	Revision int64
	Since    int64
}

func (e *Engine) reportUnused(ctx context.Context, state domain.SyncState, key synccrypto.LibraryKey) error {
	reporter, ok := e.client.(unusedReporter)
	if !ok {
		return nil
	}
	rows, err := e.store.ListSyncBlobs(ctx)
	if err != nil {
		return err
	}
	items := unusedItems(rows)
	fingerprint := unusedFingerprint(items)
	e.mu.Lock()
	same := e.unusedKnown && e.unusedSent == fingerprint
	e.mu.Unlock()
	if same {
		return nil
	}
	if err := reporter.ReportUnused(ctx, state.LibraryID, items); err != nil && !errors.Is(err, ErrUnavailable) {
		return err
	}
	e.mu.Lock()
	e.unusedKnown = true
	e.unusedSent = fingerprint
	e.mu.Unlock()
	return nil
}

func unusedItems(rows []library.SyncBlob) []UnusedItem {
	items := make([]UnusedItem, 0)
	for _, row := range rows {
		if !blobLive(row) || row.UnreferencedSince == 0 {
			continue
		}
		items = append(items, UnusedItem{EntityID: row.EntityID, Revision: row.Revision, Since: row.UnreferencedSince})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Since != items[j].Since {
			return items[i].Since < items[j].Since
		}
		return items[i].EntityID < items[j].EntityID
	})
	if len(items) > 1000 {
		items = items[:1000]
	}
	return items
}

func unusedFingerprint(items []UnusedItem) string {
	var b strings.Builder
	for _, item := range items {
		b.WriteString(item.EntityID)
		b.WriteByte(':')
		b.WriteString(strconv.FormatInt(item.Revision, 10))
		b.WriteByte(':')
		b.WriteString(strconv.FormatInt(item.Since, 10))
		b.WriteByte(';')
	}
	return b.String()
}
