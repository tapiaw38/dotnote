package memory

import (
	"bytes"
	"context"
	"dotnote/internal/adapters/integrations/synccloud"
)

func (c *Client) Upload(ctx context.Context, id string, objects []synccloud.Object) error {
	s := c.server
	if err := s.invoke(ctx, "Upload", "before"); err != nil {
		return err
	}
	s.mu.Lock()
	if err := s.requireLibrary(id); err != nil {
		s.mu.Unlock()
		return err
	}
	active, total := s.usage()
	seen := map[string]bool{}
	for _, item := range objects {
		if item.ID == "" || seen[item.ID] {
			s.mu.Unlock()
			return synccloud.ErrObjectInvalid
		}
		seen[item.ID] = true
		if prior := s.objects[item.ID]; prior != nil {
			if prior.state != "pending" || len(prior.data) != len(item.Data) {
				s.mu.Unlock()
				return synccloud.ErrObjectInvalid
			}
			continue
		}
		active += int64(len(item.Data))
		total += int64(len(item.Data))
	}
	if s.quota > 0 && (active > s.quota || total > 2*s.quota) {
		s.mu.Unlock()
		return synccloud.ErrQuota
	}
	for _, item := range objects {
		if s.objects[item.ID] == nil {
			s.objects[item.ID] = &object{data: bytes.Clone(item.Data), state: "pending"}
		} else {
			s.objects[item.ID].data = bytes.Clone(item.Data)
		}
	}
	s.mu.Unlock()
	return s.invoke(ctx, "Upload", "after")
}

func (c *Client) Download(ctx context.Context, id string, ids []string) ([]synccloud.Object, error) {
	s := c.server
	if err := s.invoke(ctx, "Download", "before"); err != nil {
		return nil, err
	}
	s.mu.Lock()
	if err := s.requireLibrary(id); err != nil {
		s.mu.Unlock()
		return nil, err
	}
	out := make([]synccloud.Object, 0, len(ids))
	for _, objectID := range ids {
		obj := s.objects[objectID]
		if obj == nil || obj.state == "pending" {
			s.mu.Unlock()
			return nil, synccloud.ErrObjectMissing
		}
		out = append(out, synccloud.Object{ID: objectID, Data: bytes.Clone(obj.data)})
	}
	s.mu.Unlock()
	if err := s.invoke(ctx, "Download", "after"); err != nil {
		return nil, err
	}
	return out, nil
}
