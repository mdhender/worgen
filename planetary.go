// Copyright (c) 2026 Michael D Henderson. All rights reserved.

package worgen

import (
	"fmt"
	"math"

	"github.com/mdhender/worgen/prng"
)

const EarthMeanDensityGramsPerCubicCentimeter = 5.513

// PlanetKind is a compact game-facing planet category.
type PlanetKind string

const (
	PlanetKindRocky    PlanetKind = "rocky"
	PlanetKindIce      PlanetKind = "ice"
	PlanetKindGasGiant PlanetKind = "gas-giant"
	PlanetKindDwarf    PlanetKind = "dwarf"
)

// ProtoplanetaryDisk stores the coarse disk values used to place planets.
type ProtoplanetaryDisk struct {
	InnerLimit AstronomicalUnit
	OuterLimit AstronomicalUnit
	SnowLine   AstronomicalUnit
	Mass       EarthMass
	Trace      Trace
}

// Orbit describes one body orbiting another.
type Orbit struct {
	PrimaryID     string
	BodyID        string
	SemiMajorAxis AstronomicalUnit
	Eccentricity  float64
	Period        Year
	Trace         Trace
}

// Satellite is a natural satellite of a planet.
type Satellite struct {
	ID      string
	Name    string
	Orbit   Orbit
	Mass    EarthMass
	Radius  EarthRadius
	Density float64
	Trace   Trace
}

// Planet stores orbital and physical values for one planet.
type Planet struct {
	ID         string
	Name       string
	Kind       PlanetKind
	Orbit      Orbit
	Mass       EarthMass
	Radius     EarthRadius
	Density    float64
	Gravity    float64
	Satellites []Satellite
	Trace      Trace
}

// PlanetarySystem is the exported planet-system result.
type PlanetarySystem struct {
	StarSystem StarSystem
	PrimaryID  string
	Disk       ProtoplanetaryDisk
	Planets    []Planet
	Features   []SpecialFeature
	Trace      Trace
}

// ProtoplanetaryDiskInput lets callers pin disk values when known.
type ProtoplanetaryDiskInput struct {
	InnerLimit    AstronomicalUnit
	HasInnerLimit bool
	OuterLimit    AstronomicalUnit
	HasOuterLimit bool
	SnowLine      AstronomicalUnit
	HasSnowLine   bool
	Mass          EarthMass
	HasMass       bool
}

// OrbitInput lets callers pin orbital values when known.
type OrbitInput struct {
	SemiMajorAxis   AstronomicalUnit
	HasSemiMajor    bool
	Eccentricity    float64
	HasEccentricity bool
	Period          Year
	HasPeriod       bool
}

// SatelliteInput lets callers provide fixed satellite values.
type SatelliteInput struct {
	ID         string
	Name       string
	Orbit      OrbitInput
	Mass       EarthMass
	HasMass    bool
	Radius     EarthRadius
	HasRadius  bool
	Density    float64
	HasDensity bool
}

// PlanetInput lets callers provide fixed planet values.
type PlanetInput struct {
	ID         string
	Name       string
	Kind       PlanetKind
	HasKind    bool
	Orbit      OrbitInput
	Mass       EarthMass
	HasMass    bool
	Radius     EarthRadius
	HasRadius  bool
	Density    float64
	HasDensity bool
	Satellites []SatelliteInput
}

// PlanetarySystemInput configures deterministic planetary-system generation.
type PlanetarySystemInput struct {
	StarSystem         StarSystem
	PrimaryID          string
	Disk               ProtoplanetaryDiskInput
	Planets            []PlanetInput
	PlanetCount        int
	Features           []SpecialFeature
	GenerateSatellites bool
}

// NewPlanetarySystem builds a deterministic planetary system around a stellar primary.
func NewPlanetarySystem(input PlanetarySystemInput, random *prng.PRNG) PlanetarySystem {
	if random == nil {
		random = prng.NewFromSeed(0, 0)
	}

	primaryID := input.PrimaryID
	if primaryID == "" {
		primaryID = primaryStellarComponentID(input.StarSystem)
	}

	system := PlanetarySystem{
		StarSystem: input.StarSystem,
		PrimaryID:  primaryID,
		Disk:       buildProtoplanetaryDisk(input.Disk, primaryStar(input.StarSystem, primaryID), random),
		Features:   append([]SpecialFeature(nil), input.Features...),
	}
	system.Trace.Add(TraceEntry{Step: "planetary.system"})

	planetInputs := input.Planets
	if len(planetInputs) == 0 {
		count := input.PlanetCount
		if count <= 0 {
			count = randomPlanetCount(random)
		}
		planetInputs = make([]PlanetInput, clampInt(count, 0, 12))
	}

	system.Planets = make([]Planet, len(planetInputs))
	lastAxis := system.Disk.InnerLimit
	for i, planetInput := range planetInputs {
		planet := buildPlanet(planetInput, system, lastAxis, i, input.GenerateSatellites, random)
		lastAxis = planet.Orbit.SemiMajorAxis
		system.Planets[i] = planet
	}

	return system
}

func buildProtoplanetaryDisk(input ProtoplanetaryDiskInput, primary Star, random *prng.PRNG) ProtoplanetaryDisk {
	luminosityScale := math.Sqrt(math.Max(float64(primary.Luminosity), 0.01))
	massScale := math.Max(float64(primary.Mass), 0.1)
	disk := ProtoplanetaryDisk{
		InnerLimit: AstronomicalUnit(0.05 * luminosityScale),
		OuterLimit: AstronomicalUnit(40 * massScale),
		SnowLine:   AstronomicalUnit(4.85 * luminosityScale),
		Mass:       input.Mass,
	}
	if !input.HasMass {
		disk.Mass = EarthMass(60 * massScale * (0.75 + random.Float64()*0.5))
	}
	if input.HasInnerLimit {
		disk.InnerLimit = input.InnerLimit
	}
	if input.HasOuterLimit {
		disk.OuterLimit = input.OuterLimit
	}
	if input.HasSnowLine {
		disk.SnowLine = input.SnowLine
	}
	if disk.OuterLimit < disk.InnerLimit {
		disk.OuterLimit = disk.InnerLimit
	}
	disk.Trace.Add(TraceEntry{Step: "planetary.protoplanetary-disk"})
	return disk
}

func buildPlanet(input PlanetInput, system PlanetarySystem, previousAxis AstronomicalUnit, index int, generateSatellites bool, random *prng.PRNG) Planet {
	id := input.ID
	if id == "" {
		id = planetID(index)
	}
	orbit := buildPlanetOrbit(input.Orbit, system.PrimaryID, id, system.Disk, previousAxis, index, primaryStar(system.StarSystem, system.PrimaryID).Mass, random)
	kind := input.Kind
	if !input.HasKind {
		kind = classifyPlanetKind(orbit.SemiMajorAxis, system.Disk.SnowLine, index, random)
	}
	mass := input.Mass
	if !input.HasMass {
		mass = randomPlanetMass(kind, random)
	}
	density := input.Density
	if !input.HasDensity {
		density = defaultPlanetDensity(kind, random)
	}
	radius := input.Radius
	if !input.HasRadius {
		radius = radiusFromMassAndDensity(mass, density)
	}

	planet := Planet{
		ID:      id,
		Name:    input.Name,
		Kind:    kind,
		Orbit:   orbit,
		Mass:    mass,
		Radius:  radius,
		Density: density,
		Gravity: surfaceGravity(mass, radius),
	}
	if planet.Name == "" {
		planet.Name = id
	}
	planet.Trace.Add(TraceEntry{Step: "planetary.planet"})
	planet.Trace.Add(TraceEntry{Step: "planetary.disk-instability"})
	planet.Trace.Add(TraceEntry{Step: "planetary.core-accretion"})
	planet.Trace.Add(TraceEntry{Step: "planetary.oligarchic-collision"})
	planet.Trace.Add(TraceEntry{Step: "planetary.planetary-orbital-radii"})
	planet.Trace.Add(TraceEntry{Step: "planetary.planetary-mass"})
	planet.Trace.Add(TraceEntry{Step: "planetary.orbital-eccentricity"})
	planet.Trace.Add(TraceEntry{Step: "planetary.physical-parameters"})

	if len(input.Satellites) > 0 {
		planet.Satellites = make([]Satellite, len(input.Satellites))
		for i, satelliteInput := range input.Satellites {
			planet.Satellites[i] = buildSatellite(satelliteInput, planet, i, random)
		}
	} else if generateSatellites {
		count := randomSatelliteCount(kind, random)
		planet.Satellites = make([]Satellite, count)
		for i := 0; i < count; i++ {
			planet.Satellites[i] = buildSatellite(SatelliteInput{}, planet, i, random)
		}
	}

	return planet
}

func buildPlanetOrbit(input OrbitInput, primaryID, bodyID string, disk ProtoplanetaryDisk, previousAxis AstronomicalUnit, index int, primaryMass SolarMass, random *prng.PRNG) Orbit {
	axis := input.SemiMajorAxis
	if !input.HasSemiMajor {
		minimum := float64(previousAxis) * (1.35 + random.Float64()*0.45)
		if index == 0 {
			minimum = math.Max(float64(disk.InnerLimit), 0.1) * (1.4 + random.Float64())
		}
		axis = AstronomicalUnit(math.Min(math.Max(minimum, float64(disk.InnerLimit)), float64(disk.OuterLimit)))
	}
	eccentricity := input.Eccentricity
	if !input.HasEccentricity {
		eccentricity = random.Float64() * 0.25
	}
	period := input.Period
	if !input.HasPeriod {
		period = orbitalPeriod(axis, primaryMass)
	}

	orbit := Orbit{
		PrimaryID:     primaryID,
		BodyID:        bodyID,
		SemiMajorAxis: axis,
		Eccentricity:  clampFloat(eccentricity, 0, 0.95),
		Period:        period,
	}
	orbit.Trace.Add(TraceEntry{Step: "planetary.orbit"})
	return orbit
}

func buildSatellite(input SatelliteInput, planet Planet, index int, random *prng.PRNG) Satellite {
	id := input.ID
	if id == "" {
		id = fmt.Sprintf("%s-%c", planet.ID, rune('a'+index))
	}
	orbit := buildSatelliteOrbit(input.Orbit, planet.ID, id, index, random)
	mass := input.Mass
	if !input.HasMass {
		mass = EarthMass(float64(planet.Mass) * (0.00001 + random.Float64()*0.0005))
	}
	density := input.Density
	if !input.HasDensity {
		density = 2.0 + random.Float64()*1.5
	}
	radius := input.Radius
	if !input.HasRadius {
		radius = radiusFromMassAndDensity(mass, density)
	}
	satellite := Satellite{
		ID:      id,
		Name:    input.Name,
		Orbit:   orbit,
		Mass:    mass,
		Radius:  radius,
		Density: density,
	}
	if satellite.Name == "" {
		satellite.Name = id
	}
	satellite.Trace.Add(TraceEntry{Step: "planetary.natural-satellites"})
	return satellite
}

func buildSatelliteOrbit(input OrbitInput, primaryID, bodyID string, index int, random *prng.PRNG) Orbit {
	axis := input.SemiMajorAxis
	if !input.HasSemiMajor {
		axis = AstronomicalUnit(0.001 + float64(index)*0.002 + random.Float64()*0.001)
	}
	eccentricity := input.Eccentricity
	if !input.HasEccentricity {
		eccentricity = random.Float64() * 0.1
	}
	period := input.Period
	if !input.HasPeriod {
		period = Year(math.Sqrt(math.Pow(float64(axis), 3)))
	}
	orbit := Orbit{
		PrimaryID:     primaryID,
		BodyID:        bodyID,
		SemiMajorAxis: axis,
		Eccentricity:  clampFloat(eccentricity, 0, 0.95),
		Period:        period,
	}
	orbit.Trace.Add(TraceEntry{Step: "planetary.satellite-orbit"})
	return orbit
}

func primaryStellarComponentID(system StarSystem) string {
	if len(system.Components) == 0 || system.Components[0].ID == "" {
		return componentID(0)
	}
	return system.Components[0].ID
}

func primaryStar(system StarSystem, primaryID string) Star {
	for _, component := range system.Components {
		if component.ID == primaryID {
			return component.Star
		}
	}
	if len(system.Components) != 0 {
		return system.Components[0].Star
	}
	return BuildStar(1, DefaultStellarAgeYears)
}

func randomPlanetCount(random *prng.PRNG) int {
	return random.Roll(3, 8)
}

func classifyPlanetKind(axis, snowLine AstronomicalUnit, index int, random *prng.PRNG) PlanetKind {
	if axis >= snowLine && random.Float64() < 0.45 {
		return PlanetKindGasGiant
	}
	if axis >= snowLine {
		return PlanetKindIce
	}
	if index == 0 && random.Float64() < 0.25 {
		return PlanetKindDwarf
	}
	return PlanetKindRocky
}

func randomPlanetMass(kind PlanetKind, random *prng.PRNG) EarthMass {
	switch kind {
	case PlanetKindGasGiant:
		return EarthMass(30 + random.Float64()*270)
	case PlanetKindIce:
		return EarthMass(1 + random.Float64()*20)
	case PlanetKindDwarf:
		return EarthMass(0.01 + random.Float64()*0.2)
	default:
		return EarthMass(0.1 + random.Float64()*4.9)
	}
}

func defaultPlanetDensity(kind PlanetKind, random *prng.PRNG) float64 {
	switch kind {
	case PlanetKindGasGiant:
		return 0.7 + random.Float64()*1.3
	case PlanetKindIce:
		return 1.5 + random.Float64()*2.0
	case PlanetKindDwarf:
		return 1.5 + random.Float64()*2.0
	default:
		return 3.5 + random.Float64()*2.5
	}
}

func radiusFromMassAndDensity(mass EarthMass, density float64) EarthRadius {
	if mass <= 0 {
		return 1
	}
	if density <= 0 {
		density = EarthMeanDensityGramsPerCubicCentimeter
	}
	return EarthRadius(math.Cbrt(float64(mass) * EarthMeanDensityGramsPerCubicCentimeter / density))
}

func surfaceGravity(mass EarthMass, radius EarthRadius) float64 {
	if radius <= 0 {
		return 0
	}
	return float64(mass) / (float64(radius) * float64(radius))
}

func orbitalPeriod(axis AstronomicalUnit, primaryMass SolarMass) Year {
	primaryMass = normalizeStellarMass(primaryMass)
	if axis <= 0 {
		return 0
	}
	return Year(math.Sqrt(math.Pow(float64(axis), 3) / float64(primaryMass)))
}

func randomSatelliteCount(kind PlanetKind, random *prng.PRNG) int {
	switch kind {
	case PlanetKindGasGiant:
		return random.Roll(1, 6)
	case PlanetKindIce:
		return random.Roll(0, 3)
	case PlanetKindRocky:
		return random.Roll(0, 1)
	default:
		return 0
	}
}

func planetID(index int) string {
	return fmt.Sprintf("P%d", index+1)
}

func clampFloat(value, low, high float64) float64 {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}
