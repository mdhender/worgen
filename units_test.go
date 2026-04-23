// Copyright (c) 2026 Michael D Henderson. All rights reserved.

package worgen

import "testing"

func TestUnitConversions(t *testing.T) {
	tests := []struct {
		name string
		got  float64
		want float64
	}{
		{name: "solar mass kilograms", got: SolarMass(1).Kilograms(), want: SolarMassKilograms},
		{name: "solar mass from kilograms", got: float64(SolarMassFromKilograms(SolarMassKilograms)), want: 1},
		{name: "solar luminosity watts", got: SolarLuminosity(1).Watts(), want: SolarLuminosityWatts},
		{name: "solar radius kilometers", got: SolarRadius(1).Kilometers(), want: SolarRadiusKilometers},
		{name: "astronomical unit kilometers", got: AstronomicalUnit(1).Kilometers(), want: AstronomicalUnitKilometers},
		{name: "earth mass kilograms", got: EarthMass(1).Kilograms(), want: EarthMassKilograms},
		{name: "earth radius kilometers", got: EarthRadius(1).Kilometers(), want: EarthRadiusKilometers},
		{name: "atmosphere pascals", got: Atmosphere(1).Pascals(), want: StandardAtmospherePascals},
		{name: "year days", got: Year(1).Days(), want: JulianYearDays},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Fatalf("got %g, want %g", tt.got, tt.want)
			}
		})
	}
}
