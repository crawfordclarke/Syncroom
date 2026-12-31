# Proposed architecture

Phase 1 implements HTTP health checks and room creation and lookup. One mutex protects the router's ID counter and room map. Handlers copy room values and release the lock before writing responses. These diagrams show future milestones.

## First usable version (through Phase 3)

Two trusted guests on a local machine create a room, share its URL, see participants and control play, pause, seek and skip across a fixed list of licensed tracks. A late join or refresh retrieves current state while the server lives. Assume one tab per participant and equal control. Anyone with the URL can join. Private access, discovery, persistence and editable queues come later.

```mermaid
flowchart LR
  A[Browser A] <-->|HTTP and WebSocket| G
  B[Browser B] <-->|HTTP and WebSocket| G
  subgraph One Go process
    G[HTTP handlers and socket hub] <--> R[Room logic and memory]
    G --> F[Local audio files]
  end
```

HTTP creates and retrieves rooms by ID and serves audio. Each browser fetches its own audio and decodes it locally. A socket carries commands, snapshots and presence. A provider boundary will map stable track IDs to metadata and permitted playback resources. Start with files and extract an interface when a second implementation clarifies the differences. No Spotify dependency. Before considering it, verify official authentication, account, licensing, playback and rate limits.

1. Join via socket and install a snapshot before applying newer events. Coordinate registration and snapshot capture under the same room synchronisation to avoid a missed change.
2. Validate a command and compare its expected version under a room lock. Update the position anchor and increment the version together. Enqueue in order, then release the lock. Never perform socket writes under it.
3. While playing, advance the anchored position by elapsed server time. While paused, keep it fixed. Estimate clock offset from timed round trips, favouring low latency samples. Measure error against the audio element. Avoid position broadcasts every tick. Browser autoplay restrictions may require a user gesture.
4. Bound each socket's outgoing queue. Disconnect a stalled reader and resynchronise on reconnect with capped exponential backoff and jitter. Heartbeats expire abandoned connections.

## Distributed target (Phase 5+)

```mermaid
flowchart LR
  C[Browsers] <-->|HTTP and WebSocket| L[Nginx]
  L <--> A[Go A]
  L <--> B[Go B]
  A <--> M[(PostgreSQL)]
  B <--> M
  A <--> R[(Redis Pub/Sub and presence)]
  B <--> R
```

Nginx selects a backend per connection. Each backend owns its sockets and fans out locally. A process lock cannot protect a row another process writes. In one PostgreSQL transaction, update the room only if its ID and expected version match, advance the version, record a command receipt and write any play history. Check receipts before reporting conflicts on retries. Publish committed state on a room-specific channel. A losing writer returns the current snapshot. Keep host clocks synchronised and measure skew during failover.

| Access pattern | Initial authority | Later authority |
|---|---|---|
| Fetch by ID, update playback and bounded queue together | Go room map | Versioned PostgreSQL room row and queue entries updated in one transaction |
| Recognise retried commands | Deferred | PostgreSQL receipts unique by room ID and command ID |
| Join, leave, list live participants | Local socket registry | Each process owns live sockets, Redis leases approximate global presence until expiry |
| List recent plays by room and time | Deferred | PostgreSQL history table indexed by room ID and descending time |
| Resolve track and fetch bytes | Local catalogue and files | Licensed provider |
| Chat and reactions | Transient broadcasts | Best effort unless retention is added |
| Identity and room access | Trusted guests | Server-verified identity and durable membership records |

Redis delivery is at most once. Ignore old versions, fetch a snapshot on gaps and reconnect, and periodically compare versions even when quiet. A crash after commit but before publish can otherwise hide the last change indefinitely. Reconciliation costs reads and allows temporary staleness. Evaluate a transactional outbox or change stream if every transition must reach downstream consumers. History must be durably recorded independently of Pub/Sub.

During Redis failure mark presence uncertain and reconcile durable room state via PostgreSQL. During database failure reject durable writes and indicate stale state. A backend crash drops sockets. Rejoin through the balancer and load a snapshot. Before persistence a restart loses all rooms.
