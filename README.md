# Ardoise

Ardoise is an open-source expense-splitting app. You track shared costs, organize people into groups, and see who owes whom. "Ardoise" is French slang for a running tab, the slate a café keeps of what you owe.

[![CI](https://github.com/moliforyou/ardoise/actions/workflows/ci.yml/badge.svg)](https://github.com/moliforyou/ardoise/actions/workflows/ci.yml)
[![License: AGPL-3.0](https://img.shields.io/badge/License-AGPL--3.0-blue.svg)](LICENSE)

## What it does

- Users register with a username and password and authenticate with a JWT that expires after 24 hours.
- A user creates a group and invites members. An invitee accepts or declines from their inbox. A member with an outstanding balance cannot be removed.
- An expense is split four ways: equally, by exact amounts, by percentage, or by shares. Amounts are integer cents. Remainder cents go to the first participants, so every split sums to the total.
- Balances are reduced to a short list of payments that settles everyone, and a settlement records one of those payments.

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

	The API listens on <http://localhost:8080> and the frontend on <http://localhost:5173>. Ctrl-C stops both. The database keeps running in the `ardoise-dev-db` container with its data in the `ardoise-dev-data` volume.

The API applies pending migrations when it starts. It reads these environment variables, and it also loads a `.env` file from the directory it runs in. `.env.example` lists them.

| Variable | Required | Default | Purpose |
| --- | --- | --- | --- |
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

`verify` runs these nine steps in order and stops at the first failure. Each step is also a command of its own, for example `go -C tools run ./dev lint`.

| Step | What it checks |
| --- | --- |
| `fmt` | `gofmt` finds no unformatted Go files. |
| `docs` | markdownlint finds no issue in the Markdown files. |
| `lint` | golangci-lint with `.golangci.yml` passes in every Go module, and `deadcode` finds no unreachable function. |
| `unit` | Go tests pass without a database. |
| `race` | The same tests pass under the race detector. |
| `fuzz` | Every fuzz target runs for 200,000 executions without a failure. |
| `integration` | Go tests pass against a new Postgres database, including the migration down-and-up test. |
| `frontend` | Frontend unit tests, `svelte-check`, and the production build pass. |
| `e2e` | Playwright passes against the built API and a new Postgres database. |

Go tests run with `-shuffle`. `verify` prints the seed, and `-seed N` repeats an order. Add `-v` to stream each command's output. Postgres runs in a throwaway container on a random port, and the command removes the container when it exits or when you press Ctrl-C. golangci-lint, deadcode, and govulncheck are pinned in `tools/go.mod`. The Postgres image is pinned by digest in `tools/dev/main.go`.

`go -C tools run ./dev vuln` runs govulncheck and `bun audit`, and `go -C tools run ./dev links` checks every link in the docs with lychee. Their results depend on outside data, so they run in the weekly `Vulnerabilities` workflow and not in `verify`.

To run `verify` before every commit, enable the hook:

```bash
git config core.hooksPath .githooks
```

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

## Documentation

- [Architecture](docs/architecture.md): repository layout and the enforced layer rules.
- [HTTP API](docs/api.md): endpoints, request bodies, and split types.
- [Architecture decision records](docs/adr/): why the code looks the way it does.
- [Contributing](CONTRIBUTING.md) and [security policy](SECURITY.md).

## License

[AGPL-3.0](LICENSE)
