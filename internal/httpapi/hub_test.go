package httpapi

import (
	"context"
	"encoding/json"
	"slices"
	"testing"
	"time"
)

// a second eviction must reach the client skipped on the first pass
func TestCascadingPresenceRemovals(t *testing.T) {
	h := newHub()
	a := &client{ID: "p1", outbox: make(chan []byte, 2)}
	b := &client{ID: "p2", outbox: make(chan []byte, 1)}
	c := &client{ID: "p3", outbox: make(chan []byte, 1)}
	h.clients[a], h.clients[b], h.clients[c] = true, true, true
	c.outbox <- []byte("full")

	// the first pass fills b's queue and removes c, the next removes b
	h.broadcastPresence(a)
	expectRoster(t, a, "presence.changed", "p1", "p2")
	expectRoster(t, a, "presence.changed", "p1")
	if len(h.clients) != 1 || !h.clients[a] {
		t.Fatal("expected only p1 to remain")
	}
}

// skip the joining client and notify everyone on a later update
func TestBroadcastPresence(t *testing.T) {
	h := newHub()
	a := &client{ID: "p1", outbox: make(chan []byte, 1)}
	b := &client{ID: "p2", outbox: make(chan []byte, 1)}
	h.clients[a], h.clients[b] = true, true

	check := func(c *client) {
		t.Helper()
		select {
		case data := <-c.outbox:
			var event presenceEvent
			if json.Unmarshal(data, &event) != nil || event.Type != "presence.changed" ||
				!slices.Equal(event.Participants, []string{"p1", "p2"}) {
				t.Fatalf("unexpected presence update: %s", data)
			}
		default:
			t.Fatalf("missing presence update for %s", c.ID)
		}
	}

	h.broadcastPresence(b)
	check(a)
	if len(b.outbox) != 0 {
		t.Fatal("joining client received a duplicate update")
	}
	h.broadcastPresence(nil)
	check(a)
	check(b)
}

// check the wire format for snapshots and presence updates
func TestPresencePayload(t *testing.T) {
	h := newHub()
	for _, id := range []string{"p2", "p1"} {
		h.clients[&client{ID: id}] = true
	}
	for _, kind := range []string{"room.snapshot", "presence.changed"} {
		data, err := h.presencePayload(kind)
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(data, &fields); err != nil {
			t.Fatal(err)
		}
		var gotType string
		var ids []string
		if json.Unmarshal(fields["type"], &gotType) != nil || gotType != kind ||
			json.Unmarshal(fields["participants"], &ids) != nil || !slices.Equal(ids, []string{"p1", "p2"}) {
			t.Fatalf("unexpected %s payload: %s", kind, data)
		}
	}
}

// keep empty lists non-nil and participant order stable
func TestParticipants(t *testing.T) {
	h := newHub()
	if got := h.participants(); got == nil || len(got) != 0 {
		t.Fatalf("expected an empty slice, got %#v", got)
	}
	for _, id := range []string{"p3", "p1", "p2"} {
		h.clients[&client{ID: id}] = true
	}
	if got := h.participants(); !slices.Equal(got, []string{"p1", "p2", "p3"}) {
		t.Fatalf("unexpected participants: %v", got)
	}
}

// check that leaving a room does not free an id for reuse
func TestHubParticipantIDs(t *testing.T) {
	h := newHub()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	go h.run(ctx)

	join := func() *client {
		t.Helper()
		c := &client{outbox: make(chan []byte, 32)}
		select {
		case h.register <- c:
		case <-ctx.Done():
			t.Fatal("registration timed out")
		}
		return c
	}
	a, b, c := join(), join(), join()
	select {
	case h.unregister <- b:
	case <-ctx.Done():
		t.Fatal("unregistration timed out")
	}
	d := join()
	// this send waits for the hub to finish assigning ids
	select {
	case h.broadcast <- []byte("ready"):
	case <-ctx.Done():
		t.Fatal("broadcast timed out")
	}
	if a.ID != "p1" || b.ID != "p2" || c.ID != "p3" || d.ID != "p4" {
		t.Fatalf("unexpected IDs: %q %q %q %q", a.ID, b.ID, c.ID, d.ID)
	}
}

// check the first queued event before testing later broadcasts
func expectSnapshot(t *testing.T, c *client, ids ...string) {
	t.Helper()
	expectRoster(t, c, "room.snapshot", ids...)
}

// check the event type and the complete participant list
func expectRoster(t *testing.T, c *client, kind string, ids ...string) {
	t.Helper()
	select {
	case data := <-c.outbox:
		var event presenceEvent
		if json.Unmarshal(data, &event) != nil || event.Type != kind || !slices.Equal(event.Participants, ids) {
			t.Fatalf("got %s, want %s for %v", data, kind, ids)
		}
	case <-time.After(time.Second):
		t.Fatalf("timed out waiting for %s", kind)
	}
}

// check that the sender receives its own broadcast
func TestHubBroadcast(t *testing.T) {
	// arrange
	h := newHub()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go h.run(ctx)

	c := &client{
		outbox: make(chan []byte, 1),
	}

	// act

	h.register <- c
	expectSnapshot(t, c, "p1")

	h.broadcast <- []byte("Hello")

	// assert

	select {
	case message := <-c.outbox:
		if string(message) != "Hello" {
			t.Fatalf("Expected Hello, got %s", message)
		}

	case <-time.After(time.Second):
		t.Fatal("Timed out waiting for broadcast")

	}

}

// deliver the same message to both registered clients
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

	h.register <- alice
	expectSnapshot(t, alice, "p1")
	h.register <- bob
	expectSnapshot(t, bob, "p1", "p2")
	expectRoster(t, alice, "presence.changed", "p1", "p2")

	h.broadcast <- []byte("Hi alice!")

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

// evict a stalled client without blocking its peers
func TestHubRemovesSlowClient(t *testing.T) {
	h := newHub()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	go h.run(ctx)

	alice := &client{outbox: make(chan []byte, 2)}
	bob := &client{outbox: make(chan []byte, 1)}

	for _, c := range []*client{alice, bob} {
		select {
		case h.register <- c:
		case <-ctx.Done():
			t.Fatal("timed out registering clients")
		}
	}

	expectSnapshot(t, alice, "p1")
	expectSnapshot(t, bob, "p1", "p2")
	expectRoster(t, alice, "presence.changed", "p1", "p2")
	bob.outbox <- []byte("Old message")

	// the hub must finish the first broadcast before accepting the second
	// keep bob's queue full until then, regardless of map iteration order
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
		if text == "Hello" {
			expectRoster(t, alice, "presence.changed", "p1")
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
