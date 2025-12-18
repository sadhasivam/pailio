package cli

import (
	"fmt"

	"github.com/sadhasivam/pailio/pkg/storage"

	// side-effect driver registration
	_ "github.com/sadhasivam/pailio/drivers/azure"
	_ "github.com/sadhasivam/pailio/drivers/gcs"
	_ "github.com/sadhasivam/pailio/drivers/s3"
)

func openStore() (storage.ObjectStore, error) {
	if driver == "" || dsn == "" {
		return nil, fmt.Errorf("driver and dsn are required")
	}
	return storage.Open(driver, dsn)
}
