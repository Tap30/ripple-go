package adapters

// StorageAdapter is an interface for event persistence.
// Implement this interface to use custom storage backends (database, Redis, S3, etc.).
// All methods must be idempotent and handle errors gracefully.
type StorageAdapter interface {
	// Init prepares storage resources.
	// Called during client initialization, before persisted events are restored.
	Init() error

	// Save persists events to storage.
	//
	// Returns a *StorageQuotaExceededError when the quota is exceeded and
	// events were dropped after saving the reduced data.
	Save(events []Event) error

	// Load retrieves persisted events from storage.
	Load() ([]Event, error)

	// Clear removes all persisted events from storage.
	Clear() error

	// Close releases any resources held by the storage adapter.
	// Called when the client is disposed.
	Close() error
}
