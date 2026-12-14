package hashring

import "testing"

func TestGetNodeIsDeterministic(t *testing.T) {
	ring := New(64)
	ring.AddNode("node-a")
	ring.AddNode("node-b")
	ring.AddNode("node-c")

	first, ok := ring.GetNode("customer-123")
	if !ok {
		t.Fatal("expected a node")
	}

	for i := 0; i < 100; i++ {
		next, ok := ring.GetNode("customer-123")
		if !ok {
			t.Fatal("expected a node")
		}
		if next != first {
			t.Fatalf("expected deterministic node %q, got %q", first, next)
		}
	}
}

func TestRemoveNodeStopsRoutingToNode(t *testing.T) {
	ring := New(32)
	ring.AddNode("node-a")
	ring.AddNode("node-b")
	ring.RemoveNode("node-a")

	for i := 0; i < 100; i++ {
		node, ok := ring.GetNode(string(rune(i)))
		if !ok {
			t.Fatal("expected a node")
		}
		if node == "node-a" {
			t.Fatal("removed node should not receive keys")
		}
	}
}
