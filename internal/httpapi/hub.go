package httpapi

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"time"

	"github.com/coder/websocket"
)

type client struct {
	conn   *websocket.Conn
	outbox chan []byte
	ID     string
}

type hub struct {
	clients    map[*client]bool
	register   chan *client
	unregister chan *client
	broadcast  chan []byte
	nextID     int
}

// prepare the room channels without starting the hub
func newHub() *hub {
	return &hub{
		clients:    make(map[*client]bool),
		register:   make(chan *client),
		unregister: make(chan *client),
		broadcast:  make(chan []byte),
	}
}

// keep client membership and broadcast ordering in one goroutine
func (h *hub) run(ctx context.Context) {
	for {
		select {
		case c := <-h.register:
			h.nextID++

			c.ID = "p" + strconv.Itoa(h.nextID)
			h.clients[c] = true

			// give client snapshot of current participants
			payload, err := h.presencePayload("room.snapshot")

			// remove the client if we can't send the snapshot
			if err != nil {
				h.removeClient(c)
				continue
			}
			c.outbox <- payload
			h.broadcastPresence(c)

		case c := <-h.unregister:
			if h.clients[c] {
				h.removeClient(c)
				h.broadcastPresence(nil)
			}

		case message := <-h.broadcast:
			removed := false
			for c := range h.clients {
				select {
				case c.outbox <- message:
				default:
					// a full queue must not stall the whole room
					h.removeClient(c)
					removed = true
				}
			}

			// notify remaining clients after all removals
			if removed {
				h.broadcastPresence(nil)
			}

		case <-ctx.Done():
			for c := range h.clients {
				h.removeClient(c)
			}
			return

		}
	}
}

// close the outbox only on the first removal
func (h *hub) removeClient(c *client) {
	exists := h.clients[c]
	if exists {
		delete(h.clients, c)
		close(c.outbox)
	}

}

// bound each write and disconnect peers that miss a pong
func (c *client) writeLoop(ctx context.Context) {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case message, ok := <-c.outbox:
			if !ok {
				return
			}
			writeCtx, cancelWrite := context.WithTimeout(ctx, 5*time.Second)
			err := c.conn.Write(writeCtx, websocket.MessageText, message)
			// release the timer before waiting for another message
			cancelWrite()
			if err != nil {
				return
			}

		case <-ticker.C:
			pingCtx, cancelPing := context.WithTimeout(ctx, 5*time.Second)
			err := c.conn.Ping(pingCtx)
			cancelPing()
			if err != nil {
				return
			}

		case <-ctx.Done():
			return
		}
	}
}

// return a stable list of participant ids for this hub
func (h *hub) participants() []string {
	participants := make([]string, 0, len(h.clients))

	for c := range h.clients {
		participants = append(participants, c.ID)
	}

	slices.Sort(participants)

	return participants
}

// encode the current participant list as a room event
func (h *hub) presencePayload(eventType string) ([]byte, error) {
	presence := presenceEvent{
		Type:         eventType,
		Participants: h.participants(),
	}

	return json.Marshal(presence)
}

// refresh the participant list after each round of evictions
func (h *hub) broadcastPresence(exclude *client) {
	for {
		removed := false
		payload, err := h.presencePayload("presence.changed")

		if err != nil {
			return
		}

		for c := range h.clients {
			if c == exclude {
				continue
			}

			select {
			case c.outbox <- payload:
			default:
				h.removeClient(c)
				removed = true
			}

		}

		if !removed {
			return
		}

		exclude = nil
	}

}
