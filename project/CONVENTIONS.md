# Project Conventions

This file records repository conventions only. It must not explain book procedures, tables, formulas, or generation knob meanings.

## Formatting

- Run `gofmt` on changed Go files.
- Run `go test ./...` before committing.
- Keep public comments concise and usage-oriented.

## Traceability

Implementation code and generated data may cite source locations with compact IDs only.

Use this format:

```text
AOW page=<page> section=<short-id> step=<step-id> table=<table-id> formula=<formula-id>
```

Omit fields that do not apply.

Examples:

```text
AOW page=31 step=stellar.primary-mass
AOW page=56 step=planetary.disk table=planetary.disk.mass
```

Traceability notes identify where an implementation came from. They must not restate book text, reproduce tables, or explain the source material.

