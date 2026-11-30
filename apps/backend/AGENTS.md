# AGENTS.md — Cove backend

This directory is the Go API for Cove. It is a Bun workspace member living at
`apps/backend` in the monorepo root. The repository-wide rules live in the
root `AGENTS.md`; read that first, then this file.

- Go module name stays `backend`. Internal imports are `backend/internal/...`.
- Run Go commands from this directory (or through the root `Taskfile.yml`,
  which delegates with `dir: apps/backend`).
- Source layout: `cmd/cove` (entry point), `internal/` (handler, service,
  repository, model, router, middleware, ...), `e2e/` (smoke, failure, load),
  `mocks/` (local webhook receiver), `templates/` (HTML email templates).
- `go.mod` and `go.sum` live here. Do not create a second Go module.
- The transactional outbox, asynq workers, and Echo HTTP stack are unchanged
  by the monorepo move; only paths moved.

See the root `AGENTS.md` section "0. Repository Layout" for the full monorepo
map.
