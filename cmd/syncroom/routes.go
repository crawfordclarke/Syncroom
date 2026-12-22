package main

import "net/http"

func routes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", health)

	return mux

}
