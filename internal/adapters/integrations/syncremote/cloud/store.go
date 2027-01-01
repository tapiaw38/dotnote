package cloud

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"time"

	"dotnote/internal/adapters/integrations/coreapi"
	"dotnote/internal/adapters/integrations/syncremote"
	"dotnote/internal/domain"
)

var (
	ErrSignedOut   = errors.New("cloud storage needs a session")
	ErrQuota       = errors.New("cloud storage quota exceeded")
	ErrEntitlement = errors.New("cloud sync is not included")
	ErrUnreachable = errors.New("cloud storage unreachable")
	ErrInvalidKey  = errors.New("cloud object key invalid")
)

type Session interface {
	AccessToken(context.Context) (string, error)
	Endpoints() domain.CloudEndpoints
}

type Store struct {
	session Session
	core    coreapi.Client
	http    *http.Client
}

func New(session Session, core coreapi.Client, base *http.Client) *Store {
	if base == nil {
		base = &http.Client{Timeout: 30 * time.Second}
	}
	safe := *base
	safe.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &Store{session: session, core: core, http: &safe}
}

func (s *Store) Put(ctx context.Context, key string, data []byte) error {
	signed, err := s.presign(ctx, coreapi.PresignRequest{Operation: "write", ObjectKey: key, SizeBytes: int64(len(data))})
	if err != nil {
		return err
	}
	return s.transfer(ctx, signed, bytes.NewReader(data), nil)
}

func (s *Store) Get(ctx context.Context, key string) ([]byte, error) {
	signed, err := s.presign(ctx, coreapi.PresignRequest{Operation: "read", ObjectKey: key})
	if err != nil {
		return nil, err
	}
	var body []byte
	if err := s.transfer(ctx, signed, nil, &body); err != nil {
		return nil, err
	}
	return body, nil
}

func (s *Store) Delete(ctx context.Context, key string) error {
	signed, err := s.presign(ctx, coreapi.PresignRequest{Operation: "delete", ObjectKey: key})
	if err != nil {
		return err
	}
	return s.transfer(ctx, signed, nil, nil)
}

func (s *Store) Flush(context.Context, string) error { return nil }

func (s *Store) List(ctx context.Context, prefix, after string) ([]syncremote.Object, error) {
	if after != "" {
		return nil, ErrUnreachable
	}
	if prefix == "" || prefix == "v1" {
		prefix = "v1/"
	}
	if !domain.ValidRemoteKey(prefix) {
		return nil, ErrInvalidKey
	}
	signed, err := s.presign(ctx, coreapi.PresignRequest{Operation: "list", ObjectKey: prefix})
	if err != nil {
		return nil, err
	}
	return s.listObjects(ctx, signed, prefix)
}
