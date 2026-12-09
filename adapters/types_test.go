package adapters

import (
	"encoding/json"
	"testing"
)

func TestStorageQuotaExceededError(t *testing.T) {
	t.Run("should use the custom message when provided", func(t *testing.T) {
		err := &StorageQuotaExceededError{Message: "custom"}
		if err.Error() != "custom" {
			t.Fatalf("unexpected message %q", err.Error())
		}
	})

	t.Run("should build the default message from counts", func(t *testing.T) {
		err := &StorageQuotaExceededError{Saved: 3, Dropped: 2}
		if err.Error() != "Storage quota exceeded: dropped 2 oldest events, saved 3" {
			t.Fatalf("unexpected message %q", err.Error())
		}
	})
}

func TestPlatformSerialization(t *testing.T) {
	t.Run("should serialize the server platform", func(t *testing.T) {
		raw, _ := json.Marshal(ServerPlatform())
		if string(raw) != `{"type":"server"}` {
			t.Fatalf("unexpected JSON %s", raw)
		}
	})

	t.Run("should serialize web and native platforms", func(t *testing.T) {
		web := &Platform{Type: "web", Browser: &PlatformInfo{Name: "Chrome", Version: "1"}, Device: &PlatformInfo{Name: "Mac", Version: "1"}, OS: &PlatformInfo{Name: "macOS", Version: "1"}}
		raw, _ := json.Marshal(web)
		if string(raw) != `{"type":"web","browser":{"name":"Chrome","version":"1"},"device":{"name":"Mac","version":"1"},"os":{"name":"macOS","version":"1"}}` {
			t.Fatalf("unexpected JSON %s", raw)
		}

		native := &Platform{Type: "native", Device: &PlatformInfo{Name: "Pixel", Version: "1"}, OS: &PlatformInfo{Name: "Android", Version: "1"}}
		raw, _ = json.Marshal(native)
		if string(raw) != `{"type":"native","device":{"name":"Pixel","version":"1"},"os":{"name":"Android","version":"1"}}` {
			t.Fatalf("unexpected JSON %s", raw)
		}
	})
}
