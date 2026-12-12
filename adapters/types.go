package adapters

import "fmt"

// SdkInfo contains information about the tracking SDK sending an event.
type SdkInfo struct {
	// Name is the SDK package name (e.g. "ripple-go").
	Name string `json:"name"`
	// Version is the SDK version.
	Version string `json:"version"`
}

// PlatformInfo describes a platform component (browser, device, os).
type PlatformInfo struct {
	// Name of the component (e.g. "Chrome", "iOS").
	Name string `json:"name"`
	// Version of the component.
	Version string `json:"version"`
}

// Platform is a discriminated union describing the runtime.
//
// Server platform: Type = "server" and no component fields set.
// Native platform: Type = "native" with Device and OS.
// Web platform: Type = "web" with Browser, Device and OS.
type Platform struct {
	Type    string        `json:"type"`
	Browser *PlatformInfo `json:"browser,omitempty"`
	Device  *PlatformInfo `json:"device,omitempty"`
	OS      *PlatformInfo `json:"os,omitempty"`
}

// ServerPlatform returns the server platform descriptor.
func ServerPlatform() *Platform {
	return &Platform{Type: "server"}
}

// Event represents a tracked event.
type Event struct {
	Name          string         `json:"name"`
	Payload       map[string]any `json:"payload"`
	Metadata      map[string]any `json:"metadata"`
	Platform      *Platform      `json:"platform"`
	SDK           SdkInfo        `json:"sdk"`
	IssuedAt      int64          `json:"issuedAt"`
	AnonymousID   string         `json:"anonymousId"`
	EventID       string         `json:"eventId"`
	SchemaVersion *string        `json:"schemaVersion"`
	UserID        *string        `json:"userId"`
}

// EventMetadata contains optional event metadata.
type EventMetadata = map[string]any

// StorageQuotaExceededError indicates that the storage quota has been exceeded.
// Storage adapters should return this error when they cannot save events due to
// quota limits. The dispatcher logs this as a warning instead of an error.
type StorageQuotaExceededError struct {
	Message string
	// Saved is the number of events persisted after reducing the data.
	Saved int
	// Dropped is the number of events dropped to fit the quota.
	Dropped int
}

func (e *StorageQuotaExceededError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return fmt.Sprintf("Storage quota exceeded: dropped %d oldest events, saved %d", e.Dropped, e.Saved)
}
