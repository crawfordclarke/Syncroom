# API contracts

Phase 1 is implemented. Later phases are proposals. Room IDs start at r1 on each fresh router. Names are trimmed. Send one JSON object within 64 KiB. Invalid bodies and blank names return JSON errors with status 400. The router uses plain text for unmatched paths and unsupported methods.

| Phase | Request | Success |
|---|---|---|
| 1 | GET /health | 200 {"status":"ok"} |
| 1 | POST /rooms with {"name":"Studio"} | 201 {"id":"r1","name":"Studio"} and Location /rooms/r1 |
| 1 | GET /rooms/r1 | 200 same room |
| 2 | GET /rooms/r1/ws with WebSocket upgrade | 101 then room.snapshot |
| 3 | GET /tracks/t1/audio | 200 or 206 for byte ranges |

Invalid JSON or blank name returns 400, unknown room 404 and unsupported method 405. Example body `{"error":"room_not_found"}`.

Each line is a frame. The socket path scopes the room. First two go to the browser, third to the server, fourth to all members.

```jsonl
{"type":"room.snapshot","version":7,"participants":["p1"],"playback":{"trackId":"t1","status":"paused","positionMs":0,"serverTimeMs":1800000000000}}
{"type":"presence.changed","participants":["p1","p2"]}
{"type":"playback.seek","commandId":"c1","expectedVersion":7,"positionMs":12000}
{"type":"playback.changed","commandId":"c1","version":8,"playback":{"trackId":"t1","status":"paused","positionMs":12000,"serverTimeMs":1800000001200}}
```

Phase 2 begins with participants only and message.send / message.received carrying text. Presence replaces the list independently of playback versions. Phase 3 adds playback. Play, pause and skip use the seek envelope without positionMs. Timestamp is Unix milliseconds at the position anchor. Stale commands receive command.rejected with commandId and reason version_conflict followed by a snapshot. Reconnect on gaps. Phase 4 adds durable retry receipts by room and command ID.
