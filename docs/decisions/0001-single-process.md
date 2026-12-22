# 0001 Start in one Go process

Accepted for the MVP. Use standard library HTTP and in-memory rooms. A mutex per room can serialise short state transitions. A goroutine per room can also order commands but adds mailbox capacity and shutdown decisions. Revisit after contention measurements.

This sacrifices restart durability. Introduce MongoDB when persistence matters because a bounded room fits an atomic document update. PostgreSQL is attractive for membership joins and multi-table history invariants. Compare both before settling the schema. Introduce Redis when multiple servers make local broadcasts insufficient. Defer containers until there are services to reproduce.
