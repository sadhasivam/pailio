package s3

import (
	"github.com/sadhasivam/pailio/pkg/storage"
)

// driver implements storage.Driver for S3-compatible stores.
type driver struct{}

// Open parses the DSN, initializes the S3 client, and returns a store.
func (d *driver) Open(dsn string) (storage.ObjectStore, error) {
	cfg, err := parseDSN(dsn)
	if err != nil {
		return nil, err
	}

	client, err := newClient(cfg)
	if err != nil {
		return nil, err
	}

	return &store{
		client: client,
		bucket: cfg.Bucket,
	}, nil
}

// Register driver on import.
func init() {
	storage.Register("s3", &driver{})
}
