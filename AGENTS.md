# Repository Guide

This repository is a Golang service built on the `github.com/quenbyako/core`
runtime. It ships application, wired with compile-time dependency injection.
This file is the authoritative reference for how the repository is organised and
the rules that apply across it. Each subdirectory carries its own `AGENTS.md`
with rules scoped to that directory.

The template imposes a **composition style** (how binaries, applications and
dependencies are assembled), not a **domain architecture**. Any internal
architecture — layered, hexagonal, flat, event-driven — is compatible, provided
the invariants below hold.

## Documentation Language

Every piece of natural-language text written into the repository — comments,
documentation, commit messages, identifiers derived from words — uses **English
language**. Chat and artifacts outside the repository may use any language.
There is an additional linter that checks spelling and non-ASCII unicode
symbols. Do not try to bypass it.

## Repository layout

Directories named `{placeholder}` are templated: multiple concrete variants may
coexist, and the rules of the templated directory apply to each. For example,
both `cmd/calendar/` and `cmd/tasks/` may exist under the `cmd/{name}/` rules.

- `cmd/{name}/` — application binaries.
  - `main.go` — entry point; builds the `core` context and dispatches the root
    command. Kept minimal.
  - `{name}/{command}/env.go` — the configuration struct and its environment
    bindings.
  - `{name}/{command}/cmd.go` — the command action: translate config into options,
    build the application, run it.
- `contrib/{module}/` — self-contained modules that could become separate
  repositories but have not been extracted yet. Each has its own `go.mod`.
- `internal/` — repository-private code.
  - `apps/{name}/` — one application per directory. An application is a
    composition root: it wires collaborators together and exposes a `Build`
    constructor plus a runtime type. See `internal/apps/{name}/` for the
    reference.
- `docs/` — long-form documentation (`ARCHITECTURE.md`, and any addition).
- `.agents/rules/` — focused, machine-and-human rules keyed by editor triggers.
  These files are instructions for code reviewers, humans or agents doesn't
  matter, and it contains do's and don'ts, standards, patterns, architecture
  requirements and more. Rules are not deterministic, unlike pre-defined
  linters, they contain guidanes and best practices, that can't be expressed
  with linter logic.

## Architectural invariants

- **Every directory contains an `AGENTS.md`** describing its purpose and rules.
  As an agent, if you modifying any file in some directory, you STRICTLY MUST
  read `AGENTS.md` files in that directory and all parent directories. DO NOT
  READ ROOT `AGENTS.md`! It's already in your context at top message.
- **No `pkg` or `utils` directories or package names.** They accrete unrelated
  code; name packages after what they contain.
- **Dependencies are passed explicitly** through constructors or function
  arguments — never smuggled through `context.Context` values.
- **The project holds no schemas.** JSON Schema, OpenAPI, Protobuf and CUE files
  do not belong anywhere in the project. The sole exception is a
  `contrib/{module}/`, which is a would-be separate repository and carries its
  own tooling and rules (see `@contrib/AGENTS.md`). Test fixtures under
  `testdata/` are the only other carve-out.
- **Architecture is enforced by `.go-arch-lint.yml`.** Component boundaries and
  the vendors each component may import are declared there and checked by
  `go-arch-lint check`.

## Common files in each package

All packages have unified rules of file naming and organization.

The file split used by the example, smallest to largest application:

- `doc.go` — package documentation. Constants allowed, but no inits, no
  functions, only documentation
- `{package_name}.go` — entry file for package, when someone wants to see the
  code. Therefore, it MUST be organised as a highest quality and readable file,
  with all the important stuff on top.
- `observability.go` — hand written (or generated, then `observability_gen.go`)
  file that contains ONLY callbacks and utils for logging, gathering metrics and
  tracing for this package.
- `errors.go` — description of error variables, constructors for errors, error
  types, error handlers etc. Other files except `errors.go` **MUST NOT** contain
  error definitions.
- `wire.go` — the injector; built only under the `wireinject` tag. It MUST
  contain only one public provider: `Build(ctx, opts...)`. Nothing more
- `wire_gen.go` — the generated injector; never edited by hand.

For application package `internal/apps/{name}`, it conventionally adds
`adapters.go`, `app_ports.go`, `app_usecases.go` and `app_controllers.go`, one
provider group per file. This split is a convention, not an obligation.

Key points:

- `wire.go` carries `//go:build wireinject`, so it never reaches a real build.
  `wire_gen.go` carries `//go:build !wireinject` and the `//go:generate`
  directive that reproduces it. Regenerate with `task generate`.
- `Build(ctx, opts...)` is the only public entry point: it applies options,
  validates parameters, then calls the generated injector.
- Providers depend on the private `appParams` object, not on a long argument
  list. Options mutate `appParams`; providers read it.
- Marker types (`serversWireBind` and similar) order side-effecting providers in
  the graph without inventing artificial data dependencies.

## Observability

The runtime exposes an optional `core.Metrics` provider (logging, tracing,
metrics). It is injected explicitly via `WithObservability` and reaches
providers through `appParams` — there is no global logger, tracer or meter.
`*slog.Logger` is disallowed (see `.golangci.yaml`); pass a `slog.Handler` or
typed log callbacks instead.

The project uses OpenTelemetry SDK with some custom wrappers. That means, that:

1. For traces — Use common OTel traces SDK.
2. For metrics — Use also OTel metrics SDK, but you MUST expose metrics to
   prometheus endpoint
3. For logs — Use ONLY OTel logs SDK. You MUST NOT use any loggers, like
   `zerolog`, `logrus`, etc., in order to simplify observability system. Using
   `log/slog` **is allowed**, but it's higly recommended only for providing
   logger into external modules.

## Configuration

Each command owns a **per-command** configuration struct implementing
`core.ActionConfig` (`cmd/{name}/root/env.go`). Fields bind to environment
variables through struct tags and carry defaults. The struct exposes log level,
certificate paths, secret DSNs and the trace endpoint to the runtime.

## Testing

Standard `go test` runs unit tests. Two optional patterns are available for
applications that need them; neither is required by the template:

- **API replay (VCR/cassette).** Integration tests against paid or networked
  APIs can record interactions to `testdata/` and replay them, making tests
  deterministic and offline. Recording is gated behind a `vcr_record` build tag,
  the only place `os.Getenv` is permitted in tests.
- **BDD with `godog`.** When Gherkin features are used, steps are registered
  through `ctx.Given`, `ctx.When` and `ctx.Then`.

## Formatting, Linting, Testing, Building, and everything else

- Separate commands are allowed
- **NEVER EVER** RUN COMPLEX PIPELINES WITHOUT TASKFILE! Taskfile is a central
  place where all complex scripts, workflows, and other actions are defined.
- If you don't have some tool or script for your needs:
  1. Analyze what do you need
  2. Edit Taskfile and add new action
  3. YOU MUST ASK PROACTIVELY USER TO APPROVE YOUR CHANGES! Do not run task,
     just after you edit Taskfiles!
  4. You **MUST** follow this rule: Lack of task in Taskfile is *not* a bad
     thing. Worse thing is when you run multiple commands and not document it.
