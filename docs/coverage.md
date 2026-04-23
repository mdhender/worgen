# Coverage

This matrix tracks implementation status at a maintainer level. It intentionally avoids restating source procedures or table contents.

| Area | Status | Notes |
| --- | --- | --- |
| Star maps and catalog inputs | Implemented foundation | Fixed inputs, coordinates, volumes, and deterministic synthetic entries. |
| Stellar systems | Implemented foundation | Components, broad stellar values, classifications, orbits, and fixed-input hooks. |
| Planetary systems | Implemented foundation | Disk values, planet placement, physical values, satellites, and special-feature preservation. |
| World surface conditions | Implemented foundation | Orbital, rotational, water, climate, geophysics, atmosphere, and biosphere outputs. |
| Special cases | Partial | Supported helpers and explicit unsupported-case errors for branches not modeled yet. |
| Tables and data pipeline | Partial | Metadata and validation foundation only; no source table extraction yet. |
| CLI and JSON export | Implemented foundation | Deterministic JSON/text export through `cmd/worgen`. |

## Traceability

Generated values may carry compact source IDs through `Trace` and `TraceEntry`. These IDs are for implementation traceability only and do not reproduce source material.
