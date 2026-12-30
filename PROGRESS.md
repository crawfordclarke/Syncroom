# Current state

Phases 0 and 1 complete. The server defaults to 127.0.0.1:8080. Each router owns an in-memory room store that resets on restart.

Verified in WSL Ubuntu 26.04 with Go 1.26.8. In-memory router tests verify GET /health (200, application/json, status ok), POST /health (405) and GET /unknown (404).

Live WSL requests confirmed the same 200, 405 and 404 responses. A second instance logged a bind error and exited with status 1. Example now tests the message without starting a server.

All eleven tests through TestNewServer and go vet passed. Verified JSON logs on stderr with empty stdout, HTTP 200 on port 19090, and exit status 1 for invalid configuration and port conflicts.

## Phase 1 verification

WSL Ubuntu 24.04, Go 1.22.2. Both packages passed go test -count=1 ./..., go vet ./... and go test -race ./... including 32 concurrent creates and fetches. Tests cover invalid input, missing rooms and router isolation.

Live checks on port 19173 returned 200 for health, 201 for create and 200 for fetch. On SIGINT an unfinished POST completed with 201 before exit 0. On SIGTERM a deliberately stalled POST hit the five-second deadline and the server logged the error and exited 1.

## Phase 2 in progress

GET /rooms/{id}/ws returns 404 for missing rooms. Existing rooms send a room.snapshot with an empty participant list. Each handler reads and logs messages until disconnection.

WSL Ubuntu passed go test -count=1 ./..., go vet ./... and go test -race ./.... A separate loopback test waited ten seconds after the snapshot, then confirmed both messages in the server logs, ping responses and normal closure.

Next, implement hub registration and removal before two-tab broadcasts.
