// Copyright (c) 2026 Michael D Henderson. All rights reserved.

package worgen

import (
	"math"

	"github.com/mdhender/worgen/prng"
)

// Hour stores durations in hours.
type Hour float64

// Hydrosphere stores surface water coverage.
type Hydrosphere struct {
	Coverage float64
	State    string
	Trace    Trace
}

// Climate stores broad temperature and reflectivity values.
type Climate struct {
	BlackbodyTemperature Kelvin
	AverageTemperature   Kelvin
	Insolation           float64
	DominantHeatSourceID string
	Albedo               float64
	CarbonDioxide        Atmosphere
	Class                string
	Trace                Trace
}

// Geophysics stores compact physical activity values for a world.
type Geophysics struct {
	Activity       string
	Volcanism      string
	Tectonics      string
	MagneticField  float64
	EscapeVelocity float64
	Trace          Trace
}

// Biosphere stores life and habitability classifications.
type Biosphere struct {
	Present           bool
	Complexity        string
	Habitability      string
	HabitabilityScore float64
	Trace             Trace
}

// World stores surface conditions for one planet.
type World struct {
	ID             string
	Name           string
	Planet         Planet
	Primary        Star
	HeatSources    []HeatSource
	Sky            []SkyObject
	OrbitalPeriod  Year
	RotationPeriod Hour
	Obliquity      float64
	LocalDay       Hour
	LocalYear      Year
	Atmosphere     Atmosphere
	Hydrosphere    Hydrosphere
	Climate        Climate
	Geophysics     Geophysics
	Biosphere      Biosphere
	Trace          Trace
}

// HydrosphereInput lets callers pin hydrosphere values.
type HydrosphereInput struct {
	Coverage    float64
	HasCoverage bool
	State       string
	HasState    bool
}

// ClimateInput lets callers pin climate values.
type ClimateInput struct {
	BlackbodyTemperature Kelvin
	HasBlackbody         bool
	AverageTemperature   Kelvin
	HasAverage           bool
	Albedo               float64
	HasAlbedo            bool
	CarbonDioxide        Atmosphere
	HasCarbonDioxide     bool
	Class                string
	HasClass             bool
}

// GeophysicsInput lets callers pin geophysical values.
type GeophysicsInput struct {
	Activity       string
	HasActivity    bool
	Volcanism      string
	HasVolcanism   bool
	Tectonics      string
	HasTectonics   bool
	MagneticField  float64
	HasMagnetic    bool
	EscapeVelocity float64
	HasEscape      bool
}

// BiosphereInput lets callers pin biosphere values.
type BiosphereInput struct {
	Present           bool
	HasPresent        bool
	Complexity        string
	HasComplexity     bool
	Habitability      string
	HasHabitability   bool
	HabitabilityScore float64
	HasScore          bool
}

// WorldInput configures deterministic surface-condition generation.
type WorldInput struct {
	PlanetarySystem PlanetarySystem
	Planet          Planet
	Primary         Star
	HeatSources     []HeatSource
	OrbitalPeriod   Year
	HasOrbital      bool
	RotationPeriod  Hour
	HasRotation     bool
	Obliquity       float64
	HasObliquity    bool
	Atmosphere      Atmosphere
	HasAtmosphere   bool
	Hydrosphere     HydrosphereInput
	Climate         ClimateInput
	Geophysics      GeophysicsInput
	Biosphere       BiosphereInput
}

// NewWorld builds deterministic surface conditions for a planet.
func NewWorld(input WorldInput, random *prng.PRNG) World {
	if random == nil {
		random = prng.NewFromSeed(0, 0)
	}

	planet := input.Planet
	if planet.ID == "" {
		planet = firstSurfacePlanet(input.PlanetarySystem)
	}
	primary := input.Primary
	if primary.Mass == 0 {
		primary = primaryStar(input.PlanetarySystem.StarSystem, input.PlanetarySystem.PrimaryID)
	}

	world := World{
		ID:          planet.ID,
		Name:        planet.Name,
		Planet:      planet,
		Primary:     primary,
		HeatSources: append([]HeatSource(nil), input.HeatSources...),
	}
	if world.ID == "" {
		world.ID = "W1"
	}
	if world.Name == "" {
		world.Name = world.ID
	}
	world.Trace.Add(TraceEntry{Step: "world.surface-conditions"})

	world.OrbitalPeriod = input.OrbitalPeriod
	if !input.HasOrbital {
		world.OrbitalPeriod = planet.Orbit.Period
		if world.OrbitalPeriod <= 0 {
			world.OrbitalPeriod = orbitalPeriod(planet.Orbit.SemiMajorAxis, primary.Mass)
		}
	}
	world.Trace.Add(TraceEntry{Step: "world.orbital-period"})

	world.RotationPeriod = input.RotationPeriod
	if !input.HasRotation {
		world.RotationPeriod = randomRotationPeriod(planet, random)
	}
	world.Trace.Add(TraceEntry{Step: "world.rotation-period"})

	world.Obliquity = input.Obliquity
	if !input.HasObliquity {
		world.Obliquity = randomObliquity(random)
	}
	world.Trace.Add(TraceEntry{Step: "world.obliquity"})

	world.LocalDay = world.RotationPeriod
	world.LocalYear = world.OrbitalPeriod
	world.Trace.Add(TraceEntry{Step: "world.local-calendar"})

	if len(world.HeatSources) == 0 {
		world.HeatSources = []HeatSource{HeatSourceFromStar(input.PlanetarySystem.PrimaryID, primary, planet.Orbit.SemiMajorAxis)}
	}

	world.Hydrosphere = buildHydrosphere(input.Hydrosphere, planet, random)
	world.Climate = buildClimate(input.Climate, planet, primary, world.HeatSources, world.Hydrosphere, random)
	world.Geophysics = buildGeophysics(input.Geophysics, planet, world, random)
	world.Sky, _ = AlienSkies(world.HeatSources)

	world.Atmosphere = input.Atmosphere
	if !input.HasAtmosphere {
		world.Atmosphere = defaultAtmosphere(planet, world.Geophysics, world.Climate, random)
	}
	world.Trace.Add(TraceEntry{Step: "world.early-atmosphere"})
	world.Trace.Add(TraceEntry{Step: "world.finalize-atmosphere"})

	world.Climate.AverageTemperature = finalizeAverageTemperature(input.Climate, world.Climate, world.Atmosphere, world.Hydrosphere)
	world.Climate.Class = finalizeClimateClass(input.Climate, world.Climate.AverageTemperature)
	world.Climate.Trace.Add(TraceEntry{Step: "world.average-surface-temperature"})
	world.Biosphere = buildBiosphere(input.Biosphere, planet, world.Hydrosphere, world.Climate, world.Atmosphere, random)

	return world
}

func buildHydrosphere(input HydrosphereInput, planet Planet, random *prng.PRNG) Hydrosphere {
	coverage := input.Coverage
	if !input.HasCoverage {
		coverage = defaultWaterCoverage(planet, random)
	}
	state := input.State
	if !input.HasState {
		state = hydrosphereState(coverage)
	}
	hydrosphere := Hydrosphere{
		Coverage: clampFloat(coverage, 0, 1),
		State:    state,
	}
	hydrosphere.Trace.Add(TraceEntry{Step: "world.water"})
	return hydrosphere
}

func buildClimate(input ClimateInput, planet Planet, primary Star, heatSources []HeatSource, hydrosphere Hydrosphere, random *prng.PRNG) Climate {
	albedo := input.Albedo
	if !input.HasAlbedo {
		albedo = defaultAlbedo(planet, hydrosphere, random)
	}
	blackbody := input.BlackbodyTemperature
	insolation := 0.0
	dominantSourceID := ""
	if !input.HasBlackbody {
		if combined, err := InsolationFromHeatSources(heatSources, albedo); err == nil {
			blackbody = combined.BlackbodyTemperature
			insolation = combined.Flux
			dominantSourceID = combined.DominantSourceID
		} else {
			blackbody = blackbodyTemperature(primary.Luminosity, planet.Orbit.SemiMajorAxis, albedo)
		}
	}
	carbonDioxide := input.CarbonDioxide
	if !input.HasCarbonDioxide {
		carbonDioxide = defaultCarbonDioxide(planet, random)
	}
	average := input.AverageTemperature
	if !input.HasAverage {
		average = Kelvin(0)
	}
	class := input.Class
	if !input.HasClass {
		class = ""
	}

	climate := Climate{
		BlackbodyTemperature: blackbody,
		AverageTemperature:   average,
		Insolation:           insolation,
		DominantHeatSourceID: dominantSourceID,
		Albedo:               clampFloat(albedo, 0, 0.95),
		CarbonDioxide:        carbonDioxide,
		Class:                class,
	}
	climate.Trace.Add(TraceEntry{Step: "world.blackbody-temperature"})
	climate.Trace.Add(TraceEntry{Step: "world.albedo"})
	climate.Trace.Add(TraceEntry{Step: "world.carbon-dioxide"})
	return climate
}

func buildGeophysics(input GeophysicsInput, planet Planet, world World, random *prng.PRNG) Geophysics {
	escape := input.EscapeVelocity
	if !input.HasEscape {
		escape = escapeVelocityEarthScale(planet)
	}
	activityScore := float64(planet.Mass)*0.6 + float64(world.Primary.Mass)*0.2 + random.Float64()*0.4
	activity := input.Activity
	if !input.HasActivity {
		activity = activityClass(activityScore)
	}
	volcanism := input.Volcanism
	if !input.HasVolcanism {
		volcanism = activity
	}
	tectonics := input.Tectonics
	if !input.HasTectonics {
		tectonics = activity
	}
	magnetic := input.MagneticField
	if !input.HasMagnetic {
		magnetic = defaultMagneticField(planet, world.RotationPeriod, activityScore)
	}
	geophysics := Geophysics{
		Activity:       activity,
		Volcanism:      volcanism,
		Tectonics:      tectonics,
		MagneticField:  magnetic,
		EscapeVelocity: escape,
	}
	geophysics.Trace.Add(TraceEntry{Step: "world.geophysics"})
	geophysics.Trace.Add(TraceEntry{Step: "world.magnetic-field"})
	return geophysics
}

func buildBiosphere(input BiosphereInput, planet Planet, hydrosphere Hydrosphere, climate Climate, atmosphere Atmosphere, random *prng.PRNG) Biosphere {
	score := input.HabitabilityScore
	if !input.HasScore {
		score = habitabilityScore(planet, hydrosphere, climate, atmosphere)
	}
	present := input.Present
	if !input.HasPresent {
		present = score >= 0.55 && random.Float64() < score
	}
	complexity := input.Complexity
	if !input.HasComplexity {
		complexity = biosphereComplexity(present, score)
	}
	habitability := input.Habitability
	if !input.HasHabitability {
		habitability = habitabilityClass(score)
	}
	biosphere := Biosphere{
		Present:           present,
		Complexity:        complexity,
		Habitability:      habitability,
		HabitabilityScore: clampFloat(score, 0, 1),
	}
	biosphere.Trace.Add(TraceEntry{Step: "world.presence-of-life"})
	return biosphere
}

func finalizeAverageTemperature(input ClimateInput, climate Climate, atmosphere Atmosphere, hydrosphere Hydrosphere) Kelvin {
	if input.HasAverage {
		return input.AverageTemperature
	}
	greenhouse := 1 + clampFloat(float64(atmosphere), 0, 10)*0.08 + clampFloat(float64(climate.CarbonDioxide), 0, 5)*0.03
	waterModeration := 1 - hydrosphere.Coverage*0.03
	return Kelvin(float64(climate.BlackbodyTemperature) * greenhouse * waterModeration)
}

func finalizeClimateClass(input ClimateInput, temperature Kelvin) string {
	if input.HasClass {
		return input.Class
	}
	switch {
	case temperature < 240:
		return "frozen"
	case temperature < 273:
		return "cold"
	case temperature < 305:
		return "temperate"
	case temperature < 340:
		return "warm"
	default:
		return "hot"
	}
}

func firstSurfacePlanet(system PlanetarySystem) Planet {
	for _, planet := range system.Planets {
		if planet.Kind != PlanetKindGasGiant {
			return planet
		}
	}
	if len(system.Planets) != 0 {
		return system.Planets[0]
	}
	return Planet{
		ID:      "P1",
		Name:    "P1",
		Kind:    PlanetKindRocky,
		Orbit:   Orbit{SemiMajorAxis: 1, Period: 1},
		Mass:    1,
		Radius:  1,
		Density: EarthMeanDensityGramsPerCubicCentimeter,
		Gravity: 1,
	}
}

func randomRotationPeriod(planet Planet, random *prng.PRNG) Hour {
	if planet.Kind == PlanetKindGasGiant {
		return Hour(8 + random.Float64()*12)
	}
	return Hour(12 + random.Float64()*60)
}

func randomObliquity(random *prng.PRNG) float64 {
	return random.Float64() * 45
}

func defaultWaterCoverage(planet Planet, random *prng.PRNG) float64 {
	switch planet.Kind {
	case PlanetKindRocky:
		return clampFloat(0.15+random.Float64()*0.75, 0, 1)
	case PlanetKindIce:
		return clampFloat(0.35+random.Float64()*0.6, 0, 1)
	case PlanetKindDwarf:
		return clampFloat(random.Float64()*0.25, 0, 1)
	default:
		return 0
	}
}

func hydrosphereState(coverage float64) string {
	switch {
	case coverage <= 0.01:
		return "dry"
	case coverage < 0.4:
		return "partial"
	case coverage < 0.85:
		return "wet"
	default:
		return "ocean"
	}
}

func defaultAlbedo(planet Planet, hydrosphere Hydrosphere, random *prng.PRNG) float64 {
	base := 0.28 + hydrosphere.Coverage*0.12 + random.Float64()*0.08
	if planet.Kind == PlanetKindIce {
		base += 0.2
	}
	if planet.Kind == PlanetKindDwarf {
		base += 0.1
	}
	return clampFloat(base, 0.05, 0.85)
}

func blackbodyTemperature(luminosity SolarLuminosity, axis AstronomicalUnit, albedo float64) Kelvin {
	if axis <= 0 {
		axis = 1
	}
	luminosity = SolarLuminosity(math.Max(float64(luminosity), 0.01))
	return Kelvin(278.5 * math.Pow(float64(luminosity), 0.25) * math.Pow(1-albedo, 0.25) / math.Sqrt(float64(axis)))
}

func defaultCarbonDioxide(planet Planet, random *prng.PRNG) Atmosphere {
	if planet.Kind == PlanetKindGasGiant {
		return 0
	}
	return Atmosphere(0.0002 + random.Float64()*0.02)
}

func defaultAtmosphere(planet Planet, geophysics Geophysics, climate Climate, random *prng.PRNG) Atmosphere {
	if planet.Kind == PlanetKindGasGiant {
		return 100
	}
	base := float64(planet.Mass) * 0.35
	if geophysics.EscapeVelocity > 1 {
		base += 0.4
	}
	if climate.BlackbodyTemperature > 330 {
		base *= 0.7
	}
	return Atmosphere(clampFloat(base*(0.75+random.Float64()*0.5), 0, 12))
}

func escapeVelocityEarthScale(planet Planet) float64 {
	if planet.Radius <= 0 {
		return 0
	}
	return math.Sqrt(float64(planet.Mass) / float64(planet.Radius))
}

func activityClass(score float64) string {
	switch {
	case score < 0.4:
		return "quiet"
	case score < 0.9:
		return "moderate"
	default:
		return "active"
	}
}

func defaultMagneticField(planet Planet, rotation Hour, activityScore float64) float64 {
	if rotation <= 0 {
		rotation = 24
	}
	return clampFloat(float64(planet.Mass)*activityScore*(24/float64(rotation)), 0, 5)
}

func habitabilityScore(planet Planet, hydrosphere Hydrosphere, climate Climate, atmosphere Atmosphere) float64 {
	if planet.Kind == PlanetKindGasGiant {
		return 0
	}
	score := 1.0
	temperature := float64(climate.AverageTemperature)
	if temperature == 0 {
		temperature = float64(climate.BlackbodyTemperature)
	}
	score -= math.Abs(temperature-288) / 120
	score -= math.Abs(hydrosphere.Coverage-0.6) * 0.6
	score -= math.Abs(float64(atmosphere)-1) * 0.12
	return clampFloat(score, 0, 1)
}

func biosphereComplexity(present bool, score float64) string {
	if !present {
		return "none"
	}
	if score > 0.82 {
		return "complex"
	}
	return "microbial"
}

func habitabilityClass(score float64) string {
	switch {
	case score >= 0.8:
		return "garden"
	case score >= 0.55:
		return "habitable"
	case score >= 0.25:
		return "marginal"
	default:
		return "hostile"
	}
}
