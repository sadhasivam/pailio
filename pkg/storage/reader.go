package storage

import (
	"context"
	"io"
)

// ObjectReader reads objects from an object store.
type ObjectReader interface {

	// GetObject returns a reader for the object at the given path.
	// The caller is responsible for closing the returned ReadCloser.
	GetObject(ctx context.Context, path string) (io.ReadCloser, error)

	// Exists returns true if an object exists at the given path.
	Exists(ctx context.Context, path string) (bool, error)
}
