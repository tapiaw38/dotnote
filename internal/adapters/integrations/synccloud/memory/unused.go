package memory

import (
	"context"
	"time"

	"dotnote/internal/adapters/integrations/synccloud"
)

func (c *Client) GetPreferences(ctx context.Context) (bool, error) {
	if err := c.server.invoke(ctx, "GetPreferences", "before"); err != nil {
		return true, err
	}
	c.server.mu.Lock()
	enabled := true
	if c.server.compressOn {
		enabled = c.server.compress
	}
	c.server.mu.Unlock()
	return enabled, c.server.invoke(ctx, "GetPreferences", "after")
}

func (c *Client) PutPreferences(ctx context.Context, enabled bool) (bool, error) {
	if err := c.server.invoke(ctx, "PutPreferences", "before"); err != nil {
		return enabled, err
	}
	c.server.mu.Lock()
	c.server.compress = enabled
	c.server.compressOn = true
	c.server.mu.Unlock()
	return enabled, c.server.invoke(ctx, "PutPreferences", "after")
}

func (c *Client) ReportUnused(ctx context.Context, libraryID string, items []synccloud.UnusedItem) (int, error) {
	s := c.server
	if err := s.invoke(ctx, "ReportUnused", "before"); err != nil {
		return 0, err
	}
	s.mu.Lock()
	if err := s.requireLibrary(libraryID); err != nil {
		s.mu.Unlock()
		return 0, err
	}
	kept := make([]synccloud.UnusedItem, 0, len(items))
	for _, item := range items {
		row, ok := s.entities[item.EntityID]
		if !ok || row.Deleted || row.Revision != item.Revision {
			continue
		}
		kept = append(kept, item)
	}
	s.unused = kept
	s.reportedAt = time.Now().UnixMilli()
	count := len(kept)
	s.mu.Unlock()
	return count, s.invoke(ctx, "ReportUnused", "after")
}

func (c *Client) ListUnused(ctx context.Context) (synccloud.UnusedList, error) {
	s := c.server
	if err := s.invoke(ctx, "ListUnused", "before"); err != nil {
		return synccloud.UnusedList{}, err
	}
	s.mu.Lock()
	out := synccloud.UnusedList{Items: []synccloud.UnusedEntry{}}
	if s.reportedAt != 0 {
		at := s.reportedAt
		out.ReportedAt = &at
	}
	for _, item := range s.unused {
		row := s.entities[item.EntityID]
		size := int64(0)
		if obj := s.objects[row.ObjectID]; obj != nil {
			size = int64(len(obj.data))
		}
		out.Items = append(out.Items, synccloud.UnusedEntry{EntityID: item.EntityID, Revision: item.Revision, SizeBytes: size, Since: item.Since})
		out.Bytes += size
	}
	out.Count = len(out.Items)
	s.mu.Unlock()
	return out, s.invoke(ctx, "ListUnused", "after")
}

func (c *Client) DeleteUnused(ctx context.Context, items []synccloud.UnusedRef) (synccloud.UnusedDelete, error) {
	s := c.server
	if err := s.invoke(ctx, "DeleteUnused", "before"); err != nil {
		return synccloud.UnusedDelete{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.library == nil {
		return synccloud.UnusedDelete{}, synccloud.ErrLibraryMissing
	}
	index := map[string]synccloud.UnusedItem{}
	for _, item := range s.unused {
		index[item.EntityID] = item
	}
	var out synccloud.UnusedDelete
	for _, item := range items {
		reported, ok := index[item.EntityID]
		row := s.entities[item.EntityID]
		if !ok || reported.Revision != item.Revision || row.Deleted || row.Revision != item.Revision {
			out.Skipped++
			continue
		}
		if obj := s.objects[row.ObjectID]; obj != nil {
			out.FreedBytes += int64(len(obj.data))
			obj.state = "superseded"
		}
		s.library.LastSeq++
		s.entities[item.EntityID] = synccloud.RemoteChange{EntityID: item.EntityID, Revision: row.Revision + 1, Seq: s.library.LastSeq, Deleted: true, UpdatedAt: time.Now().UTC()}
		out.Deleted++
	}
	return out, nil
}
