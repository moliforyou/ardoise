---
status: accepted
date: 2026-12-01
---

# Enforce hexagonal layering with a test

## Context and problem statement

The backend follows a hexagonal layout: `domain`, `application`, and adapters under `infrastructure/<family>`. Nothing checked it. The golangci-lint depguard rule was a flat allow-list of every package, so a planted `application` → `postgres` import and a `domain` → `database/sql` import both passed lint. `application` also imported a JWT library to sign tokens, while the `hmac` adapter verified them.

## Considered options

1. Layered depguard rules in `.golangci.yml`.
2. A Go test that reads each package's imports with `go/build` and checks them against a table of layer rules.

## Decision outcome

Chosen option: 2, `apps/backend/internal/core/arch_test.go`.

Both options caught the planted `application` → `postgres`, `domain` → `database/sql`, and `postgres` → `http/middleware` imports. Only the test caught a new adapter family, `infrastructure/cache` importing `postgres`. Depguard rules name each family, so a new family is unchecked until someone adds a rule. The test derives the family from the path and fails on any package that sits in no layer. It runs in about 0.2 s inside `go test`, so it needs no extra tool.

Token issuing moved behind an `application.TokenIssuer` port that the `hmac` adapter implements, and `libs/shared/jwt` was folded into that adapter.

### Consequences

- Good: a layering violation fails `go test` with the file, line, and broken rule.
- Bad: the stdlib check uses a heuristic (no dot in the first path element), so a vanity import path without a dot would count as stdlib.

### Confirmation

`go -C tools run ./dev unit` runs the test. Commit `f85ae5a` introduced it.
