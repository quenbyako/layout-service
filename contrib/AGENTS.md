# Contrib Modules

`contrib/{module}/` holds self-contained modules that are worth extracting into
their own repository one day but have not been extracted yet. Each module is an
independent Go module with its own `go.mod`.

## Rules

- **Self-sufficient.** A contrib module must not import the repository's
  `internal/` packages. Its dependencies point outward or to the standard
  library, so it can be lifted out unchanged.
- **Own module boundary.** Each `contrib/{module}/` has its own `go.mod` and is
  versioned as if it were already a separate project.
- **Own architecture rules.** `.go-arch-lint.yml` excludes `contrib/` from the
  repository component graph; a module that needs architectural enforcement
  ships its own `.go-arch-lint.yml`.
- **Schemas — and only here.** The main project holds no schema or specification
  files at all (see `AGENTS.md`). A contrib module is the one exception: because
  it is a would-be separate repository, it may contain the Protobuf, JSON
  Schema, OpenAPI or CUE files it needs, and it owns their tooling — its own
  `buf.yaml`, its own code generation and its own lint step — self-contained
  inside the module. The repository root carries no schema tooling; nothing
  about these schemas is wired into the root `Taskfile.yml`, `buf` config or
  `task lint`.

`contrib/bettersuites/` is the shipped example: a small, dependency-light test
suite helper usable on its own.
