---
status: accepted
date: 2026-12-01
---

# Record architecture decisions in Markdown

## Context and problem statement

Decisions about layering, tooling, and permissions were spread across commit messages and one pull request. A new contributor could not find why the code looks the way it does.

## Decision outcome

Each significant decision gets one file in `docs/adr/`, in the [MADR 4](https://adr.github.io/madr/) format. Files are numbered in order and never renumbered. A decision that changes is superseded by a new record, and the old record's status is set to `superseded by NNNN`.

A record is significant when it changes a dependency rule, a public API contract, a security property, or how code is built, tested, or deployed.
