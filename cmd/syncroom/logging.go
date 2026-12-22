package main

import "log/slog"

func logStartup(logger *slog.Logger, addr string) {
	logger.Info("starting HTTP server", "addr", addr)
}
