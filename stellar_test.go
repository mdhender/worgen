// Copyright (c) 2026 Michael D Henderson. All rights reserved.

package worgen

import (
	"reflect"
	"testing"

	"github.com/mdhender/worgen/prng"
)

func TestBuildStarSolarMass(t *testing.T) {
	star := BuildStar(1, DefaultStellarAgeYears)

	near(t, float64(star.Mass), 1, 1e-12)
	near(t, float64(star.Luminosity), 1, 1e-12)
	near(t, float64(star.Radius), 1, 1e-12)
	near(t, float64(star.Temperature), 5772, 1e-12)
	if star.Stage != StellarStageMainSequence {
		t.Fatalf("star.Stage = %q, want %q", star.Stage, StellarStageMainSequence)
	}
	if star.Class.Label != "GV" {
		t.Fatalf("star.Class.Label = %q, want GV", star.Class.Label)
	}
	if len(star.Trace.Entries) != 3 {
		t.Fatalf("len(star.Trace.Entries) = %d, want 3", len(star.Trace.Entries))
	}
}

func TestClassifyStarStages(t *testing.T) {
	tests := []struct {
		name        string
		temperature Kelvin
		stage       StellarEvolutionStage
		want        string
	}{
		{name: "hot main sequence", temperature: 12_000, stage: StellarStageMainSequence, want: "BV"},
		{name: "cool giant", temperature: 3_800, stage: StellarStageGiant, want: "KIII"},
		{name: "white dwarf", temperature: 9_000, stage: StellarStageWhiteDwarf, want: "AD"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ClassifyStar(tt.temperature, tt.stage)
			if got.Label != tt.want {
				t.Fatalf("ClassifyStar().Label = %q, want %q", got.Label, tt.want)
			}
		})
	}
}

func TestNewStarSystemKeepsFixedInputs(t *testing.T) {
	input := StarSystemInput{
		Name: "Fixed System",
		CatalogStar: CatalogStar{
			Position: Vector3{X: 1, Y: 2, Z: 3},
			Identifiers: []CatalogIdentifier{{
				Catalog: "test",
				ID:      "fixed",
			}},
		},
		Age:            6_000_000_000,
		HasAge:         true,
		Metallicity:    0.12,
		HasMetallicity: true,
		Components: []StellarComponentInput{
			{ID: "Primary", Mass: 1.1, HasMass: true},
			{
				ID:      "Companion",
				Mass:    0.7,
				HasMass: true,
				Orbit: StellarOrbit{
					PrimaryID:     "Primary",
					CompanionID:   "Companion",
					SemiMajorAxis: 12,
					Eccentricity:  0.2,
					Period:        31,
				},
				HasOrbit: true,
			},
		},
	}

	got := NewStarSystem(input, nil)
	input.CatalogStar.Identifiers[0].ID = "changed"

	if got.Name != "Fixed System" {
		t.Fatalf("got.Name = %q, want Fixed System", got.Name)
	}
	if got.Identifiers[0].ID != "fixed" {
		t.Fatalf("identifier was aliased: got %q", got.Identifiers[0].ID)
	}
	if got.Age != 6_000_000_000 {
		t.Fatalf("got.Age = %g, want 6000000000", got.Age)
	}
	if got.Metallicity != 0.12 {
		t.Fatalf("got.Metallicity = %g, want 0.12", got.Metallicity)
	}
	if len(got.Components) != 2 {
		t.Fatalf("len(got.Components) = %d, want 2", len(got.Components))
	}
	if got.Components[1].Orbit.SemiMajorAxis != 12 {
		t.Fatalf("fixed orbit was not preserved: %+v", got.Components[1].Orbit)
	}
}

func TestNewStarSystemGeneratedOrbitUsesPrimaryID(t *testing.T) {
	got := NewStarSystem(StarSystemInput{
		Age:            DefaultStellarAgeYears,
		HasAge:         true,
		HasMetallicity: true,
		Components: []StellarComponentInput{
			{ID: "Primary", Mass: 1, HasMass: true},
			{ID: "Companion", Mass: 0.5, HasMass: true},
		},
	}, prng.NewFromSeed(3, 5))

	if got.Components[1].Orbit.PrimaryID != "Primary" {
		t.Fatalf("generated orbit primary = %q, want Primary", got.Components[1].Orbit.PrimaryID)
	}
	if got.Components[1].Orbit.CompanionID != "Companion" {
		t.Fatalf("generated orbit companion = %q, want Companion", got.Components[1].Orbit.CompanionID)
	}
}

func TestNewStarSystemDeterministicGolden(t *testing.T) {
	input := StarSystemInput{
		Name:           "Seeded",
		ComponentCount: 3,
	}

	left := NewStarSystem(input, prng.NewFromSeed(101, 202))
	right := NewStarSystem(input, prng.NewFromSeed(101, 202))

	if !reflect.DeepEqual(left, right) {
		t.Fatalf("systems diverged:\nleft=%+v\nright=%+v", left, right)
	}

	if left.Name != "Seeded" {
		t.Fatalf("left.Name = %q, want Seeded", left.Name)
	}
	if len(left.Components) != 3 {
		t.Fatalf("len(left.Components) = %d, want 3", len(left.Components))
	}
	near(t, float64(left.Age), 2_525_015_131.556065, 1e-6)
	near(t, left.Metallicity, -0.46148892032167022, 1e-15)

	wantMasses := []float64{
		0.7223933873707611,
		0.12224009393281728,
		0.26465204252433316,
	}
	wantAxes := []float64{0, 13.864111253428391, 25.454650537369478}
	wantEccentricities := []float64{0, 0.38694553317764657, 0.6870523459750789}
	wantPeriods := []float64{0, 56.16993297782295, 129.2653533183827}

	for i, component := range left.Components {
		near(t, float64(component.Star.Mass), wantMasses[i], 1e-15)
		if i == 0 {
			if component.HasOrbit {
				t.Fatal("primary unexpectedly has an orbit")
			}
			continue
		}
		if !component.HasOrbit {
			t.Fatalf("component %d missing orbit", i)
		}
		near(t, float64(component.Orbit.SemiMajorAxis), wantAxes[i], 1e-15)
		near(t, component.Orbit.Eccentricity, wantEccentricities[i], 1e-15)
		near(t, float64(component.Orbit.Period), wantPeriods[i], 1e-12)
	}
}

func TestNewStarSystemInvariants(t *testing.T) {
	system := NewStarSystem(StarSystemInput{ComponentCount: 4}, prng.NewFromSeed(7, 9))

	if len(system.Components) != 4 {
		t.Fatalf("len(system.Components) = %d, want 4", len(system.Components))
	}
	if system.Age <= 0 {
		t.Fatalf("system.Age = %g, want positive", system.Age)
	}
	for i, component := range system.Components {
		if component.ID == "" {
			t.Fatalf("component %d missing ID", i)
		}
		if component.Star.Mass <= 0 {
			t.Fatalf("component %d mass = %g, want positive", i, component.Star.Mass)
		}
		if component.Star.Luminosity <= 0 {
			t.Fatalf("component %d luminosity = %g, want positive", i, component.Star.Luminosity)
		}
		if component.Star.Class.Label == "" {
			t.Fatalf("component %d missing class label", i)
		}
		if i > 0 && !component.HasOrbit {
			t.Fatalf("component %d missing orbit", i)
		}
	}
}
