// Copyright (c) 2026 Michael D Henderson. All rights reserved.

package worgen

const (
	SolarMassKilograms         = 1.98847e30
	SolarLuminosityWatts       = 3.828e26
	SolarRadiusKilometers      = 695_700.0
	AstronomicalUnitKilometers = 149_597_870.7
	EarthMassKilograms         = 5.9722e24
	EarthRadiusKilometers      = 6_371.0
	StandardAtmospherePascals  = 101_325.0
	JulianYearDays             = 365.25
)

type SolarMass float64

func SolarMassFromKilograms(kg float64) SolarMass {
	return SolarMass(kg / SolarMassKilograms)
}

func (v SolarMass) Kilograms() float64 {
	return float64(v) * SolarMassKilograms
}

type SolarLuminosity float64

func SolarLuminosityFromWatts(watts float64) SolarLuminosity {
	return SolarLuminosity(watts / SolarLuminosityWatts)
}

func (v SolarLuminosity) Watts() float64 {
	return float64(v) * SolarLuminosityWatts
}

type SolarRadius float64

func SolarRadiusFromKilometers(km float64) SolarRadius {
	return SolarRadius(km / SolarRadiusKilometers)
}

func (v SolarRadius) Kilometers() float64 {
	return float64(v) * SolarRadiusKilometers
}

type AstronomicalUnit float64

func AstronomicalUnitFromKilometers(km float64) AstronomicalUnit {
	return AstronomicalUnit(km / AstronomicalUnitKilometers)
}

func (v AstronomicalUnit) Kilometers() float64 {
	return float64(v) * AstronomicalUnitKilometers
}

type EarthMass float64

func EarthMassFromKilograms(kg float64) EarthMass {
	return EarthMass(kg / EarthMassKilograms)
}

func (v EarthMass) Kilograms() float64 {
	return float64(v) * EarthMassKilograms
}

type EarthRadius float64

func EarthRadiusFromKilometers(km float64) EarthRadius {
	return EarthRadius(km / EarthRadiusKilometers)
}

func (v EarthRadius) Kilometers() float64 {
	return float64(v) * EarthRadiusKilometers
}

type Kelvin float64

type Atmosphere float64

func AtmosphereFromPascals(pa float64) Atmosphere {
	return Atmosphere(pa / StandardAtmospherePascals)
}

func (v Atmosphere) Pascals() float64 {
	return float64(v) * StandardAtmospherePascals
}

type Year float64

func YearFromDays(days float64) Year {
	return Year(days / JulianYearDays)
}

func (v Year) Days() float64 {
	return float64(v) * JulianYearDays
}
