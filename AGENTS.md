# AGENTS.md

## Project

`gshutter` (module `github.com/Farengier/gshutter`) — graceful shutdown manager for Go services. Dependency tree of nodes; shutting down a node waits for its dependencies (children) first, then calls `Close`, falling back to `Kill` on error/timeout.

## Layout

- `manager.go` — public API: re-exports `internal` types, errors, options; global `Shutter` manager and package-level helpers (`Add`, `Stop`, `WaitForGracefulShutdown`, `Register`, `WithLogger`).
- `internal/manager.go` — `Manager` implementation: node registry, dependency wiring via `Add`, `Stop`/`WaitForGracefulShutdown`.
- `internal/node.go` — `Node`: recursive shutdown, timeouts (`shutdownTimeout` 30s, `closeTimeout` 10s, `killTimeout` 5s), `slog` logging.
- `internal/closekiller.go` — `CloseKill` interface and `NewCloseKiller` constructor.
- `internal/types.go` — shared types (`Name`).
- `node_test.go` — example tests demonstrating shutdown order.

## Commands

- Test: `go test ./...`
- Vet: `go vet ./...`
- Format: `gofmt -w .`

## Conventions

- No external dependencies; standard library only (`log/slog`, not third-party loggers).
- Keep implementation in `internal/`; the root package is a thin public facade with aliases/wrappers.
- Exported API has no comments by default; add doc comments only where logic is non-obvious.
- Tests are `Example...` functions in `package gshutter_test` using `//Output:` assertions.
- Update `changelist.md` (in Russian) when user-visible behavior changes.
