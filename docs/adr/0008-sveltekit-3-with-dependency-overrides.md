---
status: accepted
date: 2026-12-01
---

# Upgrade to SvelteKit 3 and override vulnerable build dependencies

## Context and problem statement

`bun audit` reported 12 advisories in the frontend's dependencies.

## Considered options

1. Stay on SvelteKit 2 and pin vulnerable transitive packages with `overrides`.
2. Upgrade to SvelteKit 3 with `sv migrate sveltekit-3`.
3. Option 2, plus `overrides` for the packages it leaves behind.

## Decision outcome

Chosen option: 3.

| Option | Advisories left | Build output | Tests |
| --- | --- | --- | --- |
| 1 | 4, all `@sveltejs/kit <3.0.0` | 284 KB | not run |
| 2 | 7, all under Tailwind 3 (`postcss`, `nanoid`, `source-map-js`, `postcss-selector-parser`) | 280 KB | not run |
| 3 | 0 | 280 KB | `verify` passed |

Option 1 cannot reach 0, because every 2.x release of `@sveltejs/kit` is affected. The `overrides` block in `apps/frontend/package.json` lists the four packages Tailwind 3 still pulls in old copies of.

### Consequences

- Good: `bun audit` exits 0.
- Bad: the overrides must be removed when Tailwind is upgraded, or they may pin older versions than Tailwind needs.
- Bad: Vite 8 binds `localhost` to `::1` only, so e2e uses `127.0.0.1`. Playwright's own readiness check hung in about one run in three. `tools/dev` now starts Vite itself and polls it with a 1 s per-request timeout.

### Confirmation

Commits `23b1b47` and `43eb9dd`.
