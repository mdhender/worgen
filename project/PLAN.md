# worgen Go Package Plan

Goal: translate Jon F. Zeigler's *Architect of Worlds* procedures into a reusable Go package suitable for game engines, simulations, generators, and authoring tools.

This plan tracks four parallel streams:

- Code: typed Go APIs, deterministic generation, domain models, and package structure.
- Tests: unit tests, golden tests, invariant/property tests, and worked-example checks.
- Tables: machine-readable versions of book tables and coefficients.
- Tooling: CLIs and developer tools for generating, validating, and exporting worlds.

## Guiding Principles

- Preserve procedure traceability back to the book by chapter, step, table, and formula.
- Keep generation deterministic by accepting an explicit random source or seed.
- Separate scientific/domain models from presentation, storage, game-engine adapters, and CLI concerns.
- Prefer typed values and documented units over raw floats where practical.
- Support both rolled/random generation and caller-selected/fixed inputs.
- Treat the package as a library first; tools should be thin wrappers around public APIs.

## Proposed Package Shape

Initial module name: `github.com/mdhender/worgen`.

Suggested directories:

- `worgen`: public package for core types and high-level generation workflows.
- `internal/units`: unit helpers, conversions, and common constants.
- `internal/rand`: deterministic roller utilities for `d6`, `d100`, percentile dice, and expected-value variation.
- `tables`: embedded/generated machine-readable tables from the book.
- `cmd/worgen`: CLI for generating systems/worlds from seeds or input files.
- `cmd/worgencheck`: CLI for validating tables, formulas, and examples.
- `testdata/golden`: golden outputs for worked examples and seeded generation.
- `docs`: design notes, source traceability, and implementation decisions.

## Milestone 0: Project Bootstrap [DONE]

Status: complete

Deliverables:

- Initialize Go module.
- Add package skeleton.
- Add CI-friendly `go test ./...`.
- Add lint/format expectations.
- Add `README.md` with scope, non-goals, and a minimal example.
- Add source-traceability conventions for citing book page/step/table IDs in comments and generated data.

Acceptance:

- `go test ./...` passes.
- A minimal package import compiles.
- The README explains deterministic generation and current coverage.

Completed:

- Go module initialized as `github.com/mdhender/worgen`.
- Package skeleton added with deterministic generator entry point.
- `go test ./...` passes.
- Formatting and test expectations are documented in `project/CONVENTIONS.md`.
- README defines scope, non-goals, and a minimal usage example.
- Source-traceability convention is documented in `project/CONVENTIONS.md`.

## Milestone 1: Foundations [DONE]

Status: complete

Scope:

- Mathematical helpers.
- Random number generation.
- Units and constants.
- Common result tracing.

Deliverables:

- Dice roller APIs for `d6`, `2d6`, `3d6`, `d100`, and `d%`.
- Expected-value variation helpers for 5% and 10% ranges.
- Common units for solar mass, luminosity, radius, AU, Earth mass/radius, kelvin, atmosphere, and years.
- `Trace` or `Derivation` model that can record step/table/formula provenance.

Tests:

- Deterministic seeded roller tests.
- Range tests for variation helpers.
- Unit conversion tests.

Acceptance:

- All random generation can be reproduced from a seed.
- Foundation APIs are independent of any specific star or planet procedure.

Completed:

- `prng` provides deterministic PCG-backed random generation, split streams, and binary state save/restore.
- Dice helpers cover `d6`, `2d6`, `3d6`, `d100`, and percentile rolls.
- Expected-value variation helpers cover 5% and 10% ranges.
- Common unit types and constants are available in the root package.
- `Trace` and `TraceEntry` record compact source provenance.
- Foundation tests cover deterministic streams, state restoration, dice ranges, variation ranges, and unit conversions.

## Milestone 2: Star Maps And Catalog Inputs [DONE]

Status: complete

Book coverage:

- The Science of Star Maps.
- Building Star Catalogs and Maps.
- Working with Astronomical Data.

Deliverables:

- Types for position, velocity if needed, distance, coordinates, and named catalog identifiers.
- APIs for synthetic local stellar populations.
- Optional import models for real catalog data.
- Map volume selection primitives.

Tests:

- Coordinate conversion tests.
- Density/range sanity checks.
- Golden tests for small seeded map volumes.

Acceptance:

- A caller can create a deterministic synthetic stellar neighborhood.
- A caller can provide known stars as fixed inputs.

Completed:

- Added `LightYear`, Cartesian and equatorial coordinate types, and coordinate conversion helpers.
- Added catalog identifiers, fixed catalog star inputs, and spherical map volume primitives.
- Added deterministic synthetic star-map population support with caller-specified count or density.
- Added tests for coordinate conversion, volume containment, density count, fixed inputs, and a seeded golden map.

Deferred:

- Rich file import adapters and later stellar-system generation remain out of scope for this milestone.

## Milestone 3: Stellar Systems [DONE]

Status: complete

Book coverage:

- Step One: Primary Star Mass.
- Step Two: Stellar Multiplicity.
- Step Three: Arrange Components.
- Step Four: Star System Age.
- Step Five: Star System Metallicity.
- Step Six: Stellar Evolution.
- Step Seven: Stellar Classification.
- Step Eight: Stellar Orbital Parameters.

Deliverables:

- `Star`, `StarSystem`, `StellarComponent`, and orbital relationship types.
- Main-sequence and evolved-star parameter calculations.
- Multiplicity and component arrangement generation.
- Stellar classification output.

Tests:

- Unit tests for each formula/table.
- Invariant tests for physical ranges.
- Seeded golden star-system tests.

Acceptance:

- A caller can generate or specify a stellar system through Step Eight.
- Each generated value can be traced to source step/table/formula metadata.

Completed:

- Added exported `Star`, `StarSystem`, `StellarComponent`, classification, evolution-stage, and orbit types.
- Added `StarSystemInput` and `StellarComponentInput` so callers can provide fixed components, age, metallicity, and orbits.
- Added deterministic fallback generation for component count, masses, age, metallicity, derived stellar values, classification, and companion orbits.
- Added trace entries using compact step IDs only.
- Added unit, invariant, fixed-input, and seeded golden tests for stellar-system foundations.

Deferred:

- Table-generated coefficients and richer evolved-star branches can replace the current compact heuristics without changing the exported result shape.

## Milestone 4: Planetary Systems [DONE]

Status: complete

Book coverage:

- Step Nine: Protoplanetary Disk.
- Step Ten: Disk Instability.
- Step Eleven: Core Accretion.
- Step Twelve: Oligarchic Collision.
- Step Thirteen: Planetary Orbital Radii.
- Step Fourteen: Planetary Mass.
- Step Fifteen: Orbital Eccentricity.
- Step Sixteen: Physical Parameters.
- Step Seventeen: Natural Satellites.

Deliverables:

- `PlanetarySystem`, `Orbit`, `Planet`, `Satellite`, and disk model types.
- Generation workflows for disk, planet formation, orbital spacing, mass, eccentricity, radius, density, and satellites.
- Hooks for callers to override or pin generated values.

Tests:

- Per-step formula and table tests.
- Orbital ordering and spacing invariants.
- Golden tests for seeded planetary systems.

Acceptance:

- A caller can generate planets and satellites around supported stellar systems.
- Generated systems are stable, ordered, and reproducible.

Completed:

- Added exported `PlanetarySystem`, `ProtoplanetaryDisk`, `Orbit`, `Planet`, `Satellite`, and input types.
- Added deterministic fallback generation for disk values, orbital radii, masses, eccentricities, physical parameters, and natural satellites.
- Added hooks for callers to pin disk, planet, orbit, physical, and satellite values.
- Added compact trace entries for the Milestone 4 planetary stages.
- Added fixed-input, invariant, helper, and seeded golden tests for planetary-system foundations.

Deferred:

- Detailed table-backed formation branches and surface-condition outputs remain out of scope for this milestone.

## Milestone 5: World Surface Conditions [DONE]

Status: complete

Book coverage:

- Step Eighteen: Orbital Period.
- Step Nineteen: Rotation Period.
- Step Twenty: Obliquity.
- Step Twenty-One: Local Calendar.
- Step Twenty-Two: Blackbody Temperature.
- Step Twenty-Three: Water.
- Step Twenty-Four: Geophysics.
- Step Twenty-Five: Magnetic Field.
- Step Twenty-Six: Early Atmosphere.
- Step Twenty-Seven: Albedo.
- Step Twenty-Eight: Carbon Dioxide.
- Step Twenty-Nine: Presence of Life.
- Step Thirty: Average Surface Temperature.
- Step Thirty-One: Finalize Atmosphere.

Deliverables:

- `World`, `Atmosphere`, `Hydrosphere`, `Climate`, `Geophysics`, and `Biosphere` types.
- Surface-condition generation workflow.
- Habitability and descriptive classification helpers.

Tests:

- Per-step formula and table tests.
- Range/invariant tests for atmosphere, temperature, water, and life outcomes.
- Worked-example comparisons where available.

Acceptance:

- A caller can generate complete surface conditions for terrestrial worlds.
- Output includes game-engine-friendly classifications and raw physical values.

Completed:

- Added exported `World`, `Hydrosphere`, `Climate`, `Geophysics`, `Biosphere`, and fixed-input types.
- Added deterministic fallback generation for orbital period, rotation, obliquity, local calendar, blackbody temperature, water, geophysics, magnetic field, early/final atmosphere, albedo, carbon dioxide, life, and average temperature.
- Reused the existing `Atmosphere` unit type for atmospheric pressure.
- Added compact trace entries for the Milestone 5 world-surface stages.
- Added helper, fixed-input, invariant, and seeded golden tests for surface-condition foundations.

Deferred:

- Detailed atmospheric composition, calendars beyond raw periods, and special-case climate tuning remain out of scope for this milestone.

## Milestone 6: Special Cases [DONE]

Status: complete

Book coverage:

- Unusual Stars.
- Planetary Systems for Non-Main Sequence Stars.
- Planetary Systems for Multiple Stars.
- Special Features for Planetary Systems.
- Unusual Worlds.
- Alien Skies.
- Unlikely Worlds.
- Fine-Tuning World Climate.

Deliverables:

- Brown dwarfs, giant stars, white dwarfs, neutron stars, black holes, flare stars, and massive stars where feasible.
- Multiple heat-source support.
- Asteroid, comet, Kuiper belt, Oort cloud, rogue planet, and Trojan support.
- Alien-sky apparent size, brightness, and sky-color helpers.
- Climate fine-tuning helpers.

Tests:

- Regression tests for special-case branches.
- Invariant tests for unsupported or extreme inputs.

Acceptance:

- Unsupported cases fail explicitly.
- Supported special cases are documented and tested.

Completed:

- Added exported heat-source, insolation, and sky-object types for special-case support.
- Added helpers for combining multiple heat sources and deriving apparent sky values.
- Added optional world heat-source inputs and output fields so callers can model compact multiple-star irradiation without changing the default single-primary path.
- Added explicit unsupported-input errors for empty, dark, and invalid-distance heat-source cases.
- Added regression tests for combined irradiation, alien-sky apparent values, unsupported inputs, and a two-source world.
- Added exported special-feature types for asteroid belts, cometary clouds, Kuiper belts, Oort clouds, and Trojan groups.
- Added special-feature validation helpers and copied validated features through planetary-system outputs.
- Added explicit unsupported boundaries for rogue planets, brown dwarfs, neutron stars, black holes, flare stars, massive stars, and unknown unusual-star branches.
- Added regression tests for minor-body features, Trojan requirements, rogue/invalid feature errors, unusual-star support boundaries, and planetary-system feature preservation.

Deferred:

- Brown dwarfs, compact remnants, rogue-planet world generation, detailed unusual-world branches, and climate fine-tuning remain explicit unsupported cases rather than generated branches.

## Milestone 7 Phase 1: Tables And Data Pipeline [DONE]

Status: complete

Deliverables:

- Inventory of all tables, charts, coefficients, and decision tables in the PDF.
- Machine-readable source files, likely YAML, JSON, CSV, or Go generated data.
- Validation tool that checks table ranges, sort order, gaps, overlaps, and units.
- Generated Go table accessors.

Tests:

- Table parser tests.
- Validation tests for gaps and overlaps.
- Snapshot tests for generated Go data.

Acceptance:

- Every implemented table has an ID, source page, source step, units, and validation rules.
- Generated code is reproducible.

Completed:

- Added exported table metadata, column, range, and validation-rule structures.
- Added validation helpers for compact IDs, source metadata, units, duplicate columns, range gaps, and range overlaps.
- Added synthetic table fixtures and tests without extracting source table contents.

Deferred:

- PDF table inventory, machine-readable source files, parser tooling, and generated Go accessors remain out of scope for this first slice.

## Milestone 7 Phase 2: Table Inventory And Generated Accessors [TODO]

Status: not started

Deliverables:

- Choose the machine-readable source format for table metadata and data.
- Add a metadata-only table inventory before extracting any source table contents.
- Add `cmd/worgencheck` for validating table metadata, ranges, gaps, overlaps, units, and compact source IDs.
- Add generated Go accessors from synthetic or metadata-only fixtures first.
- Add reproducibility checks for generated files.

Tests:

- Parser tests using synthetic fixtures.
- Validator tests for malformed metadata, gaps, overlaps, duplicate IDs, and invalid units.
- Snapshot tests for generated Go accessors from synthetic fixtures.

Acceptance:

- The table pipeline can validate and regenerate checked-in Go files deterministically.
- Source metadata can be tracked without reproducing table contents or procedure text in docs or comments.
- Real table data extraction remains reviewable as small follow-on slices.

Deferred:

- Full source table inventory and real table-backed replacement of heuristic generation remain later Phase 2 slices.
- Detailed table-pipeline design may move to `project/TABLE_PIPELINE.md` once implementation begins.

## Milestone 8: Tooling And Game-Engine Integration [DONE]

Status: complete

Deliverables:

- `worgen` CLI for generating star maps, systems, planets, and worlds.
- JSON export for game engines.
- Optional compact binary export if needed later.
- Optional adapters/examples for common engine workflows.
- Human-readable report output for writers and referees.

Tests:

- CLI smoke tests.
- Golden JSON output tests.
- Backward compatibility tests for exported schemas once stabilized.

Acceptance:

- A game engine can call the Go package directly or consume generated JSON.
- Seeded CLI output is stable across releases unless intentionally versioned.

Completed:

- Added `cmd/worgen` for deterministic star-map, star-system, planetary-system, world, and full exports.
- Added stable JSON export envelopes with schema ID, kind, seeds, and generated data.
- Added sparse text report output for quick human inspection.
- Added CLI tests for deterministic JSON, world export behavior, text smoke output, and invalid option handling.

Deferred:

- Compact binary export and engine-specific adapters remain optional future work.
- Backward-compatibility schema fixtures can be expanded once the exported JSON schema stabilizes.

## Milestone 9: Documentation And Examples [DONE]

Status: complete

Deliverables:

- API documentation.
- End-to-end examples:
  - Generate a local star map.
  - Generate one star system.
  - Generate one habitable world.
  - Generate JSON for game import.
- Implementation coverage matrix by book section.
- Known limitations document.

Acceptance:

- New users can generate useful output in under 10 lines of Go.
- Maintainers can see which book procedures are implemented, partial, or not started.

Completed:

- Added package-level API documentation.
- Added compile-tested Go examples for star maps, star systems, worlds, and JSON export.
- Added sparse API notes, implementation coverage, and known limitations documents.
- Updated README usage and CLI pointers while preserving the source website/version note.

## Test Strategy

Use several complementary test layers:

- Unit tests: formulas, conversions, and table lookups.
- Golden tests: seeded generation and worked examples.
- Invariant tests: physical constraints such as positive mass, ordered orbits, and valid probability ranges.
- Fuzz/property tests: random valid inputs should not panic and should produce bounded outputs.
- CLI tests: generated output is valid, deterministic, and schema-compatible.

## Table Translation Checklist

For every table or chart translated from the book:

- Assign a stable ID, such as `stellar.primary_mass`.
- Record source page, section, step, and original table name.
- Record units for each input and output column.
- Capture closed/open interval semantics.
- Add validation for gaps, overlaps, and monotonicity where relevant.
- Add tests for boundary values.
- Add at least one traceable example.

## Public API Draft

Early API sketch:

```go
package worgen

type Options struct {
    Seed1 uint64
    Seed2 uint64
}

type Generator struct {
    // Holds deterministic random source and generation settings.
}

func NewGenerator(opts Options) *Generator

func (g *Generator) StarSystem(input StarSystemInput) (*StarSystem, error)
func (g *Generator) PlanetarySystem(input PlanetarySystemInput) (*PlanetarySystem, error)
func (g *Generator) World(input WorldInput) (*World, error)
```

Design note: keep inputs explicit and composable so engines can pin known values, run partial generation, or substitute their own content.

## Post-Bootstrap Roadmap

The initial Milestones 0-9 establish a deterministic library, CLI, JSON export path, sparse docs, and table-validation foundation. Next work should focus on replacing foundations and heuristics with reproducible data-backed generation while keeping documentation usage-focused.

Immediate repository steps:

1. Push the repository to GitHub.
2. Add a baseline tag, such as `v0.1.0` or `milestone-0-9-foundation`.
3. Add GitHub CI for `gofmt` and `go test ./...`.
4. Open issues for deferred work rather than expanding milestones inline.

Recommended next implementation slices:

1. Start Milestone 7 Phase 2 with metadata-only table inventory and validator tooling.
2. Add CLI JSON golden fixtures for schema compatibility.
3. Add file-based CLI scenario input for pinned star, planet, and world values.
4. Replace compact heuristic branches with table-backed data only after the validation/generation path is reproducible.

Boundaries:

- Continue avoiding reproduced source table contents or procedure explanations in docs and comments.
- Keep unsupported special cases explicit until their data-backed branches are ready.
- Prefer small PR-sized slices with tests and deterministic outputs.

## Open Decisions

- Choose whether table source of truth should be YAML, JSON, CSV, or generated Go.
- Decide how much provenance is exposed in public output versus internal traces.
- Decide the first stable JSON schema compatibility policy and versioning cadence.
- Decide whether to split detailed table-pipeline design into `project/TABLE_PIPELINE.md` after Phase 2 starts.
