# Known Limitations

`worgen` currently provides deterministic foundations, not a complete reproduction of every source branch.

- Several special-case branches intentionally return explicit unsupported-case errors instead of generating placeholder data.
- Table-backed data extraction is not implemented yet; current table support covers metadata and validation helpers only.
- Generated values favor stable, game-engine-friendly structs over presentation text.
- JSON output is usable today, but long-term schema compatibility should be treated as provisional until versioned fixtures expand.
- CLI input is flag-based only; file-based scenario input can be added later without changing the library constructors.

See `project/PLAN.md` for milestone-level status.
