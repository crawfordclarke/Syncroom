package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

// start the server and handle shutdown signals
func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	addr, err := serverAddr()
	if err != nil {
		logger.Error("invalid configuration", "error", err)
		os.Exit(1)
	}

	server := newServer(addr)
	logStartup(logger, addr)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err = runServer(ctx, server)
	stop()
	if err != nil {
		logger.Error("HTTP server failed", "addr", addr, "error", err)
		os.Exit(1)
	}
	logger.Info("HTTP server stopped")
}

// build the scaffold greeting
func startupMessage(name string) string {
	return name + " scaffold ready"
}
