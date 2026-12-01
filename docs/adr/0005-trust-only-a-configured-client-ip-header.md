---
status: accepted
date: 2026-12-01
---

# Trust only a configured client-IP header

## Context and problem statement

The login rate limiter keyed on the first `X-Forwarded-For` entry, which the client writes, and it exempted loopback addresses. Sending `X-Forwarded-For: 127.0.0.1` disabled the limit. Fifteen failed logins all returned 401, where request 11 should have returned 429.

## Considered options

1. Use the last `X-Forwarded-For` entry.
2. Use the TCP peer address, or a header named in configuration that a trusted proxy overwrites.

## Decision outcome

Chosen option: 2. Option 1 depends on how many proxies sit in front of the API. On Fly.io the TCP peer is Fly's proxy, so every client would share one bucket without a header. `CLIENT_IP_HEADER` names the header, and `fly.toml` sets it to `Fly-Client-IP`. When it is unset, the limiter uses the TCP peer address.

### Consequences

- Good: a client cannot pick its own bucket.
- Bad: a deployment behind a different proxy must set `CLIENT_IP_HEADER`, or every client shares the proxy's bucket.

### Confirmation

`TestRateLimiter_ClientIP` covers both cases. Commit `80d3f3a`.
