# AGENTS.md — apps/backend

This workspace contains the Cove Go API. Read the repository root
[`AGENTS.md`](../../AGENTS.md) first; every rule there applies here.

## Layout

```
cmd/cove/            entry point
internal/            handler, service, repository, model, router, config, ...
e2e/                 smoke, failure-injection, and k6 load suites
mocks/receiver/      local webhook receiver
templates/emails/    HTML email templates read at runtime
go.mod / go.sum      Go module `backend`
Taskfile.yml         backend tasks (the root Taskfile delegates here)
Dockerfile           backend image
```

## Commands

Run from this directory:

```bash
go build ./...
go test ./...
go test -tags=failure ./e2e/failure/...
task migrations:up
```

Or from the repository root, use the root `Taskfile.yml` (`task test`,
`task run`, `task migrations:up`, ...).

## Rules that differ from a single app repository

- Keep the module name `backend`; internal imports are `backend/internal/...`.
- `.env` is loaded from the current working directory, so run the API from this
  directory (Air's `env_files` and the root tasks already do).
- Never edit files under `apps/site` or `apps/dashboard` from a backend task.
- Schema changes belong in `internal/database/migrations` and must follow the
  existing `tern` conventions.
