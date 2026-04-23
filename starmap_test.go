// Copyright (c) 2026 Michael D Henderson. All rights reserved.

package worgen

import (
	"math"
	"reflect"
	"testing"

	"github.com/mdhender/worgen/prng"
)

func TestLightYearConversions(t *testing.T) {
	if got := LightYear(1).Kilometers(); got != LightYearKilometers {
		t.Fatalf("LightYear(1).Kilometers() = %g, want %g", got, LightYearKilometers)
	}
	if got := float64(LightYearFromKilometers(LightYearKilometers)); got != 1 {
		t.Fatalf("LightYearFromKilometers(LightYearKilometers) = %g, want 1", got)
	}
	if got := LightYearFromAstronomicalUnits(LightYear(1).AstronomicalUnits()); got != 1 {
		t.Fatalf("AU round trip = %g, want 1", got)
	}
}

func TestEquatorialCoordinateVector3RoundTrip(t *testing.T) {
	input := EquatorialCoordinate{
		RightAscensionHours: 5.5,
		DeclinationDegrees:  -22.25,
		Distance:            42,
	}

	got := input.Vector3().EquatorialCoordinate()

	near(t, got.RightAscensionHours, input.RightAscensionHours, 1e-12)
	near(t, got.DeclinationDegrees, input.DeclinationDegrees, 1e-12)
	near(t, float64(got.Distance), float64(input.Distance), 1e-12)
}

func TestSphereVolumeContainsAndVolume(t *testing.T) {
	volume := SphereVolume{Radius: 2}

	if !volume.Contains(Vector3{X: 1, Y: 1, Z: 1}) {
		t.Fatal("expected point inside sphere")
	}
	if volume.Contains(Vector3{X: 3}) {
		t.Fatal("expected point outside sphere")
	}

	near(t, volume.CubicLightYears(), 4.0/3.0*math.Pi*8, 1e-12)
}

func TestNewStarMapKeepsKnownStars(t *testing.T) {
	known := CatalogStar{
		Name: "Fixed",
		Identifiers: []CatalogIdentifier{{
			Catalog: "test",
			ID:      "fixed-1",
		}},
		Position: Vector3{X: 1, Y: 2, Z: 3},
		Trace: Trace{
			Entries: []TraceEntry{{Section: "test"}},
		},
	}

	got := NewStarMap(StarMapInput{KnownStars: []CatalogStar{known}}, nil)
	known.Identifiers[0].ID = "changed"
	known.Trace.Entries[0].Section = "changed"

	if len(got.Stars) != 1 {
		t.Fatalf("len(got.Stars) = %d, want 1", len(got.Stars))
	}
	if got.Stars[0].Identifiers[0].ID != "fixed-1" {
		t.Fatalf("known star identifier was aliased: got=%q", got.Stars[0].Identifiers[0].ID)
	}
	if got.Stars[0].Trace.Entries[0].Section != "test" {
		t.Fatalf("known star trace was aliased: got=%q", got.Stars[0].Trace.Entries[0].Section)
	}
}

func TestNewStarMapSyntheticDeterministicGolden(t *testing.T) {
	input := StarMapInput{
		Synthetic: SyntheticStarPopulation{
			Enabled:  true,
			Volume:   SphereVolume{Radius: 5},
			Count:    3,
			IDPrefix: "LOCAL",
		},
	}

	left := NewStarMap(input, prng.NewFromSeed(11, 17))
	right := NewStarMap(input, prng.NewFromSeed(11, 17))

	if !reflect.DeepEqual(left, right) {
		t.Fatalf("synthetic maps diverged:\nleft=%+v\nright=%+v", left, right)
	}

	want := []Vector3{
		{X: 1.9715257588030322, Y: -0.048352053017398644, Z: -1.6000459081781748},
		{X: 0.3814499283759687, Y: -3.1311495017693547, Z: 3.195340221939694},
		{X: -2.4067515861677, Y: 0.7365574766686878, Z: -1.3290626475438005},
	}
	names := []string{"LOCAL-0001", "LOCAL-0002", "LOCAL-0003"}
	for i, star := range left.Stars {
		if star.Name != names[i] {
			t.Fatalf("star %d name = %q", i, star.Name)
		}
	}
	for i, star := range left.Stars {
		if !input.Synthetic.Volume.Contains(star.Position) {
			t.Fatalf("star %d position outside volume: %+v", i, star.Position)
		}
		near(t, float64(star.Position.X), float64(want[i].X), 1e-15)
		near(t, float64(star.Position.Y), float64(want[i].Y), 1e-15)
		near(t, float64(star.Position.Z), float64(want[i].Z), 1e-15)
	}
}

func TestNewStarMapSyntheticDensityCount(t *testing.T) {
	input := StarMapInput{
		Synthetic: SyntheticStarPopulation{
			Enabled:                  true,
			Volume:                   SphereVolume{Radius: 1},
			DensityPerCubicLightYear: 1,
		},
	}

	got := NewStarMap(input, prng.NewFromSeed(23, 29))

	if len(got.Stars) != 4 {
		t.Fatalf("len(got.Stars) = %d, want rounded density count 4", len(got.Stars))
	}
	for i, star := range got.Stars {
		if !input.Synthetic.Volume.Contains(star.Position) {
			t.Fatalf("star %d position outside volume: %+v", i, star.Position)
		}
	}
}

func near(t *testing.T, got, want, tolerance float64) {
	t.Helper()
	if math.Abs(got-want) > tolerance {
		t.Fatalf("got %0.17g, want %0.17g", got, want)
	}
}
