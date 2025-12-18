package storage

// Composite Convenience Interface
// --------------------------------
//
// ObjectStore represents the common case where all capabilities
// are supported by the backend.
type ObjectStore interface {
	ObjectWriter
	ObjectReader
	ObjectLister
	ObjectDeleter
}
