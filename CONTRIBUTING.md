# Contributing to Ardoise

Bug reports, fixes, and features are welcome. For a change larger than a bug fix, open an issue first so we can agree on the approach before you write code.

## Set up

You need Go 1.26.11 or later, Bun 1.3.14, and Docker. The README's [Run it locally](README.md#run-it-locally) section starts the app.

## Make a change

1. Fork the repository and create a branch from `main`.
2. Write a test that fails without your change. Backend tests sit next to the code they test. Frontend unit tests live in `apps/frontend/src`, and browser tests live in `apps/frontend/e2e`.
3. Make the change. Keep backend code inside the layer rules in [docs/architecture.md](docs/architecture.md). `arch_test.go` fails the build when an import breaks them.
4. Run every check:

	```bash
	go -C tools run ./dev verify
	```

	To run it before each commit, enable the hook with `git config core.hooksPath .githooks`.

5. Open a pull request against `main` and fill in the template.

## Commit messages

Use [Conventional Commits](https://www.conventionalcommits.org/): `fix: ...`, `feat: ...`, `refactor: ...`, `test: ...`, `docs: ...`, `build: ...`, or `chore: ...`. The subject says what changed. The body says why.

## Record significant decisions

A change to a layer rule, the API contract, a security property, or the build, test, or deploy process needs an architecture decision record. Copy the format of an existing file in [docs/adr](docs/adr/) and add the next number.

## Code style

- `gofmt` and the golangci-lint config in `.golangci.yml` define Go style. `verify` runs both.
- Write a comment only to explain a reason the code cannot show.

## License

By contributing, you agree that your contribution is licensed under the [AGPL-3.0](LICENSE).
