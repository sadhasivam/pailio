package gcs

import (
	"context"

	"cloud.google.com/go/storage"
)

func newClient(ctx context.Context) (*storage.Client, error) {
	// Uses GOOGLE_APPLICATION_CREDENTIALS automatically
	return storage.NewClient(ctx)
}
