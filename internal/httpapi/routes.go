package httpapi

import "net/http"

// Routes builds the HTTP router for Syncroom.
func Routes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", health)

	return mux
}
