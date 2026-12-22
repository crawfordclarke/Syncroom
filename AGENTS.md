# Syncroom working agreement

Read `AGENTS.md`, `ROADMAP.md` and `PROGRESS.md` before making changes. Inspect the working tree, stay within the current milestone and update documentation to reflect verified behaviour.

## Development

- Prefer idiomatic Go and the standard library. Keep changes focused and testable.
- Start with a local, single-process server. Record architectural decisions in `docs/decisions/`.
- Keep secrets out of Git. Use licensed audio, check official provider restrictions before integration and never bypass DRM.
- Document costs before introducing paid infrastructure.

## Verification

- Write a failing test first where practical. Arrange inputs, exercise the behaviour and assert the result.
- Format changed Go files with `gofmt`. Run `go test -count=1 ./...` and `go vet ./...` in Ubuntu under WSL.
- Run `go test -race ./...` for concurrency changes. Report failures, unverified behaviour and measurement limitations.

## Git commits

Start every commit message with a lowercase prefix and a colon, followed by a short, imperative summary. Use prefixes such as `feat:`, `fix:`, `refactor:`, `test:`, `docs:` or `chore:`. For example, `fix: validate server port`.

Keep commit messages focused on the change. Omit attribution and co-author trailers.
