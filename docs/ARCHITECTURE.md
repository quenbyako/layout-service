# Architecture

This document describes the composition model the template imposes and the
conventions it merely suggests. The distinction matters: the **composition
model** is enforced by `.go-arch-lint.yml` and the build; the **domain
conventions** are recommendations you adopt only when they help.

## Layers

Three layers are enforced, outermost to innermost:

```text
cmd/{name}/            binary: build the runtime context, dispatch a command
    │  depends on
    ▼
internal/apps/{name}/  application: a wire composition root
    │  depends on
    ▼
domain packages        your business logic, organised however it needs to be
```

Cross-cutting, both layers may depend on `contrib/` modules and on
`quenbyako/core`. The dependency direction never reverses: a binary knows its
application; an application knows its domain packages; domain packages know
neither. `go-arch-lint check` fails the build if an import crosses a boundary the
`.go-arch-lint.yml` component graph forbids.

## The binary layer

A binary is a shell. `main.go` builds the `core` context — application name,
version stamped through `ldflags`, and the standard I/O pipeline — and hands the
root command to the runtime. The root command (`root/cmd.go`) reads the parsed
configuration (`root/env.go`), converts it into application options, calls the
application's `Build`, and runs the result. No business logic lives here.

## The application layer

An application is a **composition root**: it constructs and connects
collaborators but implements no business rules itself. It has one public entry
point, `Build(ctx, opts...)`, which:

1. starts from `defaultParams()`;
2. applies every functional option, mutating a private `appParams`;
3. validates `appParams` (cheaply, before any expensive wiring);
4. calls the wire-generated injector `buildApp` to assemble the graph.

### Dependency injection with wire

The object graph is described in Go, not assembled by reflection at runtime.

- `wire.go` (`//go:build wireinject`) contains `buildApp`, whose body is a single
  `wire.Build(...)` listing the providers. This file is never part of a real
  build; wire reads it to generate code.
- `wire_gen.go` (`//go:build !wireinject`) is the generated injector: plain Go
  that calls each provider in dependency order. It carries the `//go:generate`
  directive that reproduces it. Never edit it by hand; run `task generate`.

A *provider* is an ordinary function whose parameters are its dependencies and
whose result is what it provides. Wire matches results to parameters by type to
order the calls. Providers read the shared `appParams` rather than taking long
argument lists.

**Marker types** (e.g. `serversWireBind`) let a side-effecting provider — one
that registers or schedules something rather than returning a useful value —
take part in the ordering. The provider returns an empty marker; the consumer
depends on that marker type, forcing wire to run the provider first.

### Runtime lifecycle

`App.Run` delegates to a `lifecycle` that:

- starts every scheduled task in its own goroutine (parallel start);
- aborts and begins teardown on the first task error or context cancellation
  (fail-fast);
- tears tasks down in strict reverse order of scheduling (LIFO), waiting for
  each to exit before cancelling the next.

This lets higher-level services stop before the dependencies they rely on. Tasks
must honour context cancellation, or teardown will block. An unrecovered panic
in a task terminates the process by design.

## Observability

The runtime offers an optional `core.Metrics` provider bundling logging, tracing
and metrics. It is injected explicitly (`WithObservability`) and reaches
providers through `appParams`. There are **no global** loggers, tracers or
meters. `*slog.Logger` is disallowed by the linter; providers take a
`slog.Handler` (bridged to OTel by `newLogger`) or their own typed callbacks.

## Domain conventions (optional)

The template deliberately ships **no domain layer** — you add one in whatever
shape fits. When a layered, ports-and-adapters style suits the problem, the
following convention keeps large applications navigable. It is a suggestion, not
a rule.

- **Ports** — interfaces the domain depends on (storage, external services).
- **Adapters** — concrete implementations of ports (a database, an HTTP client).
- **Use cases** — application-specific orchestration over ports.
- **Controllers** — inbound entry points (HTTP/gRPC handlers, bots) that invoke
  use cases.

Providers for each group are conventionally grouped into `app_ports.go`,
`app_adapters.go`, `app_usecases.go` and `app_controllers.go`. Applications that
need to choose one adapter among several at runtime commonly add a small
port-selection helper (a `constructor[T]` abstraction with priority-ranked
choices); the template omits it until an application actually needs it.

## Schemas and generated code

The project holds no schema or specification files. JSON Schema, OpenAPI,
Protobuf and CUE do not belong anywhere in it — not in `internal/`, not in a
root directory. The sole exception is a `contrib/{module}/`: a self-contained,
would-be separate repository that owns its schemas and their tooling (its own
`buf.yaml`, codegen and lint) under its own rules (see `contrib/AGENTS.md`).
Test fixtures under `testdata/` are the only other carve-out. Wire-generated Go
is regenerated through `task generate`.
