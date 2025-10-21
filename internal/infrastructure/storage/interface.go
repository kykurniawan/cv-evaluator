package storage

import "context"

type Service interface {
	Upload(ctx context.Context, path string, content []byte) error
	Get(ctx context.Context, path string) ([]byte, error)
}
