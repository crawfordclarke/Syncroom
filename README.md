# Syncroom

A backend learning project about keeping music players in sync. Phase 0 is a runnable Go command. It prints a line and exits. No network listeners, music files or external services yet.

## Run locally

From PowerShell open Ubuntu with `wsl -d Ubuntu`. In Ubuntu, if Go is missing, run `sudo apt update && sudo apt install golang-go`. Go 1.22 or later is required. No third-party Go packages.

```bash
cd /mnt/c/dev/syncroom
go version
go run ./cmd/syncroom
go test -count=1 -v ./...
go vet ./...
gofmt -l cmd
```

Expect `Syncroom scaffold ready`, a passing Example and no diagnostics from vet or gofmt.

## Repository guide

- `cmd/syncroom` contains the executable, tests and a router for `GET /health`. The CLI does not start a server yet.
- Add `internal/room` for room rules and `internal/httpapi` for transport when needed. Reserve `web/` for Phase 3. Add Compose in Phase 4.
- [Progress](PROGRESS.md) · [Roadmap](ROADMAP.md) · [Working agreement](AGENTS.md)
- [Architecture diagrams](docs/architecture.md) · [Decision record](docs/decisions/0001-single-process.md) · [Proposed API](docs/api.md)
- [Learning](docs/learning.md) · [Interview practice](docs/interview-prep.md) · [Benchmark plan](docs/benchmarks.md)
