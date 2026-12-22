package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/crawfordclarke/Syncroom/internal/httpapi"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	addr, err := serverAddr()
	if err != nil {
		logger.Error("invalid configuration", "error", err)
		os.Exit(1)
	}

	logStartup(logger, addr)
	err = http.ListenAndServe(addr, httpapi.Routes())
	if err != nil {
		logger.Error("HTTP server failed", "addr", addr, "error", err)
		os.Exit(1)
	}
}

func startupMessage(name string) string {
	return name + " scaffold ready"
}
