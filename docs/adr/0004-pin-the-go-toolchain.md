---
status: accepted
date: 2026-12-01
---

# Pin the Go toolchain to a patch release

## Context and problem statement

Every `go.mod` said `go 1.26.1`. CI's `setup-go` installed exactly that version, and govulncheck reported 21 reachable standard-library vulnerabilities in it. The Dockerfile used the floating `golang:1.26-alpine` tag, so production and CI built with different compilers.

## Decision outcome

Every module, `go.work`, `tools/go.work`, and the Dockerfile's builder image name the same patch release, `1.26.11`. CI reads it from `go.work`, and local builds download it through `GOTOOLCHAIN=auto`. Moving to a new patch release means changing all of them in one commit.

### Consequences

- Good: local, CI, and production builds use one compiler, and govulncheck reports no reachable vulnerabilities.
- Bad: security patches arrive only when someone bumps the version. The weekly `vuln` workflow reports when that is needed.

### Confirmation

Commit `6bb3191`.
