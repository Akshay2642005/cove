---
name: e2e-reliability
allowed-tools: Bash, Read, Grep, Glob
description: "Run and triage the Cove failure injection and k6 load suites. Documents prerequisites, commands, report locations, and common failure patterns."
---

## Output style (plain words, no dashes, no hyphens)

<!-- OUTPUT-STYLE:START -->
Write everything this skill produces, files and messages alike, in plain simple language. Talk to the reader as `you`, warm and direct like a colleague, and present every step as a recommendation they may run or skip, never an order. Keep technical terms that carry real meaning; explain each in plain words. Never use a dash or a hyphen as punctuation: no em dash, no en dash, and no hyphenated compounds. Write `read only`, not `read-only`. Say it in simple words, or reword the sentence. Code, file paths, command flags, and values other skills match on keep their hyphens. Use short sentences, commas, or parentheses. Clear beats clever.
<!-- OUTPUT-STYLE:END -->

## Prerequisites

- Docker running.
- Go 1.27 or newer.
- A Clerk secret key for k6 setup, or pre created project, endpoint, and API key values.
- `COVE_DELIVERY__ALLOWED_PRIVATE_CIDRS` set to a narrow CIDR when testing against local receivers. Never use it in production.

## Commands

- `task test:failure` runs deterministic failure tests.
- `task test:failure:nightly` adds worker termination and DNS change tests.
- `task test:load:ingestion` runs the ingestion scenario.
- `task test:load:read` runs the read API scenario.
- `task test:load:delivery` runs the delivery pipeline scenario.
- `task test:load:recovery` runs the recovery scenario.

## Reports

- k6 writes JSON and Markdown reports to `e2e/load/reports`.
- Failure tests use standard Go test output.

## Triage

- If Docker is unavailable, tests skip with a clear message.
- If a failure test times out, check container startup and the shortened delivery settings.
- If k6 thresholds fail, compare the observed percentiles with the provisional ceilings and recalibrate after a baseline.
- If production rejects the allowlist, that is expected. Remove `COVE_DELIVERY__ALLOWED_PRIVATE_CIDRS` outside development and test.
