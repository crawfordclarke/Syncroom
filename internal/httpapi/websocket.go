package httpapi

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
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

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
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

	for {
		_, data, err := conn.Read(r.Context())

		if err != nil {
			return
		}

		slog.Info("Message received", "message", string(data))
	}

}
