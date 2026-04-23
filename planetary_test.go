// Copyright (c) 2026 Michael D Henderson. All rights reserved.

package worgen

import (
	"reflect"
	"testing"

	"github.com/mdhender/worgen/prng"
)

func TestRadiusAndGravityHelpers(t *testing.T) {
	near(t, float64(radiusFromMassAndDensity(1, EarthMeanDensityGramsPerCubicCentimeter)), 1, 1e-12)
	near(t, surfaceGravity(1, 1), 1, 1e-12)
	near(t, float64(orbitalPeriod(1, 1)), 1, 1e-12)
}

func TestNewPlanetarySystemKeepsFixedInputs(t *testing.T) {
	starSystem := NewStarSystem(StarSystemInput{
		Components: []StellarComponentInput{{ID: "Sol", Mass: 1, HasMass: true}},
		Age:        DefaultStellarAgeYears,
		HasAge:     true,
	}, nil)
	input := PlanetarySystemInput{
		StarSystem: starSystem,
		PrimaryID:  "Sol",
		Disk: ProtoplanetaryDiskInput{
			InnerLimit:    0.2,
			HasInnerLimit: true,
			OuterLimit:    20,
			HasOuterLimit: true,
			SnowLine:      3,
			HasSnowLine:   true,
			Mass:          50,
			HasMass:       true,
		},
		Planets: []PlanetInput{
			{
				ID:      "Fixed",
				Name:    "Fixed Planet",
				Kind:    PlanetKindRocky,
				HasKind: true,
				Orbit: OrbitInput{
					SemiMajorAxis:   1.25,
					HasSemiMajor:    true,
					Eccentricity:    0.05,
					HasEccentricity: true,
					Period:          1.4,
					HasPeriod:       true,
				},
				Mass:       2,
				HasMass:    true,
				Radius:     1.2,
				HasRadius:  true,
				Density:    5.1,
				HasDensity: true,
				Satellites: []SatelliteInput{{
					ID:   "Fixed-a",
					Name: "Fixed Moon",
					Orbit: OrbitInput{
						SemiMajorAxis: 0.002,
						HasSemiMajor:  true,
					},
					Mass:    0.01,
					HasMass: true,
				}},
			},
		},
	}

	got := NewPlanetarySystem(input, prng.NewFromSeed(1, 2))

	if got.PrimaryID != "Sol" {
		t.Fatalf("got.PrimaryID = %q, want Sol", got.PrimaryID)
	}
	if got.Disk.InnerLimit != 0.2 || got.Disk.OuterLimit != 20 || got.Disk.SnowLine != 3 || got.Disk.Mass != 50 {
		t.Fatalf("fixed disk not preserved: %+v", got.Disk)
	}
	if len(got.Planets) != 1 {
		t.Fatalf("len(got.Planets) = %d, want 1", len(got.Planets))
	}
	planet := got.Planets[0]
	if planet.ID != "Fixed" || planet.Name != "Fixed Planet" || planet.Kind != PlanetKindRocky {
		t.Fatalf("fixed planet identity changed: %+v", planet)
	}
	if planet.Orbit.SemiMajorAxis != 1.25 || planet.Orbit.Eccentricity != 0.05 || planet.Orbit.Period != 1.4 {
		t.Fatalf("fixed orbit not preserved: %+v", planet.Orbit)
	}
	if planet.Mass != 2 || planet.Radius != 1.2 || planet.Density != 5.1 {
		t.Fatalf("fixed physical values not preserved: %+v", planet)
	}
	if len(planet.Satellites) != 1 || planet.Satellites[0].ID != "Fixed-a" {
		t.Fatalf("fixed satellite not preserved: %+v", planet.Satellites)
	}
}

func TestNewPlanetarySystemDeterministicGolden(t *testing.T) {
	starSystem := NewStarSystem(StarSystemInput{
		Name: "Seed Star",
		Components: []StellarComponentInput{{
			ID:      "A",
			Mass:    1,
			HasMass: true,
		}},
		Age:            DefaultStellarAgeYears,
		HasAge:         true,
		HasMetallicity: true,
	}, nil)
	input := PlanetarySystemInput{
		StarSystem:         starSystem,
		PlanetCount:        4,
		GenerateSatellites: true,
	}

	left := NewPlanetarySystem(input, prng.NewFromSeed(303, 404))
	right := NewPlanetarySystem(input, prng.NewFromSeed(303, 404))

	if !reflect.DeepEqual(left, right) {
		t.Fatalf("planetary systems diverged:\nleft=%+v\nright=%+v", left, right)
	}

	near(t, float64(left.Disk.InnerLimit), 0.05, 1e-15)
	near(t, float64(left.Disk.OuterLimit), 40, 1e-15)
	near(t, float64(left.Disk.SnowLine), 4.85, 1e-15)
	near(t, float64(left.Disk.Mass), 55.390735948593175, 1e-12)

	wantAxes := []float64{
		0.14617700933266059,
		0.2539138799687099,
		0.35201581816693717,
		0.52455517544161245,
	}
	wantEccentricities := []float64{
		0.06861712290822791,
		0.16563682409215552,
		0.17315390058746963,
		0.13080714005113239,
	}
	wantMasses := []float64{
		0.17638524308734946,
		3.2918168135010468,
		1.2398432116203761,
		1.4115081919389147,
	}
	wantRadii := []float64{
		0.661034335131432,
		1.686770041729181,
		1.0916395026418848,
		1.2426273057448114,
	}
	wantSatellites := []int{0, 0, 0, 1}

	if len(left.Planets) != len(wantAxes) {
		t.Fatalf("len(left.Planets) = %d, want %d", len(left.Planets), len(wantAxes))
	}
	for i, planet := range left.Planets {
		near(t, float64(planet.Orbit.SemiMajorAxis), wantAxes[i], 1e-15)
		near(t, planet.Orbit.Eccentricity, wantEccentricities[i], 1e-15)
		near(t, float64(planet.Mass), wantMasses[i], 1e-15)
		near(t, float64(planet.Radius), wantRadii[i], 1e-15)
		if len(planet.Satellites) != wantSatellites[i] {
			t.Fatalf("planet %d satellite count = %d, want %d", i, len(planet.Satellites), wantSatellites[i])
		}
	}
}

func TestNewPlanetarySystemInvariants(t *testing.T) {
	starSystem := NewStarSystem(StarSystemInput{ComponentCount: 1}, prng.NewFromSeed(5, 8))
	system := NewPlanetarySystem(PlanetarySystemInput{
		StarSystem:         starSystem,
		PlanetCount:        8,
		GenerateSatellites: true,
	}, prng.NewFromSeed(13, 21))

	if len(system.Planets) != 8 {
		t.Fatalf("len(system.Planets) = %d, want 8", len(system.Planets))
	}
	lastAxis := AstronomicalUnit(0)
	for i, planet := range system.Planets {
		if planet.ID == "" || planet.Name == "" {
			t.Fatalf("planet %d missing identity: %+v", i, planet)
		}
		if planet.Orbit.SemiMajorAxis < lastAxis {
			t.Fatalf("planet %d orbit not ordered: %g after %g", i, planet.Orbit.SemiMajorAxis, lastAxis)
		}
		lastAxis = planet.Orbit.SemiMajorAxis
		if planet.Mass <= 0 || planet.Radius <= 0 || planet.Density <= 0 {
			t.Fatalf("planet %d invalid physical values: %+v", i, planet)
		}
		if planet.Gravity <= 0 {
			t.Fatalf("planet %d gravity = %g, want positive", i, planet.Gravity)
		}
		for j, satellite := range planet.Satellites {
			if satellite.ID == "" || satellite.Name == "" {
				t.Fatalf("planet %d satellite %d missing identity: %+v", i, j, satellite)
			}
			if satellite.Orbit.PrimaryID != planet.ID {
				t.Fatalf("planet %d satellite %d primary = %q, want %q", i, j, satellite.Orbit.PrimaryID, planet.ID)
			}
			if satellite.Mass <= 0 || satellite.Radius <= 0 || satellite.Density <= 0 {
				t.Fatalf("planet %d satellite %d invalid physical values: %+v", i, j, satellite)
			}
		}
	}
}
