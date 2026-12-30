package httpapi

import "net/http"

// Routes builds the HTTP router for Syncroom.
func Routes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", health)
	store := &roomStore{rooms: make(map[string]room)}
	mux.HandleFunc("POST /rooms", store.createRoom)
	mux.HandleFunc("GET /rooms/{id}", store.getRoom)
	mux.HandleFunc("GET /rooms/{id}/ws", store.websocket)
	return mux
}
