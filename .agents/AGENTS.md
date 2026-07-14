# Agent Rules

This directory holds focused rules for AI coding assistants, in an
editor-agnostic format compatible with Cursor, Windsurf and similar tools.

## Layout

- `rules/{topic}.md` — one rule per file. Each begins with a front-matter block
  declaring how the rule is activated:
  - `trigger: model_decision` with a `description:` — the assistant loads the
    rule when the description matches the task.
  - `trigger: glob` with `globs:` — the rule loads when a matching file is
    edited.

## Relationship to `AGENTS.md`

`AGENTS.md` files are the authoritative, always-in-context rules for humans and
agents alike. The files here are narrower, tool-loaded elaborations of specific
topics (Go style, adapter structure, tracing, panic policy, interface checks).
When the two overlap, `AGENTS.md` wins.

These files use a tool-specific front-matter format and are excluded from
Markdown linting for that reason (see `.markdownlintignore`).
