# Milestones

Each gate needs evidence before marking complete. See PROGRESS.md for the current exercise.

- [x] 0 Planning and scaffold. Document boundaries, contracts, risks and targets. Run Go and its smoke test.
- [x] 1 REST. Learn net/http, configuration, structured logs and shutdown. Test health, create and fetch with in-memory rooms.
- [ ] 2 Sockets. Join two tabs, broadcast, bound writes, heartbeat and remove dead peers. Pass concurrent tests with go test -race ./...
- [ ] 3 Playback MVP. React and TypeScript, local tracks, controls, late joins, clock estimates and measured drift.
- [ ] 4 Persistence. Run PostgreSQL with Compose. Design tables and indexes, use transactions for conditional writes, command deduplication and history. Test restart, duplicate commands and conflicting updates.
- [ ] 5 Distribution. Reproduce missed broadcasts across two processes, add Redis, expiring presence and Nginx. Test gaps, publication failure and backend death.
- [ ] 6 Collaboration. Auth, origin checks, validation and limits before public exposure. Invitations, discovery, search, queue, voting, chat, reactions and history UI.
- [ ] 7 Reliability. Inject outages, latency, duplicates, reordering, slow readers, simultaneous writes and reconnect storms. Record cause, impact, detection, recovery and cost.
- [ ] 8 Performance. Prometheus, Grafana, profiling and repeatable load tests. Compare before and after tuning.
- [ ] 9 Portfolio. CI, deployment feasibility and costs, demo, models, API, evidence, limitations, interview practice and verified CV claims.
