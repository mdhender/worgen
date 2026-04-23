// Copyright (c) 2026 Michael D Henderson. All rights reserved.

package worgen

import (
	"fmt"
	"math"

	"github.com/mdhender/worgen/prng"
)

const (
	LightYearKilometers = 9.4607304725808e12
	LightYearAU         = LightYearKilometers / AstronomicalUnitKilometers
)

// LightYear stores stellar-map distances in light-years.
type LightYear float64

func LightYearFromKilometers(km float64) LightYear {
	return LightYear(km / LightYearKilometers)
}

func (v LightYear) Kilometers() float64 {
	return float64(v) * LightYearKilometers
}

func LightYearFromAstronomicalUnits(au AstronomicalUnit) LightYear {
	return LightYear(float64(au) / LightYearAU)
}

func (v LightYear) AstronomicalUnits() AstronomicalUnit {
	return AstronomicalUnit(float64(v) * LightYearAU)
}

// Vector3 is a right-handed Cartesian position in light-years.
type Vector3 struct {
	X LightYear
	Y LightYear
	Z LightYear
}

func (v Vector3) Distance() LightYear {
	x, y, z := float64(v.X), float64(v.Y), float64(v.Z)
	return LightYear(math.Sqrt(x*x + y*y + z*z))
}

func (v Vector3) Sub(other Vector3) Vector3 {
	return Vector3{
		X: v.X - other.X,
		Y: v.Y - other.Y,
		Z: v.Z - other.Z,
	}
}

func (v Vector3) Add(other Vector3) Vector3 {
	return Vector3{
		X: v.X + other.X,
		Y: v.Y + other.Y,
		Z: v.Z + other.Z,
	}
}

// EquatorialCoordinate stores a sky position plus distance.
type EquatorialCoordinate struct {
	RightAscensionHours float64
	DeclinationDegrees  float64
	Distance            LightYear
}

// Vector3 converts an equatorial coordinate into Cartesian map coordinates.
func (c EquatorialCoordinate) Vector3() Vector3 {
	ra := c.RightAscensionHours / 24.0 * 2 * math.Pi
	dec := c.DeclinationDegrees / 180.0 * math.Pi
	distance := float64(c.Distance)
	cosDec := math.Cos(dec)

	return Vector3{
		X: LightYear(distance * cosDec * math.Cos(ra)),
		Y: LightYear(distance * cosDec * math.Sin(ra)),
		Z: LightYear(distance * math.Sin(dec)),
	}
}

// EquatorialCoordinate converts Cartesian map coordinates into sky position plus distance.
func (v Vector3) EquatorialCoordinate() EquatorialCoordinate {
	distance := v.Distance()
	if distance == 0 {
		return EquatorialCoordinate{}
	}

	ra := math.Atan2(float64(v.Y), float64(v.X))
	if ra < 0 {
		ra += 2 * math.Pi
	}

	dec := math.Asin(float64(v.Z) / float64(distance))
	return EquatorialCoordinate{
		RightAscensionHours: ra / (2 * math.Pi) * 24.0,
		DeclinationDegrees:  dec / math.Pi * 180.0,
		Distance:            distance,
	}
}

// CatalogIdentifier records a caller-facing identifier from a named catalog.
type CatalogIdentifier struct {
	Catalog string
	ID      string
}

// CatalogStar is a fixed or synthetic star-map entry.
type CatalogStar struct {
	Name        string
	Identifiers []CatalogIdentifier
	Position    Vector3
	Velocity    Vector3
	HasVelocity bool
	Trace       Trace
}

// SphereVolume selects stars within a spherical map volume.
type SphereVolume struct {
	Center Vector3
	Radius LightYear
}

func (v SphereVolume) Contains(position Vector3) bool {
	return position.Sub(v.Center).Distance() <= v.Radius
}

func (v SphereVolume) CubicLightYears() float64 {
	radius := float64(v.Radius)
	return 4.0 / 3.0 * math.Pi * radius * radius * radius
}

// StarMapInput combines fixed catalog stars and optional synthetic fill.
type StarMapInput struct {
	KnownStars []CatalogStar
	Synthetic  SyntheticStarPopulation
}

// SyntheticStarPopulation configures deterministic synthetic catalog entries.
type SyntheticStarPopulation struct {
	Enabled                  bool
	Volume                   SphereVolume
	Count                    int
	DensityPerCubicLightYear float64
	IDPrefix                 string
}

// StarMap is a game-engine-friendly collection of catalog entries.
type StarMap struct {
	Stars  []CatalogStar
	Volume SphereVolume
	Trace  Trace
}

// NewStarMap builds a star map from fixed catalog inputs and deterministic synthetic entries.
func NewStarMap(input StarMapInput, random *prng.PRNG) StarMap {
	result := StarMap{
		Stars:  cloneCatalogStars(input.KnownStars),
		Volume: input.Synthetic.Volume,
	}
	result.Trace.Add(TraceEntry{Section: "star-maps.catalog-inputs"})

	if !input.Synthetic.Enabled {
		return result
	}

	if random == nil {
		random = prng.NewFromSeed(0, 0)
	}

	count := input.Synthetic.Count
	if count == 0 && input.Synthetic.DensityPerCubicLightYear > 0 {
		count = int(math.Round(input.Synthetic.DensityPerCubicLightYear * input.Synthetic.Volume.CubicLightYears()))
	}
	if count <= 0 {
		return result
	}

	prefix := input.Synthetic.IDPrefix
	if prefix == "" {
		prefix = "SYN"
	}

	for i := 0; i < count; i++ {
		result.Stars = append(result.Stars, CatalogStar{
			Name: fmt.Sprintf("%s-%04d", prefix, i+1),
			Identifiers: []CatalogIdentifier{{
				Catalog: "synthetic",
				ID:      fmt.Sprintf("%s-%04d", prefix, i+1),
			}},
			Position: randomPointInSphere(random, input.Synthetic.Volume),
			Trace: Trace{
				Entries: []TraceEntry{{Section: "star-maps.synthetic-population"}},
			},
		})
	}

	return result
}

func cloneCatalogStars(stars []CatalogStar) []CatalogStar {
	if len(stars) == 0 {
		return nil
	}
	cloned := make([]CatalogStar, len(stars))
	for i, star := range stars {
		cloned[i] = star
		cloned[i].Identifiers = append([]CatalogIdentifier(nil), star.Identifiers...)
		cloned[i].Trace.Entries = append([]TraceEntry(nil), star.Trace.Entries...)
	}
	return cloned
}

func randomPointInSphere(random *prng.PRNG, volume SphereVolume) Vector3 {
	if volume.Radius <= 0 {
		return volume.Center
	}

	for {
		x := random.Float64()*2 - 1
		y := random.Float64()*2 - 1
		z := random.Float64()*2 - 1
		if x*x+y*y+z*z > 1 {
			continue
		}
		radius := float64(volume.Radius)
		return volume.Center.Add(Vector3{
			X: LightYear(x * radius),
			Y: LightYear(y * radius),
			Z: LightYear(z * radius),
		})
	}
}
