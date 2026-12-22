# Syncroom

A backend learning project about keeping music players in sync. The local Go server currently provides a health check.

## Run locally

From PowerShell open Ubuntu with `wsl -d Ubuntu`. In Ubuntu, if Go is missing, run `sudo apt update && sudo apt install golang-go`. Go 1.22 or later is required. No third-party Go packages.

```bash
cd /mnt/c/dev/syncroom
go version
go test -count=1 -v ./...
go vet ./...
gofmt -l cmd internal
go run ./cmd/syncroom
```

Leave the server running and open http://127.0.0.1:8080/health or run `curl -i http://127.0.0.1:8080/health` in another terminal. Expect HTTP 200 and `{"status":"ok"}`. Press Ctrl+C to stop.

To use a different port, run `PORT=9090 go run ./cmd/syncroom`. An empty or unset PORT defaults to 8080.

## Repository guide

- `cmd/syncroom` starts the server, validates the port and writes JSON logs to stderr.
- `internal/httpapi` owns the HTTP router and health handler. Each package keeps its tests beside the code they exercise.
- The unfinished shutdown exercise is opt-in. See [the current exercise](PROGRESS.md#learner-turn) for the test command.
- [Progress](PROGRESS.md) · [Roadmap](ROADMAP.md) · [Working agreement](AGENTS.md)
- [Architecture diagrams](docs/architecture.md) · [Decision record](docs/decisions/0001-single-process.md) · [Proposed API](docs/api.md)
- [Learning](docs/learning.md) · [Interview practice](docs/interview-prep.md) · [Benchmark plan](docs/benchmarks.md)
