//go:build exercise

package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewServer(t *testing.T) {
	const addr = "127.0.0.1:9090"
	server := newServer(addr)

	if server.Addr != addr {
		t.Errorf("server address = %q, want %q", server.Addr, addr)
	}
	if server.Handler == nil {
		t.Fatal("server has no router")
	}

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	server.Handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("GET /health returned %d, want 200", rec.Code)
	}
}
