package httpapi

import (
	"context"
	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"net/http"
	"time"
)

func (s *roomStore) websocket(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	h, ok := s.getOrCreateHub(id)

	if !ok {
		writeJSON(w, 404, map[string]string{"error": "room_not_found"})
		return
	}
	defer s.releaseHub(id)
	conn, err := websocket.Accept(w, r, nil)

	if err != nil {
		return
	}

	defer conn.CloseNow()

	connCtx, connCancel := context.WithCancel(r.Context())
	defer connCancel()

	ctx, cancel := context.WithTimeout(connCtx, 5*time.Second)
	defer cancel()

	snapshot := map[string]any{
		"type":         "room.snapshot",
		"participants": []string{},
	}

	err = wsjson.Write(ctx, conn, snapshot)
	if err != nil {
		return
	}

	c := &client{conn: conn, outbox: make(chan []byte, 32)}

	h.register <- c

	defer func() {
		h.unregister <- c
	}()

	go func() {
		defer connCancel()
		c.writeLoop(connCtx)
	}()

	for {
		_, data, err := conn.Read(connCtx)

		if err != nil {
			return
		}
		select {
		case h.broadcast <- data:
			// continue read
		case <-connCtx.Done():
			return
		}
	}

}
