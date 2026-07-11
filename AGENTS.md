# Global Project Rules

## OpenSpec Instructions

As an AI assistant, follow these rules working in this project.

Always open `@/openspec/AGENTS.md` when the request:

- Mentions planning or proposals (words like proposal, spec, change, plan)
- Introduces new capabilities, breaking changes, architecture shifts, or big performance/security work
- Sounds ambiguous and you need the authoritative spec before coding

Use `@/openspec/AGENTS.md` to learn:

- How to create and apply change proposals
- Spec format and conventions
- Project structure and guidelines

## Natural Language Constraints

Wherever you need to produce any natural text, e.g. comments, documentation, commit messages, **NEVER EVER** use any language except British English language. Exception: chat answers and internal artifacts (outside of repository) are allowed, but writing anything to the code, configs, comments, etc. **MUST** be in British English language.

## Architectural Invariants

- Every directory **SHOULD** contain an `AGENTS.md` file describing its purpose and specific rules.

## Project Structure

Each directory MAY be templated like `{resource_name}`. In that case, multiple variants are allowed, e.g. for `cmd/{cmd_name}` both directories `cmd/calendar` and `cmd/tasks` may exist together, and inner rules apply to both directories.

- `./cmd/{cmd_name}/` — all application binaries
  - `main.go` — application entry point
  - `{subcmd}/env.go` — defined environment variables for specific command
  - `{subcmd}/cmd.go` — sub-command implementation: action func
- `./contrib/{module_name}/` — self-sufficient modules that are worth of being extracted into separate repo, but not yet.
- `./internal/` — core repository logic.
  - `apps/{app_name}/` — application directory. Mostly each application is a DI constructor, to provide domain implementation.
    - `wire.go` — wire DI constructor. Uses DSL based on go. Must have `wireinject` build tag to verify that wire will never be compiled into binary.
    - `app.go` — `App` struct itself, and methods that can be called during runtime.
    - `app_adapters.go` — constructors for adapters
    - `app_usecases.go` — constructors for usecases
    - `app_controllers.go` — constructors for controllers
    - `app_constructor.go` — file that contains `New` constructor for `App`
    - `app_logs.go` — constructor for observability layer

### Directory organising anti-patterns

- **[STRICT] No `pkg` or `utils` directories:** Using `pkg` or `utils` as package names is strictly forbidden. These names are considered junkyard and lead to unorganised code.

## Testing Strategy for Paid APIs

This project uses **API request replay** pattern for integration tests to ensure they are:

- **Deterministic**: Always return the same response for the same input.
- **Offline-capable**: Do not require an internet connection or real API keys in CI/CD.
- **Cost-effective**: Avoid hitting paid API endpoints during routine development.

### BDD Testing Best Practices

1. **Strict Step Typing**: ALWAYS use `ctx.Given`, `ctx.When`, and `ctx.Then` for `godog` step registration. **NEVER** use `ctx.Step`.

### Checklist for Gherkin Features (Test-related)

- [ ] `go test` returns 0 failures, all tests pass
- [ ] BDD Semantics: Verified all `godog` steps use ONLY `ctx.Given`, `ctx.When`, or `ctx.Then`. NO `ctx.Step` usage allowed.

### Running Tests

By default, tests run in **ReplayOnly** mode using recorded cassettes in the `testdata/` directory.

```bash
go test ./...
```

### Recording/Updating Cassettes

To record new interactions or update expired ones, you **MUST** use the `vcr_record` build tag and provide a real API key:

```bash
go test -v -tags=vcr_record ./...
```

**Note**: The `vcr_record` tag is the ONLY place where `os.Getenv` is permitted in the test suite.

Each package's tests will require specific environment variables (e.g. `TEMPLATE_TEST_API_KEY`).

## Automated Code Formatting and Linting

AI agents **MUST** automatically run the formatting and optimization tools before submitting changes or running tests to fix line lengths and struct alignment issues:

1. **Auto-fix line lengths and general formatting (`golines`, `gofmt`, `gci`, `gofumpt`):**
   Run the following command to automatically format all files:

   ```bash
   golangci-lint run --fix
   ```

   *Note: This automatically invokes the configured `golines` formatter, adjusting long lines to 100 characters.*

2. **Auto-fix struct field alignment (`fieldalignment`):**
   Optimize and align all structs in the codebase by running:

   ```bash
   go run golang.org/x/tools/go/analysis/passes/fieldalignment/cmd/fieldalignment@latest -fix ./...
   ```

   *Note: Always run this command when writing, editing, or refactoring Go structs to minimise memory footprint and struct padding.*
