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
