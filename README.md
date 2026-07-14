# Service Layout for Go

A template for Go services built on the
[`quenbyako/core`](https://github.com/quenbyako/core) runtime. It ships a
working example application wired with compile-time dependency injection, a full
linting and formatting toolchain across every file format in the repository, and
machine-enforced architecture rules — so a fresh copy is ready to build on
without setup.

## What you get

- A runnable example binary (`yourapp`) and application, assembled with
  [`goforj/wire`](https://github.com/goforj/wire) compile-time DI.
- A parallel-start / reverse-order-teardown lifecycle for background jobs.
- Configuration from the environment via a typed `core.ActionConfig` struct.
- Explicit, non-global observability (logging, tracing, metrics) through OTel.
- Enforced architecture (`go-arch-lint`) and a broad linter set for Go, YAML
  and Markdown.
- A `Taskfile` that ties build, generate, lint, test and Docker together.

## Conventions

The template uses these placeholders throughout; a copy renames them to taste,
by hand — no script is required.

- `example.com/service-template` — the Go module path, in `go.mod` and every
  import.
- `yourapp` — the binary and application name, in `cmd/`, `internal/apps/` and
  the task names.
- `YOURAPP_` — the environment-variable prefix, in `cmd/yourapp/root/env.go`.

## Repository layout

```text
cmd/{name}/            application binaries (entry point, config, command action)
contrib/{module}/      self-contained modules with their own go.mod
internal/apps/{name}/  applications: wire composition roots
docs/                  long-form documentation (architecture, and more)
.agents/rules/         editor-loaded rules for AI assistants
```

`AGENTS.md` at the repository root is the authoritative guide to structure and
rules; each subdirectory carries its own `AGENTS.md` scoped to that directory.
The template fixes a *composition style*, not a *domain architecture* — any
internal architecture that respects the invariants in `AGENTS.md` fits.

## Tasks

The `Taskfile` drives every routine action ([Task](https://taskfile.dev)):

- `task generate` — regenerate code, including the wire injector.
- `task build` — generate, then build the binary into `dist/`.
- `task test` — run tests with the race detector and shuffled order.
- `task lint` — run every linter: Go, architecture, YAML, Markdown.
- `task validate` — `lint` followed by `test`.
- `task docker` — build the container image.
- `task doctor` — report which required and optional tools are installed.

## How an application is composed

An application under `internal/apps/{name}/` is a composition root. It exposes a
single `Build(ctx, opts...)` constructor that applies functional options,
validates them, and calls a wire-generated injector to assemble the object
graph. The binary under `cmd/{name}/` translates configuration into options,
builds the application, and runs it.

The dependency graph is declared in `wire.go` (compiled only under the
`wireinject` build tag) and generated into `wire_gen.go`. Regenerate it with
`task generate`. See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for the full
picture.

## Configuration

Runtime configuration is a struct implementing `core.ActionConfig`
(`cmd/yourapp/root/env.go`). Fields bind to environment variables through struct
tags and provide defaults, exposing the log level, certificate paths, secret
DSNs and the trace endpoint to the runtime.

## Documentation

- [AGENTS.md](AGENTS.md) — structure and rules, for humans and AI assistants.
- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) — composition model in depth.
- [CONTRIBUTING.md](CONTRIBUTING.md) — toolchain, workflow and standards.

## Licence

Proprietary. See [LICENSE](LICENSE).
