package gcs

import (
	"context"

	"github.com/sadhasivam/pailio/pkg/storage"
)

type driver struct{}

func (d *driver) Open(dsn string) (storage.ObjectStore, error) {
	cfg, err := parseDSN(dsn)
	if err != nil {
		return nil, err
	}

	client, err := newClient(context.Background())
	if err != nil {
		return nil, err
	}

	return &store{
		client: client,
		bucket: cfg.Bucket,
	}, nil
}

func init() {
	storage.Register("gcs", &driver{})
}
