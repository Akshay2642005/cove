# 0001. Rebuild the admin dashboard to the new Cove design

**Date**: 2026-12-01
**Status**: Complete

## Summary

This spec rebuilds the whole Cove admin dashboard in `apps/dashboard` around the visual system in `docs/design/Design.html`: a project scoped shell, an Overview screen with real delivery metrics, and redesigned Deliveries, Delivery detail, Endpoints, Events, API keys, Projects and Settings screens, in both dark and light themes. It adds one read only backend endpoint that aggregates delivery data on the fly, and extends the delivery list payload with the event type and endpoint URL the new list needs. The work stays inside the existing layers and conventions: repository, service, handler and router on the backend, and the existing Next.js app plus `packages/ui` on the frontend.

## Context

The dashboard today works but it is a plain utility console. It has one dark theme, a top level tab bar per project, and tables that show short ids where an operator needs a host, an event type and a plain sentence about what went wrong. The design reference in `docs/design/Design.html` defines a much stronger operator experience: a persistent project shell, attention first ordering on Overview, delivery lists grouped by endpoint host, a delivery detail page with an attempt timeline, and an endpoint table with success and enable state. That design assumes metrics the product does not expose today, because the backend has no aggregate read path and the delivery list response carries only ids.

Without a plan the team would either fake Overview numbers (unacceptable in an operations tool) or rebuild screens one by one in styles that drift. The dashboard is also the surface customers judge reliability by, so "looks close enough" is not enough: the design defines exact tokens, spacing and status language, and both a dark and a light palette used by real teams. Phase 07 delivered the app shell and the API client; this work replaces their presentation and adds the one read model the screens need.

## Requirements

**User stories**:

- As a Cove operator, I want to open a project and see what needs attention and how deliveries are performing, so that I can fix failures before customers notice.
- As a Cove operator, I want to scan deliveries by endpoint host and status, so that I can find the delivery that failed and replay it.
- As a Cove operator, I want to inspect one delivery's attempts, response data and payload, so that I can explain a failure without leaving the console.
- As a Cove operator, I want to manage endpoints, subscriptions, secrets and API keys from the same shell, so that routine operations stay in one place.
- As a teammate working in bright or dark environments, I want a theme toggle that is remembered, so the console is comfortable and readable.

**Acceptance criteria** (the contract, each criterion is IDed and independently checkable):

- **AC-1**: The dashboard uses the design tokens from `docs/design/Design.html` for both palettes: background, surface, card, raised, line, text, muted, accent, accent text, and the delivered, retry, failed and queued status colors plus the four chart series colors. Dark is the default, a visible control switches theme, the choice survives reload, and neither theme shows a flash of the wrong palette on load.
- **AC-2**: Every authenticated screen renders inside the new shell: a 220px sidebar with the Cove wordmark and project switcher, a command palette entry point, primary navigation (Overview, Deliveries, Endpoints), a secondary navigation group (Events, API keys), live view shortcuts (Needs replay, Retrying, Slow endpoints), and a user row. The main area is a bordered surface panel with the screen's own top bar. Below 1024px the sidebar collapses into a sheet opened from a header control, and the main panel takes the full width.
- **AC-3**: `GET /api/v1/overview` returns, for one project and a UTC time range, the totals (events received, deliveries, delivered, failed, in flight, success rate, p95 attempt duration, current backlog, delivered first try, delivered after retry), the same metrics for the previous equal length range where they are computable, a daily series of deliveries per endpoint, per endpoint statistics, status counts for the delivery tabs, and up to five failed deliveries for the attention card. Results are cached for 30 seconds per project and range, and the endpoint rejects ranges longer than 90 days or with `from` not before `to` with a 400.
- **AC-4**: Overview shows needs attention first (failed deliveries with event type, host, reason, attempt count and a working Replay action), then four stat cards with deltas against the previous range where computable, a deliveries by endpoint area chart with four series and a legend, an endpoint table with delivery share bars, success bars and p95, and an outcomes strip (delivered first try, delivered after retry, failed, in flight). Range tabs (7, 14, 30 days, Custom) drive all data, Custom is capped at 90 days, and the selected range lives in the URL. Export downloads a CSV with the summary values and the daily series.
- **AC-5**: Deliveries lists deliveries grouped by endpoint host with a collapsible group header, tabs for All, Needs replay, Retrying, In flight and Delivered with counts, and rows that show a status dot, short id, event type, a plain note (for example "Attempt 3 in 20s after a timeout"), status badge, attempts as `used/max`, and relative age. Groups load 100 rows in total initially, and a group with more rows offers Load more that appends the next page for that group. Filter and Display open working menus (endpoint, event type, compact rows, note visibility). The tab and filters are in the URL and the list refreshes every 15 seconds while the tab is visible.
- **AC-6**: Delivery detail shows a breadcrumb, a status badge and a working Replay delivery action, four KPI cards (status, attempts, total time, last response), an attempts timeline drawn to the range's scale where each attempt row expands to reveal response status, response body, error and attempt metadata, and a side panel with delivery metadata, the event payload, and the last attempt's stored response. No header, signature or other value that the backend does not store is displayed as if it were real.
- **AC-7**: Endpoints shows each endpoint's URL and id, its subscribed event types, its success rate from the overview data for the selected range, an enable switch that calls the existing update endpoint, an Add endpoint action, a Rotate secret action, and an overflow menu with Edit URL, Subscriptions, Enable or Disable, and Delete. Every action that exists in the current console is reachable. Slow endpoints opens this screen sorted by p95 descending.
- **AC-8**: Events, Event detail, API keys, Projects and Settings are redesigned with the same primitives, spacing and status language as the main screens, and every current capability remains available (event type filter, payload and delivery list, key create and revoke, key shown once, project create, account details, API base URL and curl example).
- **AC-9**: `Cmd` or `Ctrl` plus `K` opens a command palette that searches projects, static destinations inside the current project, and, when the query looks like an id or a short id of at least 8 characters, looks up an event and a delivery in the current project and offers to open each. Unmatched queries show a no results state. Escape closes the palette and focus returns to the trigger.
- **AC-10**: The delivery list response includes `event_type` and `endpoint_url`, served by a server side join, and the shared `@cove/api-client` delivery type and the dashboard consume them. No client side N plus 1 lookups are used to render the delivery list.
- **AC-11**: Every screen has a loading state, an empty state and an error state that do not use placeholder metrics. A failed overview request shows an inline error with retry inside the affected cards while the rest of the screen remains usable. No screen displays invented numbers, hosts or event types.
- **AC-12**: Go tests cover the overview repository queries (range boundaries, zero denominators, first try versus retried counts, p95, status counts, attention selection, cache key behavior) and the overview handler (default range, 400 on over 90 days and on `from >= to`, project scoping). The dashboard passes `typecheck`, `lint` and a production build, and the main screens are checked in a browser at 1280 wide in both themes against the extracted design frames.
- **AC-13**: Interactive elements are reachable and operable by keyboard, theme and enable switches expose their state to assistive technology, dialogs trap focus and close on Escape, charts have a text alternative via the endpoint table, and text contrast meets WCAG AA in both palettes.
- **AC-14**: Overview, Deliveries and Delivery detail refetch every 15 seconds while the tab is visible and pause while it is hidden. Replay, endpoint changes, secret rotation and key changes invalidate the relevant queries so the screen reflects the change without a manual reload.

## Options considered

### Option 1: Restyle the existing screens in place

Keep the current shell, tab bar and tables, and apply the new palette, fonts and spacing. No backend work.

**Pros**:
- Smallest change, no API surface to maintain, fastest to ship.
- No risk to existing behaviour.

**Cons**:
- Overview cannot exist honestly: the metrics have no source, so the screen would be fake or missing.
- The design's navigation, grouped deliveries, attempt timeline and endpoint table do not fit the current tab and table structure without the same rewrite.
- The two themes and the design system would still need a token layer, so most of the visual work remains.

### Option 2: New shell, shared primitives and a read only overview endpoint (chosen)

Replace the shell and page composition with the design, extend `packages/ui` with the primitives the design needs, add one aggregate endpoint backed by SQL and a short Redis cache, and extend the delivery list response with the two joined fields.

**Pros**:
- Overview is real, uses one request, and its numbers match the delivery screens because they share the same tables.
- The delivery list stops doing lookups and shows the operator's language.
- Shared primitives keep the redesigned secondary screens consistent.
- The aggregate stays inside the existing handler, service and repository layers, so it is testable and has no new infrastructure.

**Cons**:
- A new backend surface to maintain and to keep in step with the design.
- Cache staleness of up to 30 seconds on Overview.
- More work up front than a restyle, and more visual surface to verify in two themes.

### Option 3: Adopt shadcn registry components for the whole dashboard

Run the shadcn CLI against the dashboard and rebuild the screens from registry blocks instead of the local primitives in `packages/ui`.

**Pros**:
- Fast access to many prebuilt components.
- Registry blocks cover tables, dialogs and sidebars.

**Cons**:
- `packages/ui` already wraps `@base-ui/react` and is shared with `apps/site`; registry output would duplicate or conflict with it.
- The design is a specific visual system, not a generic shadcn theme, so most blocks need the same amount of restyling.
- Two component sources in one repo is the kind of drift this work is meant to remove.

## Decision

**Chosen option**: Option 2: New shell, shared primitives and a read only overview endpoint

Rebuild the dashboard presentation around the design tokens and shell, add the shared primitives the screens need to `packages/ui`, add `GET /api/v1/overview` as a project scoped read model with a 30 second cache, and extend the delivery list payload with `event_type` and `endpoint_url`. Configure the shadcn CLI in the dashboard (a `components.json` matching the site preset, style `base-nova`) for future additions, but build this work from the existing `@base-ui/react` primitives so there is one component source.

**Implementation skills**: `shadcn` (`.agents/skills/shadcn/`)

## Rationale

The design is not a skin. Its Overview ordering, grouped delivery list and attempt timeline all depend on values the product does not return today, so a restyle would either invent data or leave the strongest screens undone. One aggregate endpoint is the smallest honest source: SQL over the tables the delivery screens already read, behind the existing cache helper, with no schema change and no new infrastructure. Extending the delivery list with a join beats client side lookups because the list is the hottest read screen and the backend already joins events to enforce project scoping.

Two themes and a new shell are the expensive parts, and they are only worth paying for once, in a shared token layer and shared primitives, rather than per screen. Keeping `packages/ui` as the single component source avoids the drift that a second registry would create while still letting the shadcn CLI be available for small additions. Data that the backend does not store (request headers and signatures) is left out instead of simulated, because an operations tool that shows plausible but false evidence is worse than one that says "not stored".

## Feature design

### Design system

Three layers, applied in this order:

1. **Tokens** in `apps/dashboard/app/globals.css` as CSS variables on `:root` (light) and `.dark`, mapped into the Tailwind v4 `@theme inline` block. Names follow the design's semantic names: `background`, `surface`, `card`, `raised`, `line`, `text`, `muted`, `accent`, `accent-text`, `success` (delivered), `warning` (retry), `danger` (failed), `queued`, `on-accent`, plus `series-1` to `series-4`. Every existing Tailwind alias (`color-background`, `color-card`, `color-border`, `color-muted-foreground`, `color-primary`, `chart-1` to `chart-5`, sidebar aliases) is re-pointed at these values so current classes keep working.
2. **Primitives** in `packages/ui` (extend the existing files, keep the base ui idiom): `panel` (bordered surface), `stat` (label, value, delta), `status-dot` (pending, processing, delivered, retry_scheduled, failed, in the design's shapes), `status-badge` moved from the dashboard into the package, `toggle` (switch with accessible state), `segmented-tabs`, `empty-state`, `code-block` (with copy), `data-row` (grid row with fixed leading columns), and `dialog` (base ui dialog, replacing the local modal overlay). Tables stay local to the dashboard where they are layout specific.
3. **Screens** compose primitives. Fonts load through `next/font/google` (Inter with 400, 500, 600 and Geist Mono), exposed as `--font-sans` and `--font-mono`; the Geist Pixel Square local font stays only for the Cove wordmark. Type scale: 13px body, 12px meta, 11px badges and mono details, 16px detail titles, 20px mono stat values.

Theme: a blocking inline script in `layout.tsx` reads the stored theme before paint and sets `class="dark"` plus `color-scheme` on `<html>`. A shell control writes the choice to `localStorage` and updates the class. Default is dark.

### Shared primitives contract (slice 2)

Every primitive below lives in `packages/ui/src`, is exported from `packages/ui/src/index.ts`, uses the token classes from slice 1 (`bg-card`, `border-line`, `text-muted-foreground`, `bg-raised`, `bg-accent`), and keeps the package's existing idiom: a plain function component, `data-slot` attributes, `cn()` for class merging, and Base UI primitives where behaviour exists. Sizes come from the design frames, not from taste.

| Primitive | Props | Design values enforced |
|---|---|---|
| `Panel`, `PanelHeader`, `PanelBody`, `PanelFooter` | `variant?: "card" \| "surface"` (card is the default, surface is the 12px main panel) | 1px `line` border, radius 8 card and 12 surface, background `card`, header 13px weight 600 with 14px horizontal padding, body 14px padding, footer top border |
| `Stat` | `label`, `value` (string), `hint?`, `delta?: { value: string, tone: "up" \| "down" \| "flat" }`, `bare?` | label 12px muted, value mono 20px weight 500, delta mono 11px, tone colours `ok` for up, `bad` for down, `retry` for flat, padding 10px 12px, radius 8, `line` border |
| `StatusDot` | `status: DeliveryStatus`, `className?` | 12px circle, 1.5px border; pending dashed `queued`; processing `accent-text` with a transparent top border; delivered filled `ok` with a 2px `surface` inset shadow; retry_scheduled `retry` conic half; failed filled `bad` with the same inset shadow; `aria-hidden` because a text label always sits beside it |
| `StatusBadge` | `status: DeliveryStatus \| "enabled" \| "disabled"`, `className?` | 11px, radius 4, padding 1px 6px, weight 500; failed and retry_scheduled 16% and 10% `retry` tint with `retry` text; processing 14% `accent-text` tint; pending `raised` background with `queued` text; delivered transparent with muted text; copy "Needs replay", "Retrying", "Sending", "Queued", "Delivered", "Enabled", "Disabled" |
| `Toggle` | `checked`, `onCheckedChange`, `label` (required, becomes `aria-label`), `disabled?` | 28 by 16 pill, `accent` when on and `line` when off, 12px thumb inset 2px, wraps Base UI `switch` so state is exposed to assistive technology |
| `SegmentedTabs` | `items: { value, label, count? }[]`, `value`, `onValueChange`, `ariaLabel`, `className?` | 12px weight 500, radius 6, padding 3px 10px, active `raised` background with `text` colour, inactive muted with hover `raised`, count in mono 11px muted; renders as a `group` of pressed buttons so no panel wiring is needed |
| `EmptyState` | `title`, `description?`, `action?`, `tone?: "default" \| "error"` | dashed 1px `line` border, radius 8, centred, padding 32px, title 13px weight 500, description 12px muted, error tone uses `bad` border and text |
| `CodeBlock` | `code` (string), `label?`, `copyable?`, `className?`, `maxHeight?` | mono 11.5px, `card` background inside a `line` border, radius 6, padding 10px 12px, horizontal scroll, optional header row with a copy control that confirms for 1500ms |
| `DataRow` | `columns: string` (CSS `grid-template-columns`), `children`, `as?`, `className?` | 40px min height, 12px gap, centred items, 1px top `line` border, radius 6, hover `raised`; a `header` variant renders 12px muted labels with no hover |
| `Dialog`, `DialogTrigger`, `DialogContent`, `DialogHeader`, `DialogTitle`, `DialogDescription`, `DialogFooter`, `DialogClose` | Base UI dialog props | overlay black at 60% with backdrop blur, content max width 32rem, `card` background, 1px `line` border, radius 12, padding 20px, focus trapped and Escape closes (Base UI behaviour) |

`StatusDot` and `StatusBadge` share one status to tone map so a status can never be amber in one place and red in another. The dashboard's local `components/status-badge.tsx` is deleted when its last caller moves to the package version (slice 6 owns that deletion); until then both exist and the package version is the one new code imports.

### Screens and composition

- **Shell** (`components/app-shell.tsx` rewritten): 220px sidebar, project switcher (Cove wordmark, project initial tile, project name, list of projects, Projects link, Settings link), command palette trigger with `Cmd K`, primary nav with active state, `Views` label with three links that carry real filters, secondary group for Events and API keys, user row at the bottom using the Clerk user. Mobile header with a menu control opens the same content in a sheet. The project shell layout (`app/projects/[projectId]/layout.tsx`) fetches the project and the project list, provides them to the sidebar, and renders the main panel. The `/projects` list and `/settings` render inside the same shell without a current project.
- **Overview** (`app/projects/[projectId]/page.tsx`, replacing the redirect): needs attention card, four stat cards, deliveries by endpoint card (legend, Recharts area chart, endpoint table), outcomes card (tick strip and four way split), range tabs, Export, and a link to Deliveries.
- **Deliveries**: status tabs with counts, Filter and Display menus, grouped list, Load more per group, polling.
- **Delivery detail**: breadcrumb, header actions, KPI row, attempts timeline with expandable rows, side panel with metadata, payload, and last response.
- **Endpoints**: header count and Add endpoint, helper line, table with URL and id, subscriptions, success bar, enable switch, Rotate secret, overflow menu.
- **Events, events detail, API keys, Projects, Settings**: same shell, panel and row primitives. Events keeps the type filter and pagination in the design's list style. Event detail shows the payload code block and the deliveries it created. API keys keeps create, show once, and revoke with dialogs. Projects becomes a card grid with create. Settings keeps account, base URL and curl example in panels.
- **Command palette** (`components/command-palette.tsx`): client component loaded by the shell, opened by keybinding or the sidebar trigger. Sources: the already loaded project list, a static route list built from the current project, and id lookup through `client.events.get` and `client.deliveries.get` when the query is at least 8 characters of hex or a full UUID. Results are keyboard navigable, Escape closes, and selection routes with `router.push`.

### Data model sketch

No table or column changes. The overview reads existing tables:

- `events(id, project_id, event_type, payload, created_at)` for events received and range scoping.
- `deliveries(id, event_id, endpoint_id, status, attempts, last_response_code, last_error, delivered_at, created_at)` joined to `events` for every delivery metric.
- `delivery_attempts(id, delivery_id, attempt_number, response_status, response_body, duration_ms, error, attempted_at, is_replay)` for p95 and total time.
- `endpoints(id, project_id, url, enabled)` for the endpoint dimension.

One migration, `012_overview_indexes.sql`, adds `idx_deliveries_created_at ON deliveries (created_at DESC)` and `idx_delivery_attempts_attempted_at ON delivery_attempts (attempted_at DESC)` and their drops. Existing `events(project_id, created_at DESC)` and the delivery foreign key indexes cover the other join paths. Any future rollup tables are a follow up, not part of this spec.

### Overview read model

Semantics, all in UTC:

- Range: `from` inclusive, `to` exclusive. Defaults to the last 7 days ending at the current time. Maximum span 90 days.
- **events received**: count of events for the project with `created_at` in range.
- **deliveries**: count of deliveries whose event is in the project and whose `created_at` is in range.
- **delivered**: status `delivered` in range. **failed**: status `failed` in range. **in flight**: status in (`pending`, `processing`) plus `retry_scheduled` in range.
- **success rate**: `delivered / (delivered + failed)`, null when the denominator is zero.
- **p95**: `percentile_cont(0.95)` over `delivery_attempts.duration_ms` for attempts whose `attempted_at` is in range and whose delivery belongs to the project.
- **backlog**: current count of `pending`, `processing` and `retry_scheduled` for the project, independent of the range. It has no delta because no history is stored.
- **delivered first try**: delivered with `attempts = 1`. **delivered after retry**: delivered with `attempts > 1`.
- **daily series**: `date_trunc('day', d.created_at AT TIME ZONE 'UTC')` per endpoint, zero filled in the UI for missing days.
- **endpoint statistics**: deliveries, delivered, failed, success rate and p95 per endpoint, ordered by deliveries descending.
- **status counts**: All, Needs replay (`failed`), Retrying (`retry_scheduled`), In flight (`pending` plus `processing`), Delivered, all scoped to the range.
- **needs attention**: up to five failed deliveries in range, newest first, with the joined `event_type` and `endpoint_url` and the delivery fields the card shows.
- **previous period**: the same length window immediately before `from`, returning events received, success rate and p95 only. The UI derives deltas from these; backlog and deliveries deltas are not shown.

Cache: `cache.GetOrSet` with key `overview:{projectID}:{fromRFC3339}:{toRFC3339}` and a 30 second TTL, so repeated tab loads and the 15 second poll do not hit Postgres every time. Cache failure falls through to the database (the existing helper already fails open).

### State transitions

Deliveries keep their existing state machine (`pending` to `processing` to `delivered`, `retry_scheduled` or `failed`); nothing in this spec changes it. The dashboard only reads it. Replay uses the existing endpoint and the existing rules; the new screens must not offer replay for a delivery that is not `failed` (the Overview attention card and detail header only render the action for that state).

### API surface

| Endpoint | Method | Key inputs | Key outputs | Auth | Key errors |
|---|---|---|---|---|---|
| `/api/v1/overview` | GET | `from`, `to` (RFC3339, optional, default last 7 days, max span 90 days) | totals, previous, daily, endpoints, status_counts, needs_attention | Clerk bearer plus `X-Cove-Project` | 400 invalid range, 401 missing or invalid token, 403 project not owned |
| `/api/v1/deliveries` | GET | unchanged, plus joined fields in the response | each delivery now carries `event_type`, `endpoint_url` | Clerk bearer plus `X-Cove-Project` | unchanged |
| `/api/v1/deliveries/:id` | GET | unchanged | same two joined fields added | Clerk bearer plus `X-Cove-Project` | unchanged |

Overview response shape:

```json
{
  "from": "2026-11-24T00:00:00Z",
  "to": "2026-12-01T00:00:00Z",
  "totals": {
    "events_received": 21600,
    "deliveries": 44300,
    "delivered": 40097,
    "failed": 531,
    "in_flight": 3672,
    "success_rate": 0.905,
    "p95_duration_ms": 412,
    "backlog": 37,
    "delivered_first_try": 37260,
    "delivered_after_retry": 2837
  },
  "previous": { "events_received": 19970, "success_rate": 0.918, "p95_duration_ms": 450 },
  "daily": [{ "date": "2026-11-24", "endpoint_id": "…", "endpoint_url": "https://shop.acme.dev/hooks/orders", "count": 1234 }],
  "endpoints": [{ "endpoint_id": "…", "url": "https://shop.acme.dev/hooks/orders", "enabled": true, "deliveries": 18400, "delivered": 18363, "failed": 37, "success_rate": 0.998, "p95_duration_ms": 184 }],
  "status_counts": { "all": 44300, "needs_replay": 531, "retrying": 214, "in_flight": 3458, "delivered": 40097 },
  "needs_attention": [{ "id": "…", "event_id": "…", "event_type": "order.created", "endpoint_id": "…", "endpoint_url": "https://fulfil.northwind.example/webhook", "status": "failed", "attempts": 8, "last_error": "timed out", "last_response_code": null, "created_at": "…" }]
}
```

Backend placement, following the existing layers:

- `internal/repository/overview.go`: `OverviewRepository` with `Summary`, `DailySeries`, `EndpointStats`, `StatusCounts`, `NeedsAttention` and `EventCount`, all taking `ctx`, `projectID uuid.UUID`, `from` and `to time.Time`. Registered as `Overview` in the existing `Repositories` struct and built by `NewRepositories`.
- `internal/service/overview.go`: `OverviewService` validates the range, calls the repository methods, assembles `model.OverviewResponse` and wraps the whole read in the cache helper with the 30 second TTL. Registered as `Overview` in the existing `Services` struct and built by `NewServices`.
- `internal/handler/overview.go`: `OverviewHandler` with `GetOverview`, using the existing `Handle` helper and `parseProjectID`; registered in `Handlers` and in the `/api/v1` router group behind `auth.RequireAuth` and `project.RequireProject`.
- `internal/model/overview.go`: request (query tags and `Validate`), response structs with snake case JSON.
- `deliveryColumnsQualified()` in the delivery repository gains `e.event_type` and `e2.url AS endpoint_url` through joins on `events` and `endpoints`, and `model.DeliveryDetailResponse` gains `EventType` and `EndpointURL`. The delivery list stays paginated and capped at 100 as today.

### Value sourcing

| Action | Value produced or displayed | Source |
|---|---|---|
| Overview stat cards | events received, deliveries, delivered, failed, in flight, success rate, p95, backlog, first try, after retry | `/api/v1/overview` totals, computed in SQL as defined above |
| Stat card deltas | percentage or absolute change against the previous window | `previous` block of the overview response, difference computed in the browser; backlog shows no delta |
| Range tabs and Custom range | `from` and `to` | URL query params, default last 7 days, capped at 90 days, validated by the endpoint |
| Chart series and legend | series color, endpoint label, daily counts | endpoint order in `endpoints` and `daily` rows; colors fixed by `series-1` to `series-4` order |
| Endpoint table bars | deliveries share, success rate, p95 | `endpoints` block; share computed from `deliveries / max(deliveries)` in the browser |
| Outcomes strip and split | first try, after retry, failed, in flight counts and percentages | `totals.delivered_first_try`, `totals.delivered_after_retry`, `totals.failed`, `totals.in_flight`, divided by `totals.deliveries` |
| Attention row | short id, event type, host, reason, attempts, failed state | `needs_attention` items; reason from `last_error` or `last_response_code` |
| Attention and detail Replay | new delivery id and status | existing `POST /deliveries/:id/replay`, then invalidate deliveries and overview queries |
| Delivery row | host, id, event type, note, badge, used/max, age | `deliveries` list joined `event_type` and `endpoint_url`; note derived from `status`, `attempts`, `last_response_code`, `last_error`, `next_attempt_at`, `created_at`; max attempts from the existing retry policy constant exposed to the client as a shared constant |
| Delivery group count and tab counts | per host counts, per status counts | `overview.status_counts` for tabs, current loaded rows plus group total for host headers |
| Detail KPIs | status, attempts, total time, last response | delivery response plus attempts; total time computed from the first attempt to the last attempt or `delivered_at` |
| Attempt timeline | wait time, bar width, duration, expanded detail | `GET /deliveries/:id/attempts`; wait from `attempted_at` differences, bar width scaled to the longest wait plus duration, detail from `response_status`, `response_body`, `error`, `is_replay` |
| Endpoint success and sort | success rate, p95, slowest order | `overview.endpoints` for the selected range; enabled and url from `GET /endpoints` |
| Enable switch | new enabled value | `PATCH /endpoints/:id` with `{enabled}` |
| Export CSV | summary rows and daily series | loaded overview response, built in the browser |
| Command palette results | projects, routes, event or delivery match | project list already loaded, static route list, `GET /events/:id` and `GET /deliveries/:id` for id shapes |

Derived retry maximum: the backend retry policy lives in the delivery configuration; expose the maximum attempt count to the dashboard as a named constant in `@cove/api-client` (for example `MAX_DELIVERY_ATTEMPTS`) so the list and detail agree. If the backend policy changes, that constant changes in the same commit.

### Key invariants

- Every overview query is scoped by `project_id`; a project id is only taken from the `X-Cove-Project` header and checked by `project.RequireProject`.
- `from` must be before `to`, both are truncated to the second, and the span is at most 90 days. The service returns a bad request error for anything else.
- Success rate is null, and the UI prints a dash, when there are no terminal deliveries in range. Percentages never divide by zero.
- p95 is null when there are no attempts in range.
- Backlog is a current snapshot and is never bucketed into the range or given a delta.
- The UI never shows a host, event type or number that is absent from an API response.
- Every visible control does something real. Controls that have no backing capability are removed, not disabled with a tooltip.
- Dark is the default theme; the chosen theme applies before first paint.
- Polling only runs while `document.visibilityState` is `visible` and stops on unmount.
- The delivery list does not exceed 100 rows per request, and Load more appends within the selected group only.

### Security model

Reads use the existing Clerk session plus project ownership middleware; the overview endpoint adds no way to read another project's data and accepts no project id from the client. The cache key includes the project id, so one project's cached row is never served to another. Export is generated in the browser from data already fetched; no new download endpoint or signed URL exists. The command palette's id lookup calls the existing project scoped endpoints, so a guessed id from another project returns not found. No new secrets, no new environment variables.

### Configuration required

None.

### Critical test scenarios

- Happy path: request the overview for a range with events and deliveries and verify totals, daily series, endpoint rows, status counts and attention rows match seeded data, verifies **AC-3**, **AC-4**.
- Range boundaries: a delivery created exactly at `from` is included and one at `to` is excluded; a range of 90 days is accepted and 90 days plus one second is rejected with 400, verifies **AC-3**.
- Zero denominators: a range with events but no terminal deliveries returns a null success rate and null p95, and the screen prints a dash, verifies **AC-3**, **AC-11**.
- First try versus retry: a delivered delivery with one attempt counts as first try, one with three attempts counts as after retry, verifies **AC-3**, **AC-4**.
- Attention selection: only failed deliveries in range appear, newest first, capped at five, verifies **AC-3**, **AC-4**.
- Cache behavior: two calls with the same project and range within 30 seconds issue one set of queries, and a different range or project does not reuse the cached value, verifies **AC-3**.
- Project scoping: a token for another user asking for a project's overview receives 403, and a missing `X-Cove-Project` receives 401 or the middleware's existing error, verifies **AC-3**, **AC-11**.
- Delivery list join: a delivery row carries the correct `event_type` and `endpoint_url`, and list filtering by status still respects project scope, verifies **AC-10**.
- Keyboard and theme: the shell is fully operable with the keyboard, the theme choice survives reload without a flash, and dialogs trap focus, verifies **AC-1**, **AC-13**.
- Failure case: an overview request that fails shows inline retry states without breaking the rest of the screen, verifies **AC-11**.
- Replay: replaying a failed delivery from the attention card creates a new delivery, invalidates the overview and deliveries queries, and the new row appears, verifies **AC-4**, **AC-14**.

## Build plan

Sliced as end to end threads: design layer and shell first because every later slice depends on it, then the delivery list data change with its screens, then the aggregate read model with Overview, then the remaining screens, then the interaction and quality pass. Each slice is shippable on its own.

1. [x] Add `components.json` to `apps/dashboard` (preset matching `apps/site`), and add the design token layer to `app/globals.css` for both palettes with the Tailwind aliases re-pointed, the fonts through `next/font` plus the local wordmark font, and the theme class script and toggle in `layout.tsx`. Satisfies **AC-1**.
2. [x] Extend `packages/ui` with the primitives listed in the design section (`panel`, `stat`, `status-dot`, `status-badge` moved from the dashboard, `toggle`, `segmented-tabs`, `empty-state`, `code-block`, `data-row`, `dialog`), keeping the existing base ui idiom and the package's tests passing. Satisfies **AC-2**, **AC-13**.
3. [x] Rewrite `components/app-shell.tsx` and `app/projects/[projectId]/layout.tsx` into the 220px shell with project switcher, nav groups, views links, user row, mobile sheet, and the main surface panel. Add the command palette shell trigger (palette logic lands in task 11). Satisfies **AC-2**.
4. [x] Backend: join `event_type` and `endpoint_url` in the delivery list and detail response, update `model.DeliveryDetailResponse`, the API client `Delivery` type, and add the shared max attempts constant. Satisfies **AC-10**.
5. [x] Backend: add migration `012_overview_indexes.sql`, `model/overview.go`, `repository/overview.go`, `service/overview.go`, `handler/overview.go`, register all three in the existing structs, and add the route behind the existing middleware. Satisfies **AC-3**.
6. [x] Backend tests: repository aggregate tests against the test database and handler tests for defaults, validation, scoping and cache behavior. Satisfies **AC-12**.
7. [x] Overview screen: range tabs with URL state and the Custom picker, needs attention card with Replay, stat cards with deltas, Recharts area chart with legend, endpoint table with bars, outcomes strip, Export CSV, polling, and loading, empty and error states. Satisfies **AC-4**, **AC-11**, **AC-14**.
8. [x] Deliveries screen: status tabs with counts from the overview, Filter and Display menus, grouped rows with note derivation, Load more per group, polling, URL state, and empty and error states. Satisfies **AC-5**, **AC-11**, **AC-14**.
9. [x] Delivery detail: header actions, KPI row, attempts timeline with expandable rows, side panel with metadata, payload and last stored response, copy actions, polling, and empty and error states. Satisfies **AC-6**, **AC-11**, **AC-14**.
10. [x] Endpoints screen: redesigned table with subscriptions, success bar and p95 from the overview, enable switch, Add endpoint, Rotate secret, overflow menu (Edit URL, Subscriptions, Enable or Disable, Delete), and the slowest first sort. Satisfies **AC-7**, **AC-11**.
11. [x] Command palette: keyboard shortcut, project and page search, id lookup for events and deliveries, keyboard navigation and focus handling. Satisfies **AC-9**, **AC-13**.
12. [x] Redesign Events, Event detail, API keys, Projects and Settings with the same primitives, keeping every current capability and the existing dialogs' behaviour. Satisfies **AC-8**, **AC-11**.
13. [x] Quality pass: keyboard and screen reader checks, contrast in both palettes, responsive sheet below 1024px, table horizontal scroll, chart reflow, view links pointing at real filters, and page metadata. Satisfies **AC-1**, **AC-2**, **AC-13**.
14. [x] Verification: run the Go tests, `bun run typecheck`, `bun run lint` and a production build for the dashboard, then check Overview, Deliveries, Delivery detail and Endpoints in a browser at 1280 wide in both themes against the extracted frames, and record the results in the phase 07 spec's follow up. Satisfies **AC-12**.

## Consequences

**Positive**:
- Every screen shares one token layer and one primitive source, so future screens are cheaper and consistent.
- Overview and Deliveries agree on numbers because both read the same tables.
- Operators see hosts, event types and plain failure reasons instead of short ids.
- Both themes are real, remembered, and applied before paint.
- The overview read model is testable in the existing layers and needs no new infrastructure.

**Negative or tradeoffs**:
- A new aggregate endpoint and its index migration add backend surface to maintain and a 30 second staleness window at peak.
- Overview issues several aggregate queries per cache miss, and the previous period roughly adds a third to that cost. Rollups are the escape hatch if volume grows.
- The delivery list stops at 100 rows per request, so an operator who wants a very large group needs filters rather than scrolling.
- Recharts adds bundle weight to the dashboard, and the chart needs its own responsive and accessibility care.
- Two themes double the visual verification work, and a token rename touches every screen.
- Request headers and signatures are absent from delivery detail, which is less than the design shows.

**Neutral**:
- The old tab bar disappears in favour of sidebar navigation, so a bookmarked `/projects/:id/endpoints` still works but the visual path changes.
- The `Projects` page stays the entry after sign in, and the project shell becomes the normal place to work.
- The dashboard gains no new state library; TanStack Query already covers polling, invalidation and caching.
- `components.json` is added for future shadcn CLI use, but the registry is not used for this work.

## Follow-up

- [ ] Link this spec from `docs/specs/phase-07.md` (the monorepo and dashboard phase) so the two records point at each other, and advance this spec's status with the build.
- [ ] Replace the on the fly overview queries with a rollup table if p95 or the cache miss latency becomes a measured problem.
- [ ] Capture request headers and the signing key version on attempts if delivery detail should ever show the signature block the design includes.
- [ ] Add the shadcn conventions note to `apps/dashboard/AGENTS.md` if the CLI is used beyond this work.
- [ ] Revisit the 100 row delivery list cap once real projects exceed it, or add server side grouping if grouping happens across pages.

## Migration plan

**Strategy**: no migration needed for data. The one schema change is additive indexes, and every screen is replaced inside one app that has no external consumers.

**Phases**:
1. Ship the backend join, the overview endpoint and its indexes. These are additive and invisible to the current UI.
2. Ship the token layer, primitives and shell. Screens still read their existing data, so this phase is presentational.
3. Move each screen to the new composition, starting with Overview and Deliveries, ending with the secondary screens.
4. Remove the old shell, tab bar, modal overlay and local components that nothing imports, and run the full verification pass.

**Rollback**: revert the dashboard commit range to restore the previous shell; the backend additions are inert for older clients and the two indexes can be dropped by the down migration without data loss.

**Risks**: a mid phase deploy could show the new shell over an old screen, which the slice order avoids by keeping every slice internally consistent. The index build on a large `deliveries` table takes a lock unless created concurrently; if the table is already large in an environment, create the index with `CONCURRENTLY` outside the migration transaction and record that as an operational note.
