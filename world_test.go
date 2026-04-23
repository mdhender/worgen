// Copyright (c) 2026 Michael D Henderson. All rights reserved.

package worgen

import (
	"reflect"
	"testing"

	"github.com/mdhender/worgen/prng"
)

func TestWorldHelpers(t *testing.T) {
	near(t, float64(blackbodyTemperature(1, 1, 0)), 278.5, 1e-12)
	near(t, escapeVelocityEarthScale(Planet{Mass: 1, Radius: 1}), 1, 1e-12)
	if hydrosphereState(0.9) != "ocean" {
		t.Fatalf("hydrosphereState(0.9) = %q, want ocean", hydrosphereState(0.9))
	}
}

func TestNewWorldKeepsFixedInputs(t *testing.T) {
	planet := Planet{
		ID:      "Fixed",
		Name:    "Fixed World",
		Kind:    PlanetKindRocky,
		Orbit:   Orbit{SemiMajorAxis: 1.2, Period: 1.3},
		Mass:    1.4,
		Radius:  1.1,
		Density: 5,
		Gravity: 1.15,
	}
	input := WorldInput{
		Planet:         planet,
		Primary:        BuildStar(1, DefaultStellarAgeYears),
		OrbitalPeriod:  2,
		HasOrbital:     true,
		RotationPeriod: 30,
		HasRotation:    true,
		Obliquity:      12,
		HasObliquity:   true,
		Atmosphere:     1.2,
		HasAtmosphere:  true,
		Hydrosphere: HydrosphereInput{
			Coverage:    0.55,
			HasCoverage: true,
			State:       "wet",
			HasState:    true,
		},
		Climate: ClimateInput{
			BlackbodyTemperature: 260,
			HasBlackbody:         true,
			AverageTemperature:   289,
			HasAverage:           true,
			Albedo:               0.31,
			HasAlbedo:            true,
			CarbonDioxide:        0.01,
			HasCarbonDioxide:     true,
			Class:                "temperate",
			HasClass:             true,
		},
		Geophysics: GeophysicsInput{
			Activity:       "active",
			HasActivity:    true,
			Volcanism:      "moderate",
			HasVolcanism:   true,
			Tectonics:      "active",
			HasTectonics:   true,
			MagneticField:  0.8,
			HasMagnetic:    true,
			EscapeVelocity: 1.1,
			HasEscape:      true,
		},
		Biosphere: BiosphereInput{
			Present:           true,
			HasPresent:        true,
			Complexity:        "complex",
			HasComplexity:     true,
			Habitability:      "garden",
			HasHabitability:   true,
			HabitabilityScore: 0.9,
			HasScore:          true,
		},
	}

	got := NewWorld(input, prng.NewFromSeed(1, 2))

	if got.ID != "Fixed" || got.Name != "Fixed World" {
		t.Fatalf("identity changed: %+v", got)
	}
	if got.OrbitalPeriod != 2 || got.RotationPeriod != 30 || got.Obliquity != 12 {
		t.Fatalf("fixed periods changed: %+v", got)
	}
	if got.Atmosphere != 1.2 || got.Hydrosphere.Coverage != 0.55 || got.Climate.AverageTemperature != 289 {
		t.Fatalf("fixed surface values changed: %+v", got)
	}
	if got.Geophysics.Activity != "active" || !got.Biosphere.Present || got.Biosphere.Complexity != "complex" {
		t.Fatalf("fixed classifications changed: %+v", got)
	}
}

func TestNewWorldDeterministicGolden(t *testing.T) {
	starSystem := NewStarSystem(StarSystemInput{
		Components: []StellarComponentInput{{ID: "A", Mass: 1, HasMass: true}},
		Age:        DefaultStellarAgeYears,
		HasAge:     true,
	}, nil)
	planetary := NewPlanetarySystem(PlanetarySystemInput{
		StarSystem:  starSystem,
		PlanetCount: 1,
		Planets: []PlanetInput{{
			ID:      "P1",
			Kind:    PlanetKindRocky,
			HasKind: true,
			Orbit: OrbitInput{
				SemiMajorAxis: 1,
				HasSemiMajor:  true,
			},
			Mass:       1,
			HasMass:    true,
			Radius:     1,
			HasRadius:  true,
			Density:    EarthMeanDensityGramsPerCubicCentimeter,
			HasDensity: true,
		}},
	}, prng.NewFromSeed(3, 5))

	left := NewWorld(WorldInput{PlanetarySystem: planetary}, prng.NewFromSeed(505, 606))
	right := NewWorld(WorldInput{PlanetarySystem: planetary}, prng.NewFromSeed(505, 606))

	if !reflect.DeepEqual(left, right) {
		t.Fatalf("worlds diverged:\nleft=%+v\nright=%+v", left, right)
	}

	near(t, float64(left.OrbitalPeriod), 1, 1e-12)
	near(t, float64(left.RotationPeriod), 71.92185631641367, 1e-12)
	near(t, left.Obliquity, 13.096772178433524, 1e-15)
	near(t, left.Hydrosphere.Coverage, 0.3978491254764475, 1e-15)
	near(t, left.Climate.Albedo, 0.35249846681896363, 1e-15)
	near(t, float64(left.Climate.BlackbodyTemperature), 249.8247145072641, 1e-12)
	near(t, float64(left.Atmosphere), 0.3144902208379267, 1e-15)
	near(t, float64(left.Climate.AverageTemperature), 253.13313502221274, 1e-12)
	if left.Climate.Class != "cold" {
		t.Fatalf("left.Climate.Class = %q, want cold", left.Climate.Class)
	}
	if left.Biosphere.Habitability != "marginal" || left.Biosphere.Present {
		t.Fatalf("unexpected biosphere: %+v", left.Biosphere)
	}
}

func TestNewWorldInvariants(t *testing.T) {
	planetary := NewPlanetarySystem(PlanetarySystemInput{
		StarSystem:  NewStarSystem(StarSystemInput{ComponentCount: 1}, prng.NewFromSeed(8, 13)),
		PlanetCount: 4,
	}, prng.NewFromSeed(21, 34))

	for i, planet := range planetary.Planets {
		world := NewWorld(WorldInput{PlanetarySystem: planetary, Planet: planet}, prng.NewFromSeed(uint64(i+1), uint64(i+2)))
		if world.RotationPeriod <= 0 {
			t.Fatalf("world %d rotation = %g, want positive", i, world.RotationPeriod)
		}
		if world.Obliquity < 0 || world.Obliquity > 45 {
			t.Fatalf("world %d obliquity = %g, want range [0,45]", i, world.Obliquity)
		}
		if world.Hydrosphere.Coverage < 0 || world.Hydrosphere.Coverage > 1 {
			t.Fatalf("world %d water = %g, want range [0,1]", i, world.Hydrosphere.Coverage)
		}
		if world.Climate.Albedo < 0 || world.Climate.Albedo > 0.95 {
			t.Fatalf("world %d albedo = %g, want range [0,0.95]", i, world.Climate.Albedo)
		}
		if world.Climate.BlackbodyTemperature <= 0 || world.Climate.AverageTemperature <= 0 {
			t.Fatalf("world %d temperatures invalid: %+v", i, world.Climate)
		}
		if world.Atmosphere < 0 {
			t.Fatalf("world %d atmosphere = %g, want non-negative", i, world.Atmosphere)
		}
		if world.Biosphere.HabitabilityScore < 0 || world.Biosphere.HabitabilityScore > 1 {
			t.Fatalf("world %d habitability score = %g, want range [0,1]", i, world.Biosphere.HabitabilityScore)
		}
	}
}
