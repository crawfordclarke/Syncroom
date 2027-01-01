package main

import "log/slog"

// record the server address in the startup log
func logStartup(logger *slog.Logger, addr string) {
	logger.Info("starting HTTP server", "addr", addr)
}
