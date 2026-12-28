# Syncroom

A backend learning project about keeping music players in sync. The local Go server provides health checks and in-memory room creation and lookup.

## Run locally

From PowerShell open Ubuntu with `wsl -d Ubuntu`. In Ubuntu, if Go is missing, run `sudo apt update && sudo apt install golang-go`. Go 1.22 or later is required. No third-party Go packages.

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

## Repository guide

- `cmd/syncroom` starts the server, validates the port and writes JSON logs to stderr.
- `internal/httpapi` owns the HTTP router, handlers and room store. Each package keeps its tests beside the code they exercise.
- [Progress](PROGRESS.md) · [Roadmap](ROADMAP.md) · [Working agreement](AGENTS.md)
- [Architecture diagrams](docs/architecture.md) · [Decision record](docs/decisions/0001-single-process.md) · [Proposed API](docs/api.md)
- [Learning](docs/learning.md) · [Interview practice](docs/interview-prep.md) · [Benchmark plan](docs/benchmarks.md)
