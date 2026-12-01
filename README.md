# Ardoise

Ardoise is an open-source expense-splitting app. You track shared costs, organize people into groups, and see who owes whom. "Ardoise" is French slang for a running tab, the slate a café keeps of what you owe.

[![CI](https://github.com/moliforyou/ardoise/actions/workflows/ci.yml/badge.svg)](https://github.com/moliforyou/ardoise/actions/workflows/ci.yml)
[![License: AGPL-3.0](https://img.shields.io/badge/License-AGPL--3.0-blue.svg)](LICENSE)

## What it does

- Users register with a username and password and authenticate with a JWT that expires after 24 hours.
- A user creates a group and invites members. An invitee accepts or declines from their inbox. A member with an outstanding balance cannot be removed.
- An expense is split four ways: equally, by exact amounts, by percentage, or by shares. Amounts are integer cents. Remainder cents go to the first participants, so every split sums to the total.
- Balances are reduced to a short list of payments that settles everyone, and a settlement records one of those payments.

## Repository layout

```
apps/backend/        Go API. cmd/api is the server; internal/core holds the app.
apps/frontend/       SvelteKit single-page app, built to static files.
libs/shared/money/   Integer-cents money type used by the backend.
tools/dev/           The command that runs every check and the local stack.
infra/               Pulumi program for a Neon database and a Fly.io app.
```

The Go modules `apps/backend` and `libs/shared` share the workspace in `go.work`. The `tools` module has its own `go.work` so its pinned tools stay out of the backend's dependency graph.

## Architecture

The backend is hexagonal. `apps/backend/internal/core/arch_test.go` enforces these rules on every `go test` run:

| Layer | Package | May import |
|---|---|---|
| Domain | `internal/core/domain` | The standard library except `database/sql`, `net/http` and `os`, plus `libs/shared/money`. |
| Application | `internal/core/application` | Domain, `libs/shared/money`, `github.com/google/uuid`, `golang.org/x/crypto/bcrypt`, and the same standard library as domain. |
| Adapters | `internal/core/infrastructure/<family>` | Domain, application, its own family, and any third-party module. One family never imports another. |
| Test doubles | `internal/core/mocks` | Domain and application. |
| Wiring | `cmd/api` | Anything. |

Ports are interfaces. The repository ports live in `domain/repository.go`. The `Authenticator` and `TokenIssuer` ports live in `application/auth.go`. The test fails when a package sits outside every layer, so a new top-level package needs a rule first.

## Run it locally

You need Go 1.26.11 or later, Bun 1.3.14, and Docker.

1. Clone the repository.

	```bash
	git clone https://github.com/moliforyou/ardoise.git
	cd ardoise
	```

2. Install the frontend dependencies.

	```bash
	(cd apps/frontend && bun install --frozen-lockfile)
	```

3. Start Postgres, the API, and the frontend.

	```bash
	go -C tools run ./dev up
	```

	The API listens on http://localhost:8080 and the frontend on http://localhost:5173. Ctrl-C stops both. The database keeps running in the `ardoise-dev-db` container with its data in the `ardoise-dev-data` volume.

The API applies pending migrations when it starts. It reads these environment variables, and it also loads a `.env` file from the directory it runs in. `.env.example` lists them.

| Variable | Required | Default | Purpose |
|---|---|---|---|
| `DATABASE_URL` | Yes | | Postgres connection string. |
| `JWT_SECRET` | Yes | | HMAC key that signs and verifies tokens. |
| `CORS_ORIGIN` | No | `*` | Allowed browser origin. Set it to your frontend's URL in production. |
| `PORT` | No | `8080` | Listen port. |
| `CLIENT_IP_HEADER` | No | | Header that holds the client IP for login rate limiting. Set it only behind a proxy that overwrites the header on every request. `fly.toml` sets `Fly-Client-IP`. Without it, the limiter uses the TCP peer address. |
| `WEB_DIR` | No | `/web` | Directory of built frontend files to serve. The API serves only `/api` when it is missing. |

## Verify a change

One command runs every check that CI runs:

```bash
go -C tools run ./dev verify
```

`verify` runs these steps in order and stops at the first failure. Each step is also a command of its own, for example `go -C tools run ./dev lint`.

| Step | What it checks |
|---|---|
| `fmt` | `gofmt` finds no unformatted Go files. |
| `lint` | golangci-lint with `.golangci.yml` passes in every Go module, and `deadcode` finds no unreachable function. |
| `unit` | Go tests pass without a database. |
| `race` | The same tests pass under the race detector. |
| `fuzz` | Every fuzz target runs for 200,000 executions without a failure. |
| `integration` | Go tests pass against a new Postgres database, including the migration down-and-up test. |
| `frontend` | Frontend unit tests, `svelte-check`, and the production build pass. |
| `e2e` | Playwright passes against the built API and a new Postgres database. |

Go tests run with `-shuffle`. `verify` prints the seed, and `-seed N` repeats an order. Add `-v` to stream each command's output. Postgres runs in a throwaway container on a random port, and the command removes the container when it exits or when you press Ctrl-C. golangci-lint, deadcode, and govulncheck are pinned in `tools/go.mod`. The Postgres image is pinned by digest in `tools/dev/main.go`.

`go -C tools run ./dev vuln` runs govulncheck and `bun audit`. Its result depends on today's advisory data, so it runs in the weekly `Vulnerabilities` workflow and not in `verify`.

To run `verify` before every commit, enable the hook:

```bash
git config core.hooksPath .githooks
```

## API

Every path below except `/health` and `/api/auth/*` needs an `Authorization: Bearer <token>` header. Amounts are integer cents, so $10.00 is `1000`.

| Method | Path | Purpose |
|---|---|---|
| GET | `/health` | Liveness check. |
| POST | `/api/auth/register` | Create a user. |
| POST | `/api/auth/login` | Return a token. |
| GET | `/api/users/me` | The caller's user. |
| GET | `/api/users` | Every user. |
| PUT | `/api/users/{id}` | Change your display name. |
| PUT | `/api/users/{id}/password` | Change your password. |
| DELETE | `/api/users/{id}` | Deactivate your account. |
| GET | `/api/friends` | Users who share a group with you. |
| GET | `/api/friends/{user_id}/balances` | Your balance with one friend. |
| POST | `/api/groups` | Create a group. |
| GET | `/api/groups` | Your groups. |
| PUT | `/api/groups/{id}` | Rename a group. |
| DELETE | `/api/groups/{id}` | Delete a group. |
| POST | `/api/groups/{id}/members` | Invite a user. |
| DELETE | `/api/groups/{id}/members/{user_id}` | Remove a member. |
| GET | `/api/invitations` | Your pending invitations. |
| POST | `/api/invitations/{id}/accept` | Join the group. |
| POST | `/api/invitations/{id}/decline` | Decline the invitation. |
| POST | `/api/expenses` | Create an expense. The caller is the payer. |
| GET | `/api/expenses` | Your expenses, or a group's with `?group_id=`. |
| PUT | `/api/expenses/{id}` | Update an expense. |
| DELETE | `/api/expenses/{id}` | Delete an expense. |
| GET | `/api/balances` | Net balances and suggested payments, optionally for `?group_id=`. |
| POST | `/api/settlements` | Record a payment from the caller to `receiver_id`. |

`GET /api/expenses` returns `{"data": [...], "next_cursor": "..."}`. Pass `?limit=` (1 to 100, default 20) and the `next_cursor` value as `?cursor=` to read the next page.

An expense body looks like this:

```json
{
	"group_id": "optional group id",
	"description": "Dinner",
	"total_cents": 9000,
	"split_type": "EQUAL",
	"splits": [{"user_id": "alice"}, {"user_id": "bob"}]
}
```

| `split_type` | `value` in each split |
|---|---|
| `EQUAL` | Ignored. |
| `EXACT` | Cents for that user. The values must sum to `total_cents`. |
| `PERCENTAGE` | Percent for that user. The values must sum to 100. |
| `SHARES` | Share count for that user. |

Split values must be between 0 and 1e15.

## Deploy

`apps/backend/Dockerfile` builds the frontend and the API into one image. The API serves the static frontend from `/web` and the API under `/api` on one port. `fly.toml` deploys that image to Fly.io, and CI deploys every push to `main` after `verify` passes.

To deploy a new copy:

1. Create the Fly app from the committed config.

	```bash
	fly launch --no-deploy
	```

2. Create a Postgres database and attach it. Attaching sets `DATABASE_URL`.

	```bash
	fly postgres create
	fly postgres attach <db-app-name>
	```

3. Set the other secrets. Replace the origin with your app's URL.

	```bash
	fly secrets set JWT_SECRET=$(openssl rand -hex 32) CORS_ORIGIN=https://<your-app>.fly.dev
	```

4. Deploy.

	```bash
	fly deploy
	```

The image runs on any host that can reach a Postgres database.

## License

[AGPL-3.0](LICENSE)
