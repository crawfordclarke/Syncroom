package main

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"testing"
)

// check the structured startup log
func TestLogStartup(t *testing.T) {
	var output bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&output, nil))
	addr := "127.0.0.1:9090"

	logStartup(logger, addr)

	var record map[string]any
	if err := json.Unmarshal(output.Bytes(), &record); err != nil {
		t.Fatalf("expected one JSON log entry, got %q: %v", output.String(), err)
	}
	if record["level"] != "INFO" || record["msg"] != "starting HTTP server" || record["addr"] != addr {
		t.Errorf("unexpected startup log: %v", record)
	}
}
