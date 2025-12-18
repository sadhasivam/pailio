package storage

import "context"

// ObjectStoreProvisioner provides optional lifecycle operations
// for object store containers (buckets, containers, etc).
//
// Implementations are NOT required to support this interface.
// Callers must feature-detect via type assertion.
type ObjectStoreProvisioner interface {

	// EnsureContainer ensures the underlying container
	// (bucket, container, etc) exists.
	//
	// Implementations SHOULD be idempotent.
	EnsureContainer(ctx context.Context) error
}
