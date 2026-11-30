# Phase 07: Monorepo Restructure and Admin Dashboard

Status: In Progress
Date: 2026-11-30

## Summary

Restructure Cove from a single Go module with a side `site/` directory into a Bun + Turborepo monorepo modeled on `sriniously/go-boilerplate`: the Go backend moves to `apps/backend` with **no import rewrites**, the existing marketing site moves to `apps/site`, and a new Clerk-authenticated Next.js admin dashboard is added at `apps/dashboard`. Shared TypeScript code lives in `packages/ui` and `packages/api-client`.

This phase is a layout and tooling change plus one new application. It adds no backend product features, no database schema changes, and no new API endpoints.

## Context

- The current Go module is named `backend`, so `backend/internal/...` imports remain valid after moving `go.mod` to `apps/backend`. The migration therefore needs zero Go source edits.
- `e2e/failure/*_test.go` imports `backend/internal/...` and `mocks/receiver` is a Go `main`; both must move inside `apps/backend` to stay in the module.
- `godotenv/autoload` loads `.env` from the process working directory, so the backend `.env` must live at `apps/backend/.env`.
- The email client reads `templates/emails/<name>.html` relative to the working directory, so templates move with the backend. The current Docker final stage never copies them; this phase fixes that.
- Dockerfile, `compose.yaml`, Air, golangci-lint, Taskfile, and GitHub Actions all contain root-relative paths that must be updated.
- The existing `site` is a Next.js static export (`output: "export"`) and must remain a static marketing site. The dashboard needs Clerk middleware and dynamic rendering, so it is a separate application.
- The reference repository keeps Go outside Turborepo and uses its own `Taskfile.yml`; tests, build, and run commands stay Go-native.

## Requirements

### User stories

- As a maintainer, I can clone once, run `bun install` at the root, and get every TypeScript workspace wired.
- As a backend engineer, I can run `cd apps/backend && task run` and all existing commands, migrations, and tests behave exactly as before.
- As a frontend engineer, I can add or modify a shadcn primitive once in `packages/ui` and use it in both the site and the dashboard.
- As a dashboard user, I can sign in with Clerk, select a project, and manage endpoints, subscriptions, events, deliveries, and API keys against the real API.
- As a reviewer, I can see backend and frontend checks run in CI from the correct working directories.

### Acceptance criteria

- AC-1 The repository layout is `apps/backend`, `apps/site`, `apps/dashboard`, `packages/ui`, and `packages/api-client`, with `docs/`, `infra/`, `assets/`, `compose.yaml`, and `.github/` remaining at the root.
- AC-2 The Go module remains `backend`, no `backend/internal/...` import is rewritten, and `go build ./...`, `go vet ./...`, and `go test ./...` pass from `apps/backend`.
- AC-3 `e2e/`, `mocks/`, and `templates/` move under `apps/backend`; failure tests, the mock receiver, smoke script, and load scripts still run through updated Taskfile targets.
- AC-4 The backend reads `apps/backend/.env`; root `compose.yaml` uses `env_file: ./apps/backend/.env` and `build.context: ./apps/backend`, and the full Compose stack builds and starts.
- AC-5 The Docker image contains `templates/emails` and the application starts with `WORKDIR /app`, so welcome email rendering works from the container.
- AC-6 The root is a Bun workspace (`workspaces: ["apps/*", "packages/*"]`) with a single `bun.lock`; `apps/site` drops its private lockfile and node_modules.
- AC-7 Turborepo runs `build`, `lint`, `typecheck`, `dev`, and `clean` for TypeScript workspaces only; Go remains behind the backend `Taskfile.yml`.
- AC-8 The root `Taskfile.yml` delegates `run`, `test`, `test:failure`, `test:load:*`, `migrations:*`, and `compose:*` to the backend or root Compose file.
- AC-9 The marketing site builds as a static export to `apps/site/out` after the move, with no visual or content changes.
- AC-10 `packages/ui` exports the existing shadcn primitives (`accordion`, `badge`, `button`, `card`, `dropdown-menu`, `separator`, `sheet`, `tabs`) plus the `cn` helper, and both apps consume it through `transpilePackages`.
- AC-11 `packages/api-client` exposes a typed client for the existing routes: projects, endpoints (including rotate-secret and subscriptions), events, deliveries (including attempts and replay), and API keys. It accepts a base URL and a token provider.
- AC-12 `apps/dashboard` is a Next.js 16 App Router application on port 3001 with Clerk authentication, TanStack Query, and `@cove/ui`; it renders projects, endpoints, events, deliveries, and API keys views against the real backend.
- AC-13 Dashboard configuration is limited to `NEXT_PUBLIC_API_URL`, `NEXT_PUBLIC_CLERK_PUBLISHABLE_KEY`, and `CLERK_SECRET_KEY`; the dashboard origin is added to `COVE_SERVER__CORS_ALLOWED_ORIGINS`.
- AC-14 `.github/workflows/ci.yml` runs all Go jobs with `working-directory: apps/backend` and the correct `go.sum` cache path; `build-image.yml` builds with `context: ./apps/backend`.
- AC-15 CI gains a web job that installs the frozen lockfile and runs lint, typecheck, and build for `apps/site` and `apps/dashboard`.
- AC-16 `README.md`, `ARCHITECTURE.md`, and `AGENTS.md` describe the monorepo layout, new commands, and env file location; `docs/specs/` stays at the root.
- AC-17 `git diff --check` passes and existing backend tests remain green.

## Options considered

- **Keep the repository flat and add `dashboard/` beside `site/`.** Rejected. It creates two ad hoc frontends with duplicated tooling and no shared packages, which is the problem the monorepo solves.
- **Rename the Go module while moving.** Rejected for this phase. It rewrites 109 files for no functional benefit; it can be a separate mechanical change later.
- **Move `e2e/` and `mocks/` to the repository root as sibling tooling.** Rejected. They are part of the `backend` module and would no longer compile outside it.
- **Use a Vite SPA for the dashboard (as the reference does).** Rejected. The repository already standardizes on Next.js, and Clerk middleware plus server-side session handling fit the App Router better.
- **Merge the marketing site and dashboard into one Next app.** Rejected. The site must keep `output: "export"`; the dashboard must not be statically exported.
- **Build shared packages to `dist` with tsc (reference style).** Rejected for this phase. Source-only workspace packages behind `transpilePackages` remove a build step and a stale-`dist` failure mode. Revisit if packages are published externally.
- **Put Go inside Turborepo.** Rejected. Turbo does not model Go's module cache or testcontainers; a backend Taskfile keeps Go commands native and matches the reference.

## Decision

Adopt a Bun + Turborepo monorepo with three applications (`apps/backend`, `apps/site`, `apps/dashboard`) and two shared source packages (`packages/ui`, `packages/api-client`). Move the backend with `git mv`, keep the Go module name `backend`, move `e2e/`, `mocks/`, and `templates/` inside it, and update every path-dependent config. Keep the Go backend driven by its own `Taskfile.yml`; use Turbo only for TypeScript workspaces.

## Rationale

The reference layout is compatible with the current code because Cove was forked from the same backend template. Keeping the module path removes the riskiest part of the move. Separating the static marketing site from the dynamic dashboard respects their different rendering and deployment needs. Extracting UI primitives and an API client avoids duplicating shadcn components and hand-written fetch code between the two frontends.

## Feature design

### Target layout

```text
cove/
├── package.json                 # "cove", workspaces: apps/*, packages/*
├── turbo.json
├── bun.lock
├── Taskfile.yml                 # root delegator and compose tasks
├── compose.yaml
├── .gitignore
├── docs/  assets/  infra/  .github/
├── apps/
│   ├── backend/
│   │   ├── cmd/  internal/  go.mod  go.sum
│   │   ├── e2e/                 # failure tests, load scripts, requests
│   │   ├── mocks/receiver/
│   │   ├── templates/emails/
│   │   ├── Taskfile.yml  .air.toml  .golangci.yml  Dockerfile  .env.example
│   ├── site/                    # @cove/site, static export, port 3000
│   └── dashboard/               # @cove/dashboard, Next.js + Clerk, port 3001
└── packages/
    ├── ui/                      # @cove/ui
    └── api-client/              # @cove/api-client
```

### Backend move

Move with `git mv` to preserve history:

`cmd/`, `internal/`, `go.mod`, `go.sum`, `e2e/`, `mocks/`, `templates/`, `Taskfile.yml`, `.air.toml`, `.golangci.yml`, `Dockerfile`, `.env.example`. The local untracked `.env` moves to `apps/backend/.env`.

Required configuration updates:

| File | Change |
|---|---|
| `apps/backend/Taskfile.yml` | Keep Go tasks. Remove `compose:*` (moved to root). Paths remain module-relative. |
| `.air.toml` | Moves unchanged; `env_files = [".env"]` now resolves to `apps/backend/.env`. |
| `compose.yaml` | `build.context: ./apps/backend`; `env_file: ./apps/backend/.env`. |
| `apps/backend/e2e/docker-compose.test.yml` | Receiver volume `..:/src` (was `.:/src`). |
| `apps/backend/Dockerfile` | Build context is `apps/backend`. Add `WORKDIR /app` and `COPY templates ./templates` to the final stage. |
| `apps/backend/e2e/run-load-tests.sh`, `get-clerk-token.sh` | Resolve `.env` from the backend directory. |
| Root `Taskfile.yml` | Delegate `run`, `test`, `test:failure(:nightly)`, `test:load:*`, `migrations:*`, `tidy` with `dir: apps/backend`; own `compose:*`. |
| `.gitignore` | Replace `site/*` entries with `apps/site/*`; add `node_modules/`, `.turbo/`, `apps/backend/tmp/`, `apps/dashboard/.next/`, `apps/dashboard/out/`. |

Go source, SQL migrations, tests, and the embedded migration FS are unchanged.

### Workspace root

`package.json`:

```json
{
  "name": "cove",
  "private": true,
  "workspaces": ["apps/*", "packages/*"],
  "packageManager": "bun@1.4.3",
  "scripts": {
    "build": "turbo run build",
    "dev": "turbo run dev",
    "lint": "turbo run lint",
    "typecheck": "turbo run typecheck",
    "clean": "turbo run clean"
  },
  "devDependencies": { "turbo": "^2", "typescript": "^5" }
}
```

`turbo.json` mirrors the reference: `build` depends on `^build` with `.env*` inputs, `lint` and `typecheck` depend on dependencies, `dev` is persistent and uncached, `clean` is uncached.

Moving the site: `git mv site apps/site`, rename its package to `@cove/site`, delete `apps/site/bun.lock`, `node_modules`, `.next`, `out`, and `tsconfig.tsbuildinfo`, then run `bun install` at the root. Keep `output: "export"`.

### `packages/ui`

- Move `site/components/ui/*.tsx` and the `cn` helper (`site/lib/utils.ts`) into `packages/ui/src`.
- Package exports: `"."` barrel plus `./lib/utils`.
- Rewrite internal imports of `@/lib/utils` to `@cove/ui/lib/utils` and `@/components/ui/*` to `@cove/ui`.
- Tailwind v4 does not scan workspace packages by default: add `@source "../../../packages/ui/src";` to each app's `globals.css`.
- Source-only ESM package; apps set `transpilePackages: ["@cove/ui"]`.

### `packages/api-client`

`createClient({ baseUrl, getToken })` returning typed methods that mirror the existing routes:

| Group | Methods |
|---|---|
| Projects | `list`, `get`, `create` |
| Endpoints | `list`, `get`, `create`, `update`, `delete`, `rotateSecret` |
| Subscriptions | `list`, `replace`, `delete` |
| Events | `list`, `get`, `createWithApiKey` |
| Deliveries | `list`, `get`, `attempts`, `replay` |
| API keys | `list`, `create`, `delete` |

Requests set `Authorization: Bearer <token>` for user routes and `X-Cove-Project` for project-scoped routes. Types mirror `internal/model` DTOs. The client throws typed errors that carry the RFC 7807 problem details body.

### `apps/dashboard`

- Next.js 16 App Router, `@clerk/nextjs`, TanStack Query, `@cove/ui`, `@cove/api-client`, port 3001.
- `middleware.ts` protects all routes except `/sign-in` and `/sign-up`.
- Routes under `(dashboard)`: `/projects`, `/projects/[id]/endpoints`, `/projects/[id]/events`, `/projects/[id]/deliveries`, `/projects/[id]/api-keys`, `/settings`.
- Endpoint detail actions: rotate secret, manage subscriptions, delete.
- Delivery detail actions: view attempts, replay failed delivery.
- Environment: `NEXT_PUBLIC_API_URL`, `NEXT_PUBLIC_CLERK_PUBLISHABLE_KEY`, `CLERK_SECRET_KEY`.

Backend configuration: add `http://localhost:3001` (and the deployed dashboard origin) to `COVE_SERVER__CORS_ALLOWED_ORIGINS`. No code change is required because CORS is config-driven.

### CI

- `ci.yml`: add `defaults.run.working-directory: apps/backend` to Go jobs or set it per step; update `setup-go` `cache-dependency-path: apps/backend/go.sum`; set golangci-lint `working-directory: apps/backend`; update k6 volume to `$PWD/apps/backend/e2e/load`.
- `build-image.yml`: `context: ./apps/backend`.
- Add a `web` job: `bun install --frozen-lockfile`, then `turbo run lint typecheck build --filter=@cove/site --filter=@cove/dashboard`.

### Documentation

- `README.md`: new project layout, prerequisites (Bun, Go, Task, Docker), quick start (`bun install`, `cd apps/backend`, `task run`), dashboard commands and env.
- `ARCHITECTURE.md`: add a monorepo section and note that layered backend architecture is unchanged.
- `AGENTS.md`: update paths (`internal/` → `apps/backend/internal/`), commands, env location, and the rule that backend work runs from `apps/backend`.
- Add `apps/backend/AGENTS.md` pointing at the root contract for path scoping.
- `docs/specs/` stays at the root.

## Build plan

✓ 1. Record a green baseline (`go build ./...`, `go test ./...`), create `refactor/monorepo`. Tag AC-2, AC-17.
✓ 2. `git mv` backend files into `apps/backend`; move `.env` and update `.air.toml`, `Taskfile.yml`, `.gitignore`. Tag AC-1, AC-2, AC-3, AC-4.
✓ 3. Update `compose.yaml`, `e2e/docker-compose.test.yml`, and the Dockerfile including the templates copy. Verify `docker compose build`. Tag AC-4, AC-5.
✓ 4. Add root `package.json`, `turbo.json`, install Bun workspaces; move `site` to `apps/site` and remove its lockfile and build artifacts. Tag AC-6, AC-7, AC-9.
✓ 5. Add root `Taskfile.yml` delegation; verify all Go tasks from `apps/backend` and Compose tasks from the root. Tag AC-8.
✓ 6. Create `packages/ui`, move primitives and `cn`, update site imports and Tailwind `@source`, rebuild the static site. Tag AC-10.
✓ 7. Create `packages/api-client` with typed methods, token provider, and problem-details errors; add unit tests for URL building and error mapping. Tag AC-11.
✓ 8. Scaffold `apps/dashboard` with Clerk, TanStack Query, base layout, and the projects view. Tag AC-12, AC-13.
✓ 9. Add endpoint, event, delivery, API key, and settings views plus rotate/replay/subscription actions. Tag AC-12.
✓ 10. Update CI workflows and add the web job. Tag AC-14, AC-15.
✓ 11. Update `README.md`, `ARCHITECTURE.md`, `AGENTS.md`, and add `apps/backend/AGENTS.md`. Tag AC-16.
✓ 12. Run `gofmt`, `go vet`, `go build`, full backend tests, both Next builds, and `git diff --check`. Tag AC-17.

## Consequences

### Positive

- One install and one lockfile for all TypeScript workspaces.
- The dashboard can reuse UI primitives and a typed API client instead of duplicating them.
- Backend code and tests are untouched, so behavior risk is limited to path and config errors.
- CI gates both frontends alongside the existing Go checks.

### Negative and tradeoffs

- Adds Bun, Turbo, and workspace hoisting to a previously Go-only workflow.
- Root-relative paths in scripts, CI, Compose, and docs all need updates; missing one is the main failure mode.
- Source-only packages require `transpilePackages` and correct Tailwind `@source` configuration.
- A second Node app increases CI time and dependency surface.

### Neutral

- No database schema changes, no new backend endpoints, no product behavior changes.
- The Go module name remains `backend`.
- `docs/specs/` and `infra/` remain at the root.

## Follow-up

- Optionally rename the Go module to a domain path as a separate mechanical change.
- Optionally add `packages/openapi` to generate a contract from the Go handlers and replace hand-written API types.
- Optionally migrate the HTML email template to a `packages/emails` React Email package that exports into `apps/backend/templates/emails`.
- Add dashboard deployment (Vercel or container) and a preview environment.

## References

- Reference layout: `https://github.com/sriniously/go-boilerplate`
- `AGENTS.md`
- `ARCHITECTURE.md`
- `docs/specs/phase-06.md`
