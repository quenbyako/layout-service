# Internal Architecture Rules

## Schema and Specification Locations

- **[STRICT] No API specs or schemas in the project:** No JSON Schema (`.json`),
  OpenAPI (`.yaml`/`.json`), Protobuf (`.proto`) or CUE (`.cue`) files are
  allowed anywhere in the project, `internal/` included — except inside a
  `testdata/` directory. The one true exception is a `contrib/{module}/`: a
  would-be separate repository that owns its schemas and their tooling under its
  own rules (see `contrib/AGENTS.md`). There are no dedicated root schema
  directories.
