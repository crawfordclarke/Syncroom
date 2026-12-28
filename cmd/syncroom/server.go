package main

import (
	"context"
	"net/http"
	"time"

	"github.com/crawfordclarke/Syncroom/internal/httpapi"
)

func newServer(addr string) *http.Server {
	return &http.Server{
		Addr:    addr,
		Handler: httpapi.Routes(),
	}
}

func startServer(server *http.Server) <-chan error {
	result := make(chan error, 1)

	go func() {
		result <- server.ListenAndServe()
	}()

	return result
}

func runServer(ctx context.Context, server *http.Server) error {
	result := startServer(server)
	if err := waitForStop(ctx, result); err != nil {
		return err
	}
	// The signal context is already cancelled. Give active requests their own deadline.
	drain, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(drain); err != nil {
		server.Close()
		return err
	}
	if err := <-result; err != http.ErrServerClosed {
		return err
	}
	return nil
}

func waitForStop(ctx context.Context, result <-chan error) error {

	select {
	case err := <-result:
		return err

	case <-ctx.Done():
		return nil
	}
}
