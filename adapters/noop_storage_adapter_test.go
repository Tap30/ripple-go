package adapters

import "testing"

func TestNoOpStorageAdapter(t *testing.T) {
	adapter := NewNoOpStorageAdapter()

	if err := adapter.Init(); err != nil {
		t.Fatalf("init: %v", err)
	}
	if err := adapter.Save([]Event{{Name: "e"}}); err != nil {
		t.Fatalf("save: %v", err)
	}
	events, err := adapter.Load()
	if err != nil || len(events) != 0 {
		t.Fatalf("load: %v %v", events, err)
	}
	if err := adapter.Clear(); err != nil {
		t.Fatalf("clear: %v", err)
	}
	if err := adapter.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
}
