package httpapi

import (
	"context"
	"testing"
	"time"
)

func TestHubBroadcast(t *testing.T) {
	// Arrange
	h := newHub()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go h.run(ctx)

	c := &client{
		outbox: make(chan []byte, 1),
	}

	// Act

	h.register <- c

	h.broadcast <- []byte("Hello")

	// Assert

	select {
	case message := <-c.outbox:
		if string(message) != "Hello" {
			t.Fatalf("Expected Hello, got %s", message)
		}

	case <-time.After(time.Second):
		t.Fatal("Timed out waiting for broadcast")

	}

}

func TestHubBroadcastMultipleClients(t *testing.T) {
	h := newHub()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go h.run(ctx)

	alice := &client{
		outbox: make(chan []byte, 1),
	}

	bob := &client{
		outbox: make(chan []byte, 1),
	}

	clients := []*client{alice, bob}

	// Register both clients
	h.register <- alice
	h.register <- bob

	// Broadcast one message
	h.broadcast <- []byte("Hi alice!")

	// Verify both clients received it
	for _, c := range clients {
		select {
		case message := <-c.outbox:
			if string(message) != "Hi alice!" {
				t.Fatalf("Expected Hi alice!, got %s", message)
			}

		case <-time.After(time.Second):
			t.Fatal("Timed out waiting for broadcast")

		}
	}
}

func TestHubRemovesSlowClient(t *testing.T) {
	h := newHub()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	go h.run(ctx)

	alice := &client{outbox: make(chan []byte, 1)}
	bob := &client{outbox: make(chan []byte, 1)}
	bob.outbox <- []byte("Old message")

	for _, c := range []*client{alice, bob} {
		select {
		case h.register <- c:
		case <-ctx.Done():
			t.Fatal("timed out registering clients")
		}
	}

	// The hub must finish the first broadcast before accepting the second.
	// Keep Bob's queue full until then, regardless of map iteration order.
	for _, text := range []string{"Hello", "Still here"} {
		select {
		case h.broadcast <- []byte(text):
		case <-ctx.Done():
			t.Fatal("hub blocked during broadcast")
		}
		select {
		case got, ok := <-alice.outbox:
			if !ok || string(got) != text {
				t.Fatalf("Alice got %q, want %q", got, text)
			}
		case <-ctx.Done():
			t.Fatal("timed out waiting for Alice")
		}
	}

	select {
	case got, ok := <-bob.outbox:
		if !ok || string(got) != "Old message" {
			t.Fatalf("Bob lost his queued message, got %q", got)
		}
	default:
		t.Fatal("Bob's queued message is missing")
	}

	select {
	case _, ok := <-bob.outbox:
		if ok {
			t.Fatal("Bob received an extra message")
		}
	default:
		t.Fatal("Bob's outbox is still open")
	}
}
