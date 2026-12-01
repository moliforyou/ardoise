# Architecture

```text
apps/backend/        Go API. cmd/api is the server; internal/core holds the app.
apps/frontend/       SvelteKit single-page app, built to static files.
libs/shared/money/   Integer-cents money type used by the backend.
tools/dev/           The command that runs every check and the local stack.
```

The Go modules `apps/backend` and `libs/shared` share the workspace in `go.work`. The `tools` module has its own `go.work` so its pinned tools stay out of the backend's dependency graph.

## Layers

The backend is hexagonal. `apps/backend/internal/core/arch_test.go` enforces these rules on every `go test` run:

| Layer | Package | May import |
| --- | --- | --- |
| Domain | `internal/core/domain` | The standard library except `database/sql`, `net/http` and `os`, plus `libs/shared/money`. |
| Application | `internal/core/application` | Domain, `libs/shared/money`, `github.com/google/uuid`, `golang.org/x/crypto/bcrypt`, and the same standard library as domain. |
| Adapters | `internal/core/infrastructure/<family>` | Domain, application, its own family, and any third-party module. One family never imports another. |
| Test doubles | `internal/core/mocks` | Domain and application. |
| Wiring | `cmd/api` | Anything. |

Ports are interfaces. The repository ports live in `domain/repository.go`. The `Authenticator` and `TokenIssuer` ports live in `application/auth.go`. The test fails when a package sits outside every layer, so a new top-level package needs a rule first.

Decisions behind this layout are recorded in [`docs/adr`](adr/).
