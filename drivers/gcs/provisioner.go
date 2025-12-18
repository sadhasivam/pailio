package gcs

import (
	"context"

	"cloud.google.com/go/storage"
)

// EnsureContainer ensures bucket exists.
// GCS requires project-level permissions.
func (s *store) EnsureContainer(ctx context.Context) error {
	_, err := s.bucketHandle().Attrs(ctx)
	if err == nil {
		return nil
	}
	if err == storage.ErrBucketNotExist {
		return s.bucketHandle().Create(ctx, "", nil)
	}
	return err
}
