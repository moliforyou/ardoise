---
status: accepted
date: 2026-12-01
---

# Delete the Pulumi program

## Context and problem statement

`infra/` held a Pulumi program that created a Neon database and a Fly.io app named `ardoise-api`. It was unclear whether production depended on it.

## Decision outcome

`infra/` was deleted, because nothing deploys through it:

- CI deploys with `flyctl deploy` and `fly.toml`. `fly status -a ardoise` shows the app `ardoise`, not `ardoise-api`.
- No Pulumi stack file (`Pulumi.<stack>.yaml`), state backend, or CLI exists.
- The module could not build, because it required `github.com/kislerdm/pulumi-neon/sdk v0.3.0`, which does not exist.
- `fly postgres list` shows no clusters. The database is external, and its URL is the `DATABASE_URL` secret.

### Consequences

- Good: one deployment path, described in the README.
- Bad: the external database is provisioned by hand.

### Confirmation

Commit `a9a49f6`.
