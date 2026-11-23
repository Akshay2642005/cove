# Contributing to Cove

Thank you for your interest in contributing. Cove is an open-source webhook
delivery platform, and contributions of all kinds are welcome — bug reports,
feature requests, documentation improvements, and code.

## Code of Conduct

This project follows the [Contributor Covenant Code of Conduct](CODE_OF_CONDUCT.md).
By participating, you agree to uphold it.

## Getting started

1. Fork the repository and clone your fork.
2. Install dependencies: `go mod download` (backend) and `bun install` (site).
3. Copy `.env.example` to `.env` and fill in the values.
4. Start infrastructure: `task compose:up && task migrations:up`.
5. Run the tests: `task test`.

## Development workflow

- Follow the layered architecture: handler → service → repository. Keep
  handlers thin and business logic in services.
- Reuse existing patterns. Before adding a new abstraction, check whether
  the codebase already has one.
- Run `task tidy` (format + tidy modules) before committing.
- Add tests for new behavior; do not weaken existing ones.

## Commit messages

We use [Conventional Commits](https://www.conventionalcommits.org/):

```
<type>(<scope>): <summary>
```

Types: `feat`, `fix`, `docs`, `style`, `refactor`, `perf`, `test`, `build`,
`ci`, `chore`, `revert`. Keep the summary under 72 characters, imperative
mood, no trailing period.

## Pull requests

- Keep PRs focused on a single change.
- Include a clear description and motivation.
- Ensure `task test` passes and there are no lint errors.
- Reference related issues with `Closes #123`.

## Reporting bugs

Open an issue with: expected vs. actual behavior, steps to reproduce, and
environment details. Security issues — see [SECURITY.md](SECURITY.md).

## License

By contributing, you agree that your contributions will be licensed under the
MIT License.