---
trigger: glob
globs: Taskfile*.yml
---

# Taskfile authoring rules

## 1. Prefer Task's native features over inline shell

When a task's behaviour can be expressed with a built-in Task key, use the key
instead of hand-written shell. Fewer scripts means fewer places for subtle bugs
to hide.

Reach for these before writing shell:

- `status:` — skip a task when a condition already holds (returns "up to date").
- `preconditions:` — abort with a message when a requirement is not met.
- `sources:` / `generates:` — skip when outputs are newer than inputs.
- `deps:` — run prerequisite tasks (in parallel) before this one.
- `requires:` — fail early when a required variable is unset.
- `platforms:` — restrict a task to specific operating systems.

## 2. A linter/checker step must gate the build honestly

The `cmds` of a lint or check task MUST be the bare tool invocation, so the
tool's own non-zero exit code fails the task (and therefore `task validate`).

**NEVER** wrap a checker in `command -v tool && tool … || echo "…"`. The
`A && B || echo` pattern runs the `echo` on ANY non-zero exit of `B` — including
when the tool ran fine and *found real violations*. The step then exits `0` and
the failing gate is silently swallowed.

## 3. "Skip when a tool is absent" is a `status:`, not a script

To make an optional linter skip cleanly when its tool is not installed, and run
(and fail on violations) when it is, use `status:`:

```yaml
lint:md:
  desc: "Lint Markdown (markdownlint); skipped when the tool is absent"
  status:
    - "! command -v markdownlint >/dev/null 2>&1"
  cmds:
    - markdownlint "**/*.md"
```

- Tool absent → `command -v` fails → `!` yields `0` → status satisfied → the
  task is reported up-to-date and skipped.
- Tool present → status command exits non-zero → the task runs, and the linter's
  own exit code gates the build.
