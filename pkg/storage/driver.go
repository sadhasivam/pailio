package storage

// Driver implementations are responsible for parsing the
// connection string (DSN), initializing SDK clients, resolving
// authentication via provider defaults, and returning a
// ready-to-use ObjectStore.
type Driver interface {

	// Open initializes a connection to an object store using
	// the provided data source name (DSN).
	//
	// Example DSNs:
	//   s3://my-bucket?region=us-east-1
	//   s3://my-bucket?endpoint=http://localhost:9000
	//   azure://account/container
	//
	Open(dsn string) (ObjectStore, error)
}
