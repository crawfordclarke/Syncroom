# 0001 Start in one Go process

Accepted for the MVP. Use standard library HTTP and in-memory rooms. A mutex per room can serialise short state transitions. A goroutine per room can also order commands but adds mailbox capacity and shutdown decisions. Revisit after contention measurements.

This sacrifices restart durability. Introduce PostgreSQL in Phase 4. Membership joins fit the relational model, and a transaction can keep room updates, command receipts and play history consistent. Using familiar SQL leaves more time to test concurrency and recovery. Introduce Redis when multiple servers make local broadcasts insufficient. Defer containers until there are services to reproduce.
