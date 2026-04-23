# Agent Notes

This repository is `github.com/mdhender/worgen`, a Go package for deterministic game-engine-friendly world generation.

## Project Guardrails

- Keep documentation sparse and usage-focused.
- Do not reproduce or explain source book tables, procedures, formulas, or generation rationale.
- The generator is based on Jon F. Zeigler's *Architect of Worlds* version 1.06; link users to the book website rather than restating source material.
- The local PDF under `project/` is ignored by Git and should not be committed.
- Traceability may use compact source IDs only, following `project/CONVENTIONS.md`.

## Development Workflow

- Inspect `project/PLAN.md` before starting milestone work.
- Preserve deterministic generation by using the existing `prng` package.
- Keep output structs exported and suitable for game engines.
- Prefer small, focused slices with tests.
- Run `gofmt` on changed Go files.
- Run `go test ./...` before committing.

## Repository Map

- Root package: public generation types and constructors.
- `prng/`: deterministic random source and dice helpers.
- `cmd/worgen/`: thin CLI adapter for JSON/text export.
- `docs/`: sparse usage, coverage, and limitation notes.
- `project/`: planning and repository conventions.
