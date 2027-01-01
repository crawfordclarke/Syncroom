//go:build integration

package httpapi

import (
	"context"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

// exercise the real heartbeat interval without slowing down unit tests
func TestHeartbeatRemovesSilentPeer(t *testing.T) {
	h := Routes()
	if w := roomRequest(h, "POST", "/rooms", `{"name":"Studio"}`); w.Code != 201 {
		t.Fatal(w.Code)
	}
	server := httptest.NewServer(h)
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	join := func(opts *websocket.DialOptions) *websocket.Conn {
		t.Helper()
		c, _, err := websocket.Dial(ctx, "ws"+server.URL[4:]+"/rooms/r1/ws", opts)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { c.CloseNow() })
		var snapshot presenceEvent
		if err := wsjson.Read(ctx, c, &snapshot); err != nil || snapshot.Type != "room.snapshot" {
			t.Fatalf("snapshot: %v, %v", snapshot, err)
		}
		return c
	}
	active := join(nil)
	var pinged atomic.Bool
	silent := join(&websocket.DialOptions{
		OnPingReceived: func(context.Context, []byte) bool {
			pinged.Store(true)
			return false
		},
	})
	silent.CloseRead(ctx)
	expectPresence(t, ctx, active, "p1", "p2")
	expectPresence(t, ctx, active, "p1")
	if !pinged.Load() {
		t.Fatal("peer disappeared before receiving a ping")
	}
	if err := wsjson.Write(ctx, active, messageEvent{Type: "message.send", Text: "still here"}); err != nil {
		t.Fatal(err)
	}
	expectMessage(t, ctx, active, "still here")
}
