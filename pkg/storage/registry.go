package storage

import (
	"fmt"
	"sync"
)

// This registry is modeled after database/sql and allows
// storage drivers to self-register via init().
var (
	driversMu sync.RWMutex
	drivers   = make(map[string]Driver)
)

// Register registers a storage driver under the provided name.
// It is typically called from the driver's init() function.
//
// Example:
//
//	func init() {
//	    storage.Register("s3", &s3Driver{})
//	}
func Register(name string, driver Driver) {
	if name == "" {
		panic("storage: Register called with empty driver name")
	}
	if driver == nil {
		panic("storage: Register called with nil driver")
	}

	driversMu.Lock()
	defer driversMu.Unlock()

	if _, exists := drivers[name]; exists {
		panic("storage: Register called twice for driver " + name)
	}

	drivers[name] = driver
}

// Open opens a connection to an object store using the named driver.
//
// Drivers are expected to resolve authentication and connection
// details using the underlying provider SDK defaults.
//
// Example:
//
//	store, err := storage.Open("s3", "s3://my-bucket?region=us-east-1")
func Open(driverName string, dsn string) (ObjectStore, error) {
	driversMu.RLock()
	driver, ok := drivers[driverName]
	driversMu.RUnlock()

	if !ok {
		return nil, fmt.Errorf(
			"storage: unknown driver %q (forgotten import?)",
			driverName,
		)
	}

	return driver.Open(dsn)
}
