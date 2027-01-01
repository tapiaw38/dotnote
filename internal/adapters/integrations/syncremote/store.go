package syncremote

import "context"

type Object struct {
	Key  string
	Size int64
}

type Store interface {
	Put(ctx context.Context, key string, data []byte) error
	Get(ctx context.Context, key string) ([]byte, error)
	List(ctx context.Context, prefix string, after string) ([]Object, error)
	Delete(ctx context.Context, key string) error
	Flush(ctx context.Context, message string) error
}
