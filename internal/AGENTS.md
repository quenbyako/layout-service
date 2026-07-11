# Internal Architecture Rules

## Schema and Specification Locations

- **[STRICT] No API specs or schemas in internal:** No JSON Schema (`.json`), OpenAPI (`.yaml`/`.yml`/`.json`), Protobuf (`.proto`), or CUE (`.cue`) files are allowed inside the `internal/` directory, except when placed inside a `testdata/` directory. All schema/specification files must reside in dedicated root directories (e.g. `api/`, `openapi/`, `proto/`) or in `contrib/`.
