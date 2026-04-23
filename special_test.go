// Copyright (c) 2026 Michael D Henderson. All rights reserved.

package worgen

import (
	"errors"
	"testing"
)

func TestInsolationFromHeatSourcesCombinesFlux(t *testing.T) {
	got, err := InsolationFromHeatSources([]HeatSource{
		{ID: "A", Luminosity: 1, Distance: 1},
		{ID: "B", Luminosity: 0.25, Distance: 2},
	}, 0)
	if err != nil {
		t.Fatalf("InsolationFromHeatSources() error = %v", err)
	}

	near(t, got.Flux, 1.0625, 1e-15)
	near(t, float64(got.BlackbodyTemperature), 282.75313849299857, 1e-12)
	if got.DominantSourceID != "A" {
		t.Fatalf("got.DominantSourceID = %q, want A", got.DominantSourceID)
	}
	if len(got.Trace.Entries) != 1 {
		t.Fatalf("len(got.Trace.Entries) = %d, want 1", len(got.Trace.Entries))
	}
}

func TestInsolationFromHeatSourcesRejectsUnsupportedInputs(t *testing.T) {
	tests := []struct {
		name    string
		sources []HeatSource
	}{
		{name: "empty"},
		{name: "dark", sources: []HeatSource{{ID: "dark", Distance: 1}}},
		{name: "no distance", sources: []HeatSource{{ID: "near", Luminosity: 1}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := InsolationFromHeatSources(tt.sources, 0.3)
			if !errors.Is(err, ErrUnsupportedSpecialCase) {
				t.Fatalf("error = %v, want ErrUnsupportedSpecialCase", err)
			}
		})
	}
}

func TestNewSpecialFeatureBuildsMinorBodyRegions(t *testing.T) {
	feature, err := NewSpecialFeature(SpecialFeatureInput{
		ID:         "belt-1",
		Name:       "Main Belt",
		Kind:       SpecialFeatureAsteroidBelt,
		InnerLimit: 2.2,
		OuterLimit: 3.3,
		Mass:       0.0006,
	})
	if err != nil {
		t.Fatalf("NewSpecialFeature() error = %v", err)
	}

	if feature.ID != "belt-1" || feature.Name != "Main Belt" {
		t.Fatalf("feature identity changed: %+v", feature)
	}
	if feature.Kind != SpecialFeatureAsteroidBelt {
		t.Fatalf("feature.Kind = %q, want %q", feature.Kind, SpecialFeatureAsteroidBelt)
	}
	if feature.InnerLimit != 2.2 || feature.OuterLimit != 3.3 || feature.Mass != 0.0006 {
		t.Fatalf("feature values changed: %+v", feature)
	}
	if len(feature.Trace.Entries) != 1 {
		t.Fatalf("len(feature.Trace.Entries) = %d, want 1", len(feature.Trace.Entries))
	}
}

func TestNewSpecialFeatureBuildsTrojanGroups(t *testing.T) {
	feature, err := NewSpecialFeature(SpecialFeatureInput{
		Kind:             SpecialFeatureTrojanGroup,
		InnerLimit:       5.1,
		OuterLimit:       5.3,
		AssociatedBodyID: "P5",
	})
	if err != nil {
		t.Fatalf("NewSpecialFeature() error = %v", err)
	}

	if feature.ID != "trojan-group" || feature.Name != "trojan-group" {
		t.Fatalf("default identity = %+v, want trojan-group", feature)
	}
	if feature.AssociatedBodyID != "P5" {
		t.Fatalf("feature.AssociatedBodyID = %q, want P5", feature.AssociatedBodyID)
	}
}

func TestNewSpecialFeatureRejectsUnsupportedCases(t *testing.T) {
	tests := []struct {
		name  string
		input SpecialFeatureInput
	}{
		{name: "missing kind", input: SpecialFeatureInput{InnerLimit: 1, OuterLimit: 2}},
		{name: "rogue planet", input: SpecialFeatureInput{Kind: SpecialFeatureRoguePlanet, InnerLimit: 1, OuterLimit: 2}},
		{name: "bad range", input: SpecialFeatureInput{Kind: SpecialFeatureKuiperBelt, InnerLimit: 40, OuterLimit: 30}},
		{name: "trojan without body", input: SpecialFeatureInput{Kind: SpecialFeatureTrojanGroup, InnerLimit: 1, OuterLimit: 1.1}},
		{name: "negative mass", input: SpecialFeatureInput{Kind: SpecialFeatureOortCloud, InnerLimit: 2_000, OuterLimit: 10_000, Mass: -1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewSpecialFeature(tt.input)
			if !errors.Is(err, ErrUnsupportedSpecialCase) {
				t.Fatalf("error = %v, want ErrUnsupportedSpecialCase", err)
			}
		})
	}
}

func TestValidateUnusualStarSupport(t *testing.T) {
	if err := ValidateUnusualStarSupport(UnusualStarGiant); err != nil {
		t.Fatalf("ValidateUnusualStarSupport(giant) error = %v", err)
	}
	if err := ValidateUnusualStarSupport(UnusualStarWhiteDwarf); err != nil {
		t.Fatalf("ValidateUnusualStarSupport(white-dwarf) error = %v", err)
	}
	for _, kind := range []UnusualStarKind{
		UnusualStarBrownDwarf,
		UnusualStarNeutronStar,
		UnusualStarBlackHole,
		UnusualStarFlare,
		UnusualStarMassive,
		"unknown-star",
	} {
		err := ValidateUnusualStarSupport(kind)
		if !errors.Is(err, ErrUnsupportedSpecialCase) {
			t.Fatalf("ValidateUnusualStarSupport(%q) error = %v, want ErrUnsupportedSpecialCase", kind, err)
		}
	}
}

func TestPlanetarySystemKeepsSpecialFeatures(t *testing.T) {
	feature, err := NewSpecialFeature(SpecialFeatureInput{
		Kind:       SpecialFeatureKuiperBelt,
		InnerLimit: 30,
		OuterLimit: 50,
	})
	if err != nil {
		t.Fatalf("NewSpecialFeature() error = %v", err)
	}
	input := PlanetarySystemInput{
		StarSystem: NewStarSystem(StarSystemInput{
			Components: []StellarComponentInput{{ID: "A", Mass: 1, HasMass: true}},
			Age:        DefaultStellarAgeYears,
			HasAge:     true,
		}, nil),
		PlanetCount: 0,
		Features:    []SpecialFeature{feature},
	}

	got := NewPlanetarySystem(input, nil)
	input.Features[0].ID = "changed"

	if len(got.Features) != 1 {
		t.Fatalf("len(got.Features) = %d, want 1", len(got.Features))
	}
	if got.Features[0].ID != "kuiper-belt" {
		t.Fatalf("feature was aliased or changed: %+v", got.Features[0])
	}
}

func TestAlienSkySolarReference(t *testing.T) {
	got, err := AlienSky(HeatSource{
		ID:          "Sol",
		Name:        "The Sun",
		Luminosity:  1,
		Radius:      1,
		Temperature: 5772,
		Distance:    1,
	})
	if err != nil {
		t.Fatalf("AlienSky() error = %v", err)
	}

	near(t, got.Brightness, 1, 1e-15)
	near(t, got.AngularDiameterDegrees, 0.53290045200398894, 1e-15)
	if got.Color != "yellow-white" {
		t.Fatalf("got.Color = %q, want yellow-white", got.Color)
	}
	if len(got.Trace.Entries) != 1 {
		t.Fatalf("len(got.Trace.Entries) = %d, want 1", len(got.Trace.Entries))
	}
}

func TestNewWorldUsesMultipleHeatSources(t *testing.T) {
	planet := Planet{
		ID:     "P1",
		Name:   "Circumbinary Test",
		Kind:   PlanetKindRocky,
		Orbit:  Orbit{SemiMajorAxis: 1, Period: 1},
		Mass:   1,
		Radius: 1,
	}
	world := NewWorld(WorldInput{
		Planet: planet,
		Primary: Star{
			Mass:        1,
			Luminosity:  1,
			Radius:      1,
			Temperature: 5772,
		},
		HeatSources: []HeatSource{
			{ID: "A", Luminosity: 1, Radius: 1, Temperature: 5772, Distance: 1},
			{ID: "B", Luminosity: 1, Radius: 0.8, Temperature: 5200, Distance: 2},
		},
		Climate: ClimateInput{
			Albedo:    0,
			HasAlbedo: true,
		},
	}, nil)

	near(t, world.Climate.Insolation, 1.25, 1e-15)
	near(t, float64(world.Climate.BlackbodyTemperature), 294.47789686819709, 1e-12)
	if world.Climate.DominantHeatSourceID != "A" {
		t.Fatalf("dominant heat source = %q, want A", world.Climate.DominantHeatSourceID)
	}
	if len(world.Sky) != 2 {
		t.Fatalf("len(world.Sky) = %d, want 2", len(world.Sky))
	}
}
