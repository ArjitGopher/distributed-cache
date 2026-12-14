package cache

import "testing"

func TestPutAndGet(t *testing.T) {
	store := New([]string{"node-a", "node-b", "node-c"}, 64)

	entry, ok := store.Put("customer-123", "policy-data")
	if !ok {
		t.Fatal("expected cache put to choose a node")
	}
	if entry.Node == "" {
		t.Fatal("expected entry to include owner node")
	}

	got, err := store.Get("customer-123")
	if err != nil {
		t.Fatalf("expected cache hit: %v", err)
	}
	if got.Value != "policy-data" {
		t.Fatalf("expected value %q, got %q", "policy-data", got.Value)
	}
}

func TestDelete(t *testing.T) {
	store := New([]string{"node-a"}, 8)
	store.Put("key", "value")

	if err := store.Delete("key"); err != nil {
		t.Fatalf("expected delete to succeed: %v", err)
	}
	if _, err := store.Get("key"); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
