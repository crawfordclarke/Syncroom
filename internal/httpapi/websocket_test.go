package httpapi

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"slices"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

// check snapshots, message filtering and delivery to both clients
func TestRoomWebSocket(t *testing.T) {
	h := Routes()
	server := httptest.NewServer(h)
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	url := "ws" + server.URL[len("http"):] + "/rooms/r1/ws"

	if c, res, err := websocket.Dial(ctx, url, nil); err == nil {
		c.CloseNow()
		t.Fatal("accepted a missing room")
	} else if res == nil || res.StatusCode != 404 {
		t.Fatalf("expected 404, got %v (%v)", res, err)
	}

	if w := roomRequest(h, "POST", "/rooms", `{"name":"Studio"}`); w.Code != 201 {
		t.Fatalf("create: %d", w.Code)
	}
	c, _, err := websocket.Dial(ctx, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.CloseNow()
	var snapshot struct {
		Type         string
		Participants []string
	}
	if err := wsjson.Read(ctx, c, &snapshot); err != nil {
		t.Fatal(err)
	}
	if snapshot.Type != "room.snapshot" || !slices.Equal(snapshot.Participants, []string{"p1"}) {
		t.Fatalf("unexpected snapshot: %#v", snapshot)
	}
	// confirm the first client is registered before the second one sends
	if err := wsjson.Write(ctx, c, map[string]string{"type": "message.send", "text": "ready"}); err != nil {
		t.Fatal(err)
	}
	expectMessage(t, ctx, c, "ready")
	peer, _, err := websocket.Dial(ctx, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer peer.CloseNow()
	if err := wsjson.Read(ctx, peer, &snapshot); err != nil {
		t.Fatal(err)
	}
	if snapshot.Type != "room.snapshot" || !slices.Equal(snapshot.Participants, []string{"p1", "p2"}) {
		t.Fatalf("unexpected second snapshot: %#v", snapshot)
	}
	expectPresence(t, ctx, c, "p1", "p2")
	for _, raw := range []string{
		`{"type":"message.send","text":"hello","extra":"discard"}`,
		`{"type":`,
		`{"type":"message.received","text":"spoof"}`,
		`{"type":"unknown","text":"ignore"}`,
		`{"type":"message.send"}`,
		`{"type":"message.send","text":""}`,
		`{"type":"message.send","text":"still connected"}`,
	} {
		if err := peer.Write(ctx, websocket.MessageText, []byte(raw)); err != nil {
			t.Fatal(err)
		}
	}
	// any forwarded invalid frame would arrive before the final valid event
	for _, text := range []string{"hello", "still connected"} {
		expectMessage(t, ctx, peer, text)
		expectMessage(t, ctx, c, text)
	}
	peer.CloseNow()
	expectPresence(t, ctx, c, "p1")
	c.CloseRead(ctx)
	if err := c.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	if err := c.Close(websocket.StatusNormalClosure, ""); err != nil {
		t.Fatal(err)
	}
}

// verify the remaining client sees joins and departures
func expectPresence(t *testing.T, ctx context.Context, c *websocket.Conn, ids ...string) {
	t.Helper()
	var event presenceEvent
	if err := wsjson.Read(ctx, c, &event); err != nil {
		t.Fatalf("waiting for presence %v: %v", ids, err)
	}
	if event.Type != "presence.changed" || !slices.Equal(event.Participants, ids) {
		t.Fatalf("got %+v, want presence for %v", event, ids)
	}
}

// verify the next text frame contains only the expected event fields
func expectMessage(t *testing.T, ctx context.Context, c *websocket.Conn, want string) {
	t.Helper()
	kind, data, err := c.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var event map[string]string
	if kind != websocket.MessageText || json.Unmarshal(data, &event) != nil ||
		len(event) != 2 || event["type"] != "message.received" || event["text"] != want {
		t.Fatalf("got frame %v %q, want message.received with text %q", kind, data, want)
	}
}
