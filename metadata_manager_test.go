package ripple

import (
	"reflect"
	"testing"
)

func TestMetadataManager(t *testing.T) {
	t.Run("should return nil when empty", func(t *testing.T) {
		m := NewMetadataManager()
		if m.GetAll() != nil {
			t.Fatal("expected nil")
		}
		if !m.IsEmpty() {
			t.Fatal("expected empty")
		}
	})

	t.Run("should store and return all metadata", func(t *testing.T) {
		m := NewMetadataManager()
		m.Set("app", "checkout")
		m.Set("version", 3)
		want := map[string]any{"app": "checkout", "version": 3}
		if got := m.GetAll(); !reflect.DeepEqual(got, want) {
			t.Fatalf("unexpected metadata %v", got)
		}
	})

	t.Run("should return a shallow copy", func(t *testing.T) {
		m := NewMetadataManager()
		m.Set("app", "checkout")
		snapshot := m.GetAll()
		snapshot["app"] = "mutated"
		if got := m.GetAll()["app"]; got != "checkout" {
			t.Fatalf("metadata was mutated: %v", got)
		}
	})

	t.Run("should override values", func(t *testing.T) {
		m := NewMetadataManager()
		m.Set("app", "a")
		m.Set("app", "b")
		if got := m.GetAll()["app"]; got != "b" {
			t.Fatalf("expected b, got %v", got)
		}
	})

	t.Run("should clear all metadata", func(t *testing.T) {
		m := NewMetadataManager()
		m.Set("app", "a")
		m.Clear()
		if m.GetAll() != nil {
			t.Fatal("expected nil after clear")
		}
	})
}
