# Current state

Phases 0 through 2 complete. Phase 3 is in progress. The server defaults to 127.0.0.1:8080. Each router owns an in-memory room store that resets on restart.

## Phase 3 in progress

The React lobby validates the room name, tracks loading and errors, and posts to `/rooms`. React Router opens `/room/:id` after creation. In Chrome, two submissions of the same trimmed name created distinct rooms. Both navigated without a document reload, displayed the correct ID after refresh and linked back to the lobby. The TypeScript and Vite build passed.

Next, fetch the room by ID in RoomPage and handle loading, missing rooms and cleanup. Then add WebSocket presence, licensed local audio, playback controls, clock estimation, late joins and drift measurements.

## Initial server verification

Verified in WSL Ubuntu 26.04 with Go 1.26.8. In-memory router tests verify GET /health (200, application/json, status ok), POST /health (405) and GET /unknown (404).

Live WSL requests confirmed the same 200, 405 and 404 responses. A second instance logged a bind error and exited with status 1. Example now tests the message without starting a server.

All eleven tests through TestNewServer and go vet passed. Verified JSON logs on stderr with empty stdout, HTTP 200 on port 19090, and exit status 1 for invalid configuration and port conflicts.

## Phase 1 verification

WSL Ubuntu 24.04, Go 1.22.2. Both packages passed go test -count=1 ./..., go vet ./... and go test -race ./... including 32 concurrent creates and fetches. Tests cover invalid input, missing rooms and router isolation.

Live checks on port 19173 returned 200 for health, 201 for create and 200 for fetch. On SIGINT an unfinished POST completed with 201 before exit 0. On SIGTERM a deliberately stalled POST hit the five-second deadline and the server logged the error and exited 1.

## Phase 2 verification

GET /rooms/{id}/ws returns 404 for missing rooms. The initial prototype sent an empty participant list and logged incoming messages.

WSL Ubuntu passed go test -count=1 ./..., go vet ./... and go test -race ./.... A separate loopback test waited ten seconds after the snapshot, then confirmed both messages in the server logs, ping responses and normal closure.

Hub tests verify one broadcast reaches one or two registered clients. The two-client test passed 50 runs with race detection. With a full client outbox, the hub closes that queue while preserving its buffered message and continues broadcasting to the other client. All three hub tests passed 100 runs with race detection. Next, wire the hub into WebSocket handlers.

The store starts a hub on first acquisition and cancels it on final release. Tests cover missing rooms, separate rooms, 32 concurrent callers, cleanup and rejoining. WebSocket handlers register after sending the snapshot and unregister before releasing the hub.

Each client has a 32-message outbox and a writer with a five-second timeout per write. Before structured messages, two headless Chrome tabs joined r1 and both saw raw text sent by each tab in order.

Clients now send `{"type":"message.send","text":"hello"}`. The server broadcasts `message.received` to both clients and drops extra fields. Malformed JSON, unknown types, forged events and missing or empty text are ignored without disconnecting the sender. The two-client WebSocket test passed 25 runs with race detection.

The hub assigns participant IDs and queues a sorted snapshot including the joining client. Tests cover presence updates on joins, departures and cascading slow-client evictions.

The writer pings every 15 seconds with a five-second timeout. A loopback client deliberately withheld its pong. The other client received the updated participant list and continued exchanging messages. WSL Ubuntu passed `go test -count=1 ./...`, `go vet -tags integration ./...` and `go test -race -tags integration -count=1 ./...`. The integration tag enables the real-time heartbeat test.

Two headless Chrome tabs joined the same room. The first saw p1, the second saw p1 and p2, and the first received the join update. Malformed JSON and a forged event were ignored. Both received the valid message and a reply after 21 seconds idle. When the second socket closed, the first received a p1-only presence update and successfully sent and received another message. This local check did not measure load or playback drift.
