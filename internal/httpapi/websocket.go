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
	s.mu.Lock()
	_, ok := s.rooms[r.PathValue("id")]
	s.mu.Unlock()
	if !ok {
		writeJSON(w, 404, map[string]string{"error": "room_not_found"})
		return
	}
	conn, err := websocket.Accept(w, r, nil)

	if err != nil {
		return
	}

	defer conn.CloseNow()

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)

	snapshot := map[string]any{
		"type":         "room.snapshot",
		"participants": []string{},
	}

	err = wsjson.Write(ctx, conn, snapshot)
	cancel()
	if err != nil {
		return
	}
	for {
		_, data, err := conn.Read(r.Context())

		if err != nil {
			return
		}

		slog.Info("Message received", "message", string(data))
	}

}
