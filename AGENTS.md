# Syncroom working agreement

Read `AGENTS.md`, `ROADMAP.md` and `PROGRESS.md` before making changes. Inspect the working tree, stay within the current milestone and update documentation to reflect verified behaviour.

## Development

- Prefer idiomatic Go and the standard library. Keep changes focused and testable.
- Start with a local, single-process server. Record architectural decisions in `docs/decisions/`.
- Keep secrets out of Git. Use licensed audio, check official provider restrictions before integration and never bypass DRM.
- Document costs before introducing paid infrastructure.

## Learning workflow

Work one testable step at a time. The learner is comfortable with Python, Java and SQL and is learning Go and TypeScript. Use Ubuntu under WSL.

The learner is returning to React after a break and is just below intermediate level. Start with a short refresher on JSX, state, rendering and input events using the lobby. Introduce props, effects, cleanup and refs as features need them. Explain TypeScript syntax separately from React behaviour. Let the learner predict a render or trace a state change before adding another concept.

1. Explain the problem and the concept behind the next change.
2. Discuss the design options and trade-offs with a small diagram or pseudocode.
3. Let the learner implement the important logic. Offer progressive hints. A scaffold request covers setup and static layout by default.
4. Review the saved code. Explain what works, what fails and why. Leave the learner's exercise intact when asked for a review.
5. Handle repetitive wiring, tests and verification. Invite a prediction about a failure case before testing.
6. Ask the learner to explain the key decision back. Include a short comprehension check and two or three interview questions at meaningful milestones.
7. Record verified behaviour in PROGRESS.md. Commit and push when requested, then move on to the next step.

When the learner asks for direct implementation, do it and explain the trade-offs afterwards. Use short lowercase comments for non-obvious decisions. Keep roadmap evidence requirements intact and only use measured results for CV claims.

## AI assistance

For the 11 January 2027 delivery target, use these percentages as rough guides to how much implementation AI should handle. They are flexible defaults. The learner owns the decisions in the last column at every percentage.

| Component | AI share | Learner responsibility |
| --- | ---: | --- |
| REST endpoints | 90% | Review API contracts, validation and error responses. |
| Graceful shutdown | 75% | Trace cancellation, server errors and the shutdown timeout. |
| WebSocket infrastructure | 70% | Explain connection ownership and how slow or disconnected clients are handled. |
| Goroutines and channels | 50% | Design the concurrency model and explain how each goroutine exits. |
| Room state management | 60% | Decide who owns state and how concurrent commands are ordered. |
| Playback synchronisation | 30% | Implement clock and drift calculations and check a worked example. |
| React setup and CSS | 90% | Choose the layout and review configuration. |
| React components | 40% | Implement state, rendering and user interactions. |
| TypeScript types and frontend API integration | 20% | Define contracts, create and join rooms, handle loading and errors. |
| Frontend WebSockets | 20% | Implement event handling, presence, cleanup and reconnection. |
| Audio player | 30% | Implement playback controls and handle browser restrictions. |
| Automated testing | 90% | Predict failures and explain what the tests prove. |
| PostgreSQL queries | 30% | Design the schema and indexes, write queries and predict conflicting writes. |
| Redis Pub/Sub | 40% | Design event propagation and explain what happens when a subscriber misses an event. |
| Distributed consistency | 40% | Define consistency guarantees and the source of truth. |
| Failure recovery | 60% | Identify failure scenarios and decide when retries are safe. |
| Docker and CI/CD | 80% | Review configuration, secret handling and failure conditions. |
| Load testing | 90% | Define a realistic workload and interpret results and limitations. |
| Observability | 95% | Choose metrics and explain which failures they reveal. |

## Verification

- Write a failing test first where practical. Arrange inputs, exercise the behaviour and assert the result.
- Format changed Go files with `gofmt`. Run `go test -count=1 ./...` and `go vet ./...` in Ubuntu under WSL.
- Run `go test -race ./...` for concurrency changes. Report failures, unverified behaviour and measurement limitations.

## Git commits

Start every commit message with a lowercase prefix and a colon, followed by a short, imperative summary. Use prefixes such as `feat:`, `fix:`, `refactor:`, `test:`, `docs:` or `chore:`. For example, `fix: validate server port`.

Keep commit messages focused on the change. Omit attribution and co-author trailers.
