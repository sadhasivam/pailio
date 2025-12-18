package azure

import (
	"github.com/sadhasivam/pailio/pkg/storage"
)

type driver struct{}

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
		serviceClient: client,
		container:     cfg.Container,
	}, nil
}

func init() {
	storage.Register("azure", &driver{})
}
