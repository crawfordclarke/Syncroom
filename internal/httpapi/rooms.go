package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type room struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	hub         *hub   `json:"-"`
	connections int
	cancel      context.CancelFunc
}

type roomStore struct {
	mu     sync.Mutex
	nextID int
	rooms  map[string]room
}

func (s *roomStore) create(name string) room {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.nextID++
	r := room{ID: "r" + strconv.Itoa(s.nextID), Name: name}
	s.rooms[r.ID] = r
	return r
}

func (s *roomStore) getOrCreateHub(id string) (*hub, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	rm, ok := s.rooms[id]
	if !ok {
		return nil, false
	}

	if rm.hub == nil {
		rm.hub = newHub()
		ctx, cancel := context.WithCancel(context.Background())
		rm.cancel = cancel
		go rm.hub.run(ctx)
	}

	rm.connections++
	s.rooms[id] = rm

	return rm.hub, true

}

func (s *roomStore) releaseHub(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	rm, ok := s.rooms[id]

	if !ok || rm.connections == 0 {
		return
	}

	rm.connections--

	if rm.connections == 0 {
		rm.cancel()
		rm.hub = nil
		rm.cancel = nil
	}

	s.rooms[id] = rm

}

func (s *roomStore) createRoom(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name string `json:"name"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	if decoder.Decode(&input) != nil || decoder.Decode(new(any)) != io.EOF {
		writeJSON(w, 400, map[string]string{"error": "invalid_json"})
		return
	}
	name := strings.TrimSpace(input.Name)
	if name == "" {
		writeJSON(w, 400, map[string]string{"error": "invalid_name"})
		return
	}
	created := s.create(name)
	w.Header().Set("Location", "/rooms/"+created.ID)
	writeJSON(w, 201, created)
}

func (s *roomStore) getRoom(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	found, ok := s.rooms[r.PathValue("id")]
	s.mu.Unlock()
	if !ok {
		writeJSON(w, 404, map[string]string{"error": "room_not_found"})
		return
	}
	writeJSON(w, 200, found)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}
