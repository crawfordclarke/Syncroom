# Current state

Phase 0 completed. Phase 1 in progress. The server defaults to 127.0.0.1:8080. No storage yet.

Verified in WSL Ubuntu 26.04 with Go 1.26.8. In-memory router tests verify GET /health (200, application/json, status ok), POST /health (405) and GET /unknown (404).

Live WSL requests confirmed the same 200, 405 and 404 responses. A second instance logged a bind error and exited with status 1. Example now tests the message without starting a server.

All ten default tests and go vet pass. Verified JSON logs on stderr with empty stdout, HTTP 200 on port 19090, and exit status 1 for invalid configuration and port conflicts.

## Learner turn

Run `go test -tags exercise -run TestNewServer ./cmd/syncroom`. This opt-in test currently fails because newServer returns an empty server. In cmd/syncroom/server.go, set Addr from the argument and Handler from httpapi.Routes(). Use the same httpapi import as main.go.

Once the test passes, remove the exercise build tags from server.go and server_test.go and connect the server in main. Handle shutdown signals in the following step.
