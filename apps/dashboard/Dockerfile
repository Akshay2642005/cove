# syntax=docker/dockerfile:1

# ---------------------------------------------------------------------------
# Cove Dashboard — production image
#
# Next.js 16 (App Router, `output: "standalone"`) in a Bun workspace monorepo.
#
# Build from the repository root (lockfile + workspace packages live there):
#
#   docker build -f apps/dashboard/Dockerfile \
#     --build-arg NEXT_PUBLIC_API_URL=https://api.example.com \
#     --build-arg NEXT_PUBLIC_CLERK_PUBLISHABLE_KEY=pk_live_... \
#     -t cove-dashboard .
#
# NEXT_PUBLIC_* values are inlined into the client bundle at BUILD time and
# cannot be changed at runtime (see Next.js "Environment Variables" docs).
#
# Secrets are NEVER baked into the image. Provide them at runtime, e.g.:
#   docker run -e CLERK_SECRET_KEY=sk_live_... -p 3001:3001 cove-dashboard
# ---------------------------------------------------------------------------

ARG BUN_VERSION=1.4.3
ARG NODE_VERSION=22

# --------------------------------- base ------------------------------------
FROM oven/bun:${BUN_VERSION} AS base
WORKDIR /app
ENV NEXT_TELEMETRY_DISABLED=1

# --------------------------------- deps ------------------------------------
# Install dependencies in their own cached layer: source changes don't bust
# the install cache. Bun workspaces need every member's manifest + the
# lockfile, but no source code.
FROM base AS deps
COPY package.json bun.lock tsconfig.base.json ./
COPY apps/dashboard/package.json apps/dashboard/package.json
COPY apps/site/package.json apps/site/package.json
COPY packages/api-client/package.json packages/api-client/package.json
COPY packages/ui/package.json packages/ui/package.json
RUN --mount=type=cache,target=/root/.bun/install/cache,sharing=locked \
    bun install --frozen-lockfile

# ------------------------------- builder -----------------------------------
FROM base AS builder

# --- Build-time configuration ----------------------------------------------
# NEXT_PUBLIC_API_URL: Cove API origin, reachable from the end user's browser
# (not a container-internal address). Defaults match local `docker compose`.
ARG NEXT_PUBLIC_API_URL=http://localhost:8080
# NEXT_PUBLIC_CLERK_PUBLISHABLE_KEY: Clerk publishable key (public by design).
# Use a pk_live_... key for production builds.
ARG NEXT_PUBLIC_CLERK_PUBLISHABLE_KEY

ENV NEXT_PUBLIC_API_URL=${NEXT_PUBLIC_API_URL} \
    NEXT_PUBLIC_CLERK_PUBLISHABLE_KEY=${NEXT_PUBLIC_CLERK_PUBLISHABLE_KEY} \
    NODE_ENV=production

COPY --from=deps /app /app
COPY apps/dashboard apps/dashboard
COPY packages packages

RUN bun run --cwd apps/dashboard build

# ------------------------------- runner ------------------------------------
# Minimal, non-root production image. `output: "standalone"` emits a
# self-contained server with only the traced production node_modules.
FROM node:${NODE_VERSION}-alpine AS runner
WORKDIR /app

ENV NODE_ENV=production \
    NEXT_TELEMETRY_DISABLED=1 \
    PORT=3001 \
    HOSTNAME=0.0.0.0

# Non-root user (stable ids match the Next.js reference Dockerfile).
RUN addgroup --system --gid 1001 nodejs \
    && adduser --system --uid 1001 nextjs

# Standalone output preserves the monorepo layout: server.js lives under
# apps/dashboard/, with traced node_modules at the root.
COPY --from=builder --chown=nextjs:nodejs /app/apps/dashboard/.next/standalone ./
COPY --from=builder --chown=nextjs:nodejs /app/apps/dashboard/.next/static ./apps/dashboard/.next/static
COPY --from=builder --chown=nextjs:nodejs /app/apps/dashboard/public ./apps/dashboard/public

USER nextjs

EXPOSE 3001

# Liveness: HTTP server responds on $PORT. /sign-in is a public route
# (no Clerk session required); any status < 500 counts as healthy.
HEALTHCHECK --interval=30s --timeout=5s --start-period=20s --retries=3 \
    CMD node -e "require('node:http').get('http://127.0.0.1:'+(process.env.PORT||3001)+'/sign-in',r=>process.exit(r.statusCode<500?0:1)).on('error',()=>process.exit(1))"

# Runtime-only secrets are read from the environment, e.g. CLERK_SECRET_KEY.
CMD ["node", "apps/dashboard/server.js"]
