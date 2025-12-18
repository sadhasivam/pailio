package storage

import (
	"context"
	"io"
)

// ObjectWriter writes objects to an object store.
type ObjectWriter interface {

	// PutObject writes the contents of stream to the given path.
	//
	// The path is always relative to the store's root
	// (e.g. bucket or container).
	//
	// Implementations should overwrite existing objects atomically
	// where the backend supports it.
	PutObject(ctx context.Context, path string, stream io.Reader, metadata map[string]string) error
}
