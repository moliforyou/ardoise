---
status: accepted
date: 2026-12-01
---

# Start one Postgres container per `verify` run

## Context and problem statement

Integration and e2e tests need a real Postgres database. Reusing a long-lived database lets one run's data leak into the next.

## Considered options

1. testcontainers-go.
2. A long-lived Compose service with a new database per run.
3. `docker run` of a digest-pinned image per run, on a random host port.

## Decision outcome

Chosen option: 3.

Three interleaved runs of each option all passed the integration suite. Time until the database accepted queries:

| Option | Ready | Teardown |
| --- | --- | --- |
| testcontainers-go | 1.01 to 1.70 s | 0.18 to 0.19 s |
| Compose, cold | 1.74 to 1.76 s | 0.01 s |
| Compose, warm | 0.63 s | 0.01 s |
| `docker run` | 0.67 to 0.88 s | 0.19 to 0.22 s |

The suite itself took 3.6 to 3.8 s under every option, so the options differ by about 1 s at most. Option 3 has the fewest moving parts: no library with about 100 modules and a sidecar container, and no state left between runs. Each step gets its own database in the container, and the container is removed when `tools/dev` exits, including on Ctrl-C.

### Consequences

- Good: no port conflicts, and nothing persists between runs.
- Bad: the image digest in `tools/dev/main.go` must be bumped by hand.
