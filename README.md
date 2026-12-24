# Gavel

Gavel runs tests, linters and fixtures locally or on remote runners and combines the results in one report. Share slots across worktrees, deliver browser feedback to coding agents and verify TODOs independently.

## Install

Download a [release archive](https://github.com/flanksource/gavel/releases/latest) for macOS or Linux. Follow the [installation guide](docs/content/docs/getting-started.mdx#install) to check its digest, extract the binary and verify the installed version.

Build from a source checkout with `make build`; the binary is written to `.bin/gavel`.

## Quick start

```bash
gavel test
gavel lint
gavel test --lint --fixtures --dry-run
gavel test --lint --fixtures --ui
```

## Documentation

Browse [gavel.flanksource.com/docs](https://gavel.flanksource.com/docs) or read the [documentation source](docs/content/docs/getting-started.mdx).

- [CLI usage](docs/content/docs/cli-usage.mdx) and [GitHub Action](docs/content/docs/github-action.mdx)
- [Testing](docs/content/docs/test-execution.mdx), [linting](docs/content/docs/lint-execution.mdx), and [reporting](docs/content/docs/reporting.mdx)
- [Remote runners](docs/content/docs/infrastructure.mdx#remote-runners) and [machine-wide slots](docs/content/docs/configuration-reference.mdx#machine-wide-slots)
- [Chrome extension](extension/README.md) and [independent TODO verification](docs/content/docs/verification.mdx)
- [Fixtures](docs/content/docs/fixtures-overview.mdx) and [worked service guides](docs/content/docs/fixture-kind-services.mdx)
- [TODO workflows](docs/content/docs/todo-engine.mdx), [PR-linked TODOs](docs/content/docs/pr-todos.mdx), and [pull requests](docs/content/docs/pull-requests.mdx)
- [Configuration](docs/content/docs/configuration-reference.mdx), [JSON Schema](gavel.schema.json), and [annotated example](gavel.yaml.example)
- [Agent skills](docs/content/docs/agent-skills.mdx)
- [Embedding the lint engine](docs/content/docs/lint-embedding.mdx): run your own in-process Go linters through `gavel lint`'s engine, reports and UI
- [Hosted authentication](api/README.md): `gavel login` (`--no-browser` for headless terminals), `gavel whoami`, and `gavel logout`. Local tests and linting do not require login. The GitHub Action's `gavel-server` input uploads results through `gavel ci upload`, using `id-token: write` and a repository linked through the Gavel GitHub App. GitLab CI and Azure Pipelines jobs upload with their own ID token or access token ([`gavel ci upload`](MANUAL.md#gavel-ci-upload)).

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for architecture, build/test instructions, PostgreSQL integration tests, and the documentation app. Coding agents should read [AGENTS.md](AGENTS.md).
