package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type room struct {
	ID   string `json:"id"`
	Name string `json:"name"`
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
