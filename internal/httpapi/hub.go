package httpapi

import (
	"context"
	"github.com/coder/websocket"
	"time"
)

type client struct {
	conn   *websocket.Conn
	outbox chan []byte
}

type hub struct {
	clients    map[*client]bool
	register   chan *client
	unregister chan *client
	broadcast  chan []byte
}

func newHub() *hub {
	return &hub{
		clients:    make(map[*client]bool),
		register:   make(chan *client),
		unregister: make(chan *client),
		broadcast:  make(chan []byte),
	}
}

func (h *hub) run(ctx context.Context) {
	for {
		select {
		case c := <-h.register:
			h.clients[c] = true

		case c := <-h.unregister:
			h.removeClient(c)

		case message := <-h.broadcast:
			for c := range h.clients {
				select {
				case c.outbox <- message:
					// message was successfully queued
				default:
					h.removeClient(c)
				}
			}
		case <-ctx.Done():
			for c := range h.clients {
				h.removeClient(c)
			}
			return

		}
	}
}

func (h *hub) removeClient(c *client) {
	exists := h.clients[c]
	if exists {
		delete(h.clients, c)
		close(c.outbox)
	}

}

func (c *client) writeLoop(ctx context.Context) {
	for message := range c.outbox {
		writeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		err := c.conn.Write(writeCtx, websocket.MessageText, message)
		cancel()
		if err != nil {
			return
		}

	}
}
