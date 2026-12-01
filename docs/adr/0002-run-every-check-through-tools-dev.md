---
status: accepted
date: 2026-12-01
---

# Run every check through `tools/dev`

## Context and problem statement

A Makefile drove local checks, CI ran a different set of commands, and the pre-commit hook was a third, 170-line script. The Makefile installed tools with `@latest`, waited for Postgres with `sleep 2`, ran the fuzz step against a package with no fuzz targets, and shared one database between test packages.

## Decision outcome

A Go program in `tools/dev` runs every check: `fmt`, `docs`, `lint`, `unit`, `race`, `fuzz`, `integration`, `frontend`, and `e2e`. `verify` runs all of them in order. CI and the pre-commit hook call `go -C tools run ./dev verify`.

- golangci-lint, deadcode, and govulncheck are pinned as `tool` directives in `tools/go.mod`.
- `tools/` keeps its own `go.work`. Adding it to the root workspace would let the linters' dependencies change the backend's build list, which the Dockerfile builds from.
- Go tests run with `-count=1 -shuffle=<seed>`, and the seed is printed.
- `vuln` (govulncheck and `bun audit`) is not part of `verify`, because its result changes when advisory databases change. It runs weekly in `.github/workflows/vuln.yml`.

### Consequences

- Good: CI, the hook, and a developer run the same steps. Three consecutive runs gave identical results.
- Bad: the invocation is `go -C tools run ./dev`, not `go run ./tools/dev`, because `tools` sits outside the root workspace.

### Confirmation

Commit `8bd18e6` introduced the tool and removed the Makefile.
