# API Notes

`worgen` is a library first. The CLI in `cmd/worgen` is a thin adapter around the exported Go APIs.

## Determinism

Use `prng.NewFromSeed(seed1, seed2)` when calling focused constructors:

```go
random := prng.NewFromSeed(1, 2)
system := worgen.NewStarSystem(worgen.StarSystemInput{ComponentCount: 1}, random)
```

Use `random.Split()` to keep adjacent generation stages reproducible while avoiding shared-stream coupling:

```go
random := prng.NewFromSeed(1, 2)
stars := worgen.NewStarSystem(worgen.StarSystemInput{ComponentCount: 1}, random.Split())
planets := worgen.NewPlanetarySystem(worgen.PlanetarySystemInput{StarSystem: stars}, random.Split())
```

## Primary Constructors

- `NewStarMap` builds fixed and synthetic catalog entries.
- `NewStarSystem` builds stellar components and stellar-system values.
- `NewPlanetarySystem` builds disk, planet, orbit, satellite, and special-feature values.
- `NewWorld` builds surface-condition values for a selected planet.

## Fixed Inputs

Input structs include `Has...` fields where a zero value is otherwise meaningful. Set both the value and the matching `Has...` field when pinning caller-owned data.

```go
world := worgen.NewWorld(worgen.WorldInput{
	Atmosphere:    1.0,
	HasAtmosphere: true,
}, random)
```

## JSON Export

Game engines can marshal exported result structs directly:

```go
data, err := json.MarshalIndent(world, "", "  ")
```

For command-line export, use:

```sh
go run ./cmd/worgen -kind full -seed1 1 -seed2 2 -pretty
```
