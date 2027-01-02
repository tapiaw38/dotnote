package engine

import (
	"context"

	"dotnote/internal/adapters/integrations/synccloud"
)

func (c cloudClient) ReportUnused(ctx context.Context, libraryID string, items []UnusedItem) error {
	payload := make([]synccloud.UnusedItem, len(items))
	for i, item := range items {
		payload[i] = synccloud.UnusedItem{EntityID: item.EntityID, Revision: item.Revision, Since: item.Since}
	}
	_, err := c.inner.ReportUnused(ctx, libraryID, payload)
	return mapCloud(err)
}

func (c cloudClient) ListUnused(ctx context.Context) (synccloud.UnusedList, error) {
	list, err := c.inner.ListUnused(ctx)
	return list, mapCloud(err)
}

func (c cloudClient) DeleteUnused(ctx context.Context, items []synccloud.UnusedRef) (synccloud.UnusedDelete, error) {
	out, err := c.inner.DeleteUnused(ctx, items)
	return out, mapCloud(err)
}

func (c cloudClient) PutPreferences(ctx context.Context, enabled bool) (bool, error) {
	value, err := c.inner.PutPreferences(ctx, enabled)
	return value, mapCloud(err)
}

func (c cloudClient) GetPreferences(ctx context.Context) (bool, error) {
	value, err := c.inner.GetPreferences(ctx)
	return value, mapCloud(err)
}
