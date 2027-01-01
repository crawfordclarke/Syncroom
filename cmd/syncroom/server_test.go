package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// propagate errors from the listener
func TestWaitForStopReturnsServerError(t *testing.T) {
	result := make(chan error, 1)
	want := errors.New("address already in use")
	result <- want

	if got := waitForStop(context.Background(), result); got != want {
		t.Fatalf("got %v, want original server error %v", got, want)
	}
}

// allow graceful shutdown after cancellation
func TestWaitForStopOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := waitForStop(ctx, make(chan error)); err != nil {
		t.Fatalf("unexpected cancellation error: %v", err)
	}
}

// check that closing the server unblocks the listener
func TestStartServerReportsClosure(t *testing.T) {
	server := newServer("127.0.0.1:0")
	if err := server.Close(); err != nil {
		t.Fatal(err)
	}

	result := startServer(server)
	select {
	case err := <-result:
		if err != http.ErrServerClosed {
			t.Fatalf("got %v, want http.ErrServerClosed", err)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for the server result")
	}
}

// check the server address and handler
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
