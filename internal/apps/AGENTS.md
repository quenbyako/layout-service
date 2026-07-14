# Applications

Each `internal/apps/{name}/` directory is one application: a composition root
that wires collaborators together with compile-time dependency injection
(`github.com/goforj/wire`) and exposes them to a binary under `cmd/`.

An application package contains **no business logic**. It constructs and
connects the packages that do. Domain code lives in its own packages (organise
them however the domain calls for — the template imposes no domain architecture)
and is referenced from the wire graph.

## Anatomy

The reference application `yourapp` is deliberately small — five files:

- `doc.go` — the package documentation only. No functions, no `init`;
  constants are allowed.
- `app.go` — the `App` type and its `Run` method. `Run` starts the registered
  jobs in parallel (`errgroup`) and returns once they finish, one fails, or the
  context is cancelled.
- `constructor.go` — `appParams`, the functional options, public `Build`, and
  the provider that bridges the logger to the observability provider.
- `wire.go` — the injector, built only under the `wireinject` tag.
- `wire_gen.go` — the generated injector.

As the graph grows, providers are conventionally grouped into `app_adapters.go`,
`app_ports.go`, `app_usecases.go` and `app_controllers.go`. Use those files when
they earn their place; a small application needs fewer.

## Rules

- **`Build` is the only public constructor.** It applies options, validates
  `appParams`, then calls the generated injector. Callers never touch the graph.
- **`wire.go` carries `//go:build wireinject`** and is never compiled into a
  real build. `wire_gen.go` is generated — regenerate with `task generate` and
  never edit it by hand.
- **Dependencies flow through `appParams`**, populated by `WithX` options.
  Nothing is read from `context.Context` values or package globals.
- **Observability is injected**, not global. Providers receive a `slog.Handler`
  (or typed log callbacks); `*slog.Logger` is disallowed.
- **Jobs run in parallel and stop together.** `App.Run` uses an `errgroup`: the
  first job to fail cancels the rest. A job must honour context cancellation to
  shut down. If an application ever needs ordered start-up or teardown, model it
  explicitly — the template does not impose a lifecycle.
- **No schemas here.** See `internal/AGENTS.md`.
