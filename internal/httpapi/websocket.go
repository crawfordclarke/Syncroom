package httpapi

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/coder/websocket"
)

// register a socket and forward validated messages to its room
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

	connCtx, cancelConn := context.WithCancel(r.Context())
	defer cancelConn()

	c := &client{conn: conn, outbox: make(chan []byte, 32)}

	h.register <- c

	defer func() {
		h.unregister <- c
	}()

	go func() {
		// wake the reader if the writer exits first
		defer cancelConn()
		c.writeLoop(connCtx)
	}()

	for {
		_, data, err := conn.Read(connCtx)

		if err != nil {
			return
		}

		var event messageEvent
		err = json.Unmarshal(data, &event)

		if err != nil {
			continue
		}

		if event.Type != "message.send" || event.Text == "" {
			continue
		}

		event.Type = "message.received"

		payload, err := json.Marshal(event)
		if err != nil {
			continue
		}

		select {
		case h.broadcast <- payload:
		case <-connCtx.Done():
			return
		}
	}

}
