# bkt-release-smoke-go

A tiny Go CLI used to smoke-test publishing releases with BKT from GitHub
Actions.

The application is intentionally boring. It exists to verify that a public Go
project can:

- build release archives on GitHub-hosted runners;
- publish those archives through the public `bkt` CLI;
- install the published binary from the public BKT registry.

## Usage

```sh
bkt-release-smoke-go
bkt-release-smoke-go --version
```

## Release

Push a tag such as `v0.1.0`, or run the release workflow manually with a tag.
The workflow expects a repository secret named `BKT_API_TOKEN`.
