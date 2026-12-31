# Syncroom working agreement

Read `AGENTS.md`, `ROADMAP.md` and `PROGRESS.md` before making changes. Inspect the working tree, stay within the current milestone and update documentation to reflect verified behaviour.

## Development

- Prefer idiomatic Go and the standard library. Keep changes focused and testable.
- Start with a local, single-process server. Record architectural decisions in `docs/decisions/`.
- Keep secrets out of Git. Use licensed audio, check official provider restrictions before integration and never bypass DRM.
- Document costs before introducing paid infrastructure.

## AI assistance

For the 11 January 2027 delivery target, use these percentages as rough guides to how much implementation AI should handle. They are flexible defaults. The learner owns the decisions in the last column at every percentage.

| Component | AI share | Learner responsibility |
| --- | ---: | --- |
| REST endpoints | 90% | Review API contracts, validation and error responses. |
| Graceful shutdown | 75% | Trace cancellation, server errors and the shutdown timeout. |
| WebSocket infrastructure | 70% | Explain connection ownership and how slow or disconnected clients are handled. |
| Goroutines and channels | 50% | Design the concurrency model and explain how each goroutine exits. |
| Room state management | 60% | Decide who owns state and how concurrent commands are ordered. |
| Playback synchronisation | 60% | Design the clock and drift calculations and check a worked example. |
| React frontend | 95% | Specify behaviour and UX, including reconnects and late joins. |
| PostgreSQL integration | 75% | Design the schema and indexes and predict the outcome of conflicting writes. |
| Redis Pub/Sub | 70% | Design event propagation and explain what happens when a subscriber misses an event. |
| Distributed consistency | 50% | Define consistency guarantees and the source of truth. |
| Failure recovery | 60% | Identify failure scenarios and decide when retries are safe. |
| Docker and CI/CD | 95% | Review configuration, secret handling and failure conditions. |
| Load testing | 90% | Define a realistic workload and interpret results and limitations. |
| Observability | 95% | Choose metrics and explain which failures they reveal. |

Implement routine wiring and boilerplate directly. For core logic, offer the learner the decision or a small exercise first, with progressive hints. When asked to implement directly, do so and explain the trade-offs afterward. Before testing, invite the learner to predict a failure case and its expected outcome. Keep the roadmap's evidence requirements intact.

## Verification

- Write a failing test first where practical. Arrange inputs, exercise the behaviour and assert the result.
- Format changed Go files with `gofmt`. Run `go test -count=1 ./...` and `go vet ./...` in Ubuntu under WSL.
- Run `go test -race ./...` for concurrency changes. Report failures, unverified behaviour and measurement limitations.

## Git commits

Start every commit message with a lowercase prefix and a colon, followed by a short, imperative summary. Use prefixes such as `feat:`, `fix:`, `refactor:`, `test:`, `docs:` or `chore:`. For example, `fix: validate server port`.

Keep commit messages focused on the change. Omit attribution and co-author trailers.
