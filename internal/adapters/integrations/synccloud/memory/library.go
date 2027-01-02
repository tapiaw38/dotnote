package memory

import (
	"context"
	"dotnote/internal/adapters/integrations/synccloud"
)

func (c *Client) GetLibrary(ctx context.Context) (*synccloud.Library, error) {
	s := c.server
	if err := s.invoke(ctx, "GetLibrary", "before"); err != nil {
		return nil, err
	}
	s.mu.Lock()
	var out *synccloud.Library
	if s.library != nil {
		copy := *s.library
		enabled := true
		if s.compressOn {
			enabled = s.compress
		}
		copy.CompressImages = &enabled
		out = &copy
	}
	s.mu.Unlock()
	if err := s.invoke(ctx, "GetLibrary", "after"); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) CreateLibrary(ctx context.Context, lib synccloud.Library) (*synccloud.Library, error) {
	s := c.server
	if err := s.invoke(ctx, "CreateLibrary", "before"); err != nil {
		return nil, err
	}
	s.mu.Lock()
	if s.library != nil {
		s.mu.Unlock()
		return nil, synccloud.ErrLibraryExists
	}
	lib.LastSeq = 0
	s.library = &lib
	out := lib
	s.mu.Unlock()
	if err := s.invoke(ctx, "CreateLibrary", "after"); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DeleteLibrary(ctx context.Context, id string) error {
	s := c.server
	if err := s.invoke(ctx, "DeleteLibrary", "before"); err != nil {
		return err
	}
	s.mu.Lock()
	if s.library != nil && s.library.LibraryID != id {
		s.mu.Unlock()
		return synccloud.ErrLibraryMismatch
	}
	if s.library != nil {
		s.library = nil
		s.entities = map[string]synccloud.RemoteChange{}
		for _, obj := range s.objects {
			obj.state = "superseded"
		}
	}
	s.mu.Unlock()
	return s.invoke(ctx, "DeleteLibrary", "after")
}
