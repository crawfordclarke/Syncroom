# Syncroom

Syncroom is a local listening-room project. The React client creates rooms, opens room links and displays live participants from the Go WebSocket server. Audio playback is the next milestone.

## Run locally

From PowerShell open Ubuntu with `wsl -d Ubuntu`. Use Go 1.26, Node.js 24 and npm. Go downloads the WebSocket dependency on the first build.

```bash
cd /mnt/c/dev/syncroom
go version
go test -count=1 -v ./...
go vet ./...
go test -race ./...
gofmt -l cmd internal
go run ./cmd/syncroom
```

Leave the server running and open http://127.0.0.1:8080/health or run `curl -i http://127.0.0.1:8080/health` in another terminal. Expect HTTP 200 and `{"status":"ok"}`. Press Ctrl+C to stop.

In a second Ubuntu terminal, create and fetch the first room on a fresh server. For later rooms use the path in the Location response header.

```bash
curl -i -H 'Content-Type: application/json' -d '{"name":"Studio"}' http://127.0.0.1:8080/rooms
curl -i http://127.0.0.1:8080/rooms/r1
```

Ctrl+C allows active requests up to five seconds to finish. Restarting clears all rooms. To use a different port, run `PORT=9090 go run ./cmd/syncroom`. An empty or unset PORT defaults to 8080.

## Run the React client

Keep the Go server running on port 8080. In another Ubuntu terminal run

```bash
cd /mnt/c/dev/syncroom/frontend
npm ci
npm run dev
```

Open http://127.0.0.1:5173, create a room and open its link in another tab on the same machine. Both tabs should show two participants. Leave from one tab and check the other drops to one. Stop each server with Ctrl+C. After initial setup, repeat `npm ci` only when dependencies change.

Vite proxies HTTP and WebSocket traffic under `/rooms` to Go during development. The browser route `/room/r1` opens a room by ID. A server restart clears rooms and can reuse IDs. Reload to reconnect after a disconnect.

Run `npm run build` in `frontend/` to type-check and build into `dist/`. Serving the build separately requires routing room page requests to the app and forwarding the API and socket paths to Go.

## Repository guide

- `cmd/syncroom` starts the server, validates the port and writes JSON logs to stderr.
- `frontend/src` contains the React and TypeScript room interface.
- `internal/httpapi` owns the HTTP router, handlers and room store. Each package keeps its tests beside the code they exercise.
- [Progress](PROGRESS.md) · [Roadmap](ROADMAP.md) · [Working agreement](AGENTS.md)
- [Architecture diagrams](docs/architecture.md) · [Decision record](docs/decisions/0001-single-process.md) · [Proposed API](docs/api.md)
- [Learning](docs/learning.md) · [Interview practice](docs/interview-prep.md) · [Benchmark plan](docs/benchmarks.md)
