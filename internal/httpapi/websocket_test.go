package httpapi

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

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
	if snapshot.Type != "room.snapshot" || snapshot.Participants == nil || len(snapshot.Participants) != 0 {
		t.Fatalf("unexpected snapshot: %#v", snapshot)
	}
	c.CloseRead(ctx)
	for _, text := range []string{"hello", "still connected"} {
		if err := c.Write(ctx, websocket.MessageText, []byte(text)); err != nil {
			t.Fatal(err)
		}
		if err := c.Ping(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if err := c.Close(websocket.StatusNormalClosure, ""); err != nil {
		t.Fatal(err)
	}
}
