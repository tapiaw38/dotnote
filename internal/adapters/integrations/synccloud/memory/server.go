package memory

import (
	"context"
	"sync"

	"dotnote/internal/adapters/integrations/synccloud"
)

type Hook func(context.Context, string, string) error

type Server struct {
	mu         sync.Mutex
	library    *synccloud.Library
	entities   map[string]synccloud.RemoteChange
	objects    map[string]*object
	quota      int64
	hook       Hook
	compress   bool
	compressOn bool
	unused     []synccloud.UnusedItem
	reportedAt int64
}

type object struct {
	data  []byte
	state string
}

type Client struct{ server *Server }

func NewServer(quotaBytes int64) *Server {
	return &Server{quota: quotaBytes, entities: map[string]synccloud.RemoteChange{}, objects: map[string]*object{}}
}

func (s *Server) Client() *Client { return &Client{server: s} }

func (s *Server) SetHook(hook Hook) { s.mu.Lock(); defer s.mu.Unlock(); s.hook = hook }

func (s *Server) invoke(ctx context.Context, operation, phase string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	hook := s.hook
	s.mu.Unlock()
	if hook != nil {
		return hook(ctx, operation, phase)
	}
	return nil
}

func (s *Server) requireLibrary(id string) error {
	if s.library == nil {
		return synccloud.ErrLibraryMissing
	}
	if s.library.LibraryID != id {
		return synccloud.ErrLibraryMismatch
	}
	return nil
}

func (s *Server) usage() (int64, int64) {
	var active, total int64
	for _, obj := range s.objects {
		size := int64(len(obj.data))
		total += size
		if obj.state != "superseded" {
			active += size
		}
	}
	return active, total
}

var _ synccloud.Client = (*Client)(nil)
