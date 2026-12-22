# Interview practice

## Why start with one process?

One owner can order changes in memory while we isolate clock drift and socket lifecycle bugs. A restart loses rooms. Adding another process creates independent copies, so we need a shared authority before scaling writes.

## Why transmit a timestamp instead of constant position updates?

Between commands the player can extrapolate from a shared time anchor. That saves messages, but offset estimation, buffering and clock drift still affect accuracy.

## How can a client miss an update without seeing a version gap?

The final publication can fail after a durable write. If nobody sends another command, no later event exposes the gap. Periodic version checks bound the delay when the store is available.
