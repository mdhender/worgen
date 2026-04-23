// Copyright (c) 2026 Michael D Henderson. All rights reserved.

package worgen

import (
	"fmt"
	"math"

	"github.com/mdhender/worgen/prng"
)

const (
	DefaultStellarAgeYears = 5_000_000_000
)

// StellarEvolutionStage is a compact lifecycle label for a star.
type StellarEvolutionStage string

const (
	StellarStageMainSequence StellarEvolutionStage = "main-sequence"
	StellarStageSubgiant     StellarEvolutionStage = "subgiant"
	StellarStageGiant        StellarEvolutionStage = "giant"
	StellarStageWhiteDwarf   StellarEvolutionStage = "white-dwarf"
)

// StellarClass stores a game-facing stellar classification.
type StellarClass struct {
	SpectralType    string
	LuminosityClass string
	Label           string
}

// Star stores physical values for one stellar body.
type Star struct {
	Mass        SolarMass
	Luminosity  SolarLuminosity
	Radius      SolarRadius
	Temperature Kelvin
	Class       StellarClass
	Stage       StellarEvolutionStage
	Trace       Trace
}

// StellarOrbit describes a companion relationship inside a star system.
type StellarOrbit struct {
	PrimaryID     string
	CompanionID   string
	SemiMajorAxis AstronomicalUnit
	Eccentricity  float64
	Period        Year
	Trace         Trace
}

// StellarComponent is a named star and its optional relationship to a primary.
type StellarComponent struct {
	ID       string
	Star     Star
	Orbit    StellarOrbit
	HasOrbit bool
	Trace    Trace
}

// StellarComponentInput lets callers fix component values when known.
type StellarComponentInput struct {
	ID       string
	Mass     SolarMass
	HasMass  bool
	Orbit    StellarOrbit
	HasOrbit bool
}

// StarSystemInput configures fixed or deterministic stellar-system generation.
type StarSystemInput struct {
	Name           string
	CatalogStar    CatalogStar
	Components     []StellarComponentInput
	ComponentCount int
	Age            Year
	HasAge         bool
	Metallicity    float64
	HasMetallicity bool
}

// StarSystem is the exported stellar-system result for simulations and games.
type StarSystem struct {
	Name        string
	Position    Vector3
	Identifiers []CatalogIdentifier
	Components  []StellarComponent
	Age         Year
	Metallicity float64
	Trace       Trace
}

// NewStarSystem builds a deterministic stellar system from fixed inputs and generation fallbacks.
func NewStarSystem(input StarSystemInput, random *prng.PRNG) StarSystem {
	if random == nil {
		random = prng.NewFromSeed(0, 0)
	}

	system := StarSystem{
		Name:        input.Name,
		Position:    input.CatalogStar.Position,
		Identifiers: append([]CatalogIdentifier(nil), input.CatalogStar.Identifiers...),
		Age:         input.Age,
		Metallicity: input.Metallicity,
	}
	system.Trace.Add(TraceEntry{Step: "stellar.system"})

	if system.Name == "" {
		system.Name = input.CatalogStar.Name
	}
	if system.Name == "" {
		system.Name = "Unnamed Star System"
	}
	if !input.HasAge {
		system.Age = randomStellarAge(random)
	}
	system.Trace.Add(TraceEntry{Step: "stellar.system-age"})
	if !input.HasMetallicity {
		system.Metallicity = randomStellarMetallicity(random)
	}
	system.Trace.Add(TraceEntry{Step: "stellar.metallicity"})

	componentInputs := input.Components
	if len(componentInputs) == 0 {
		count := input.ComponentCount
		if count <= 0 {
			count = randomComponentCount(random)
		}
		componentInputs = make([]StellarComponentInput, clampInt(count, 1, 4))
	}
	system.Trace.Add(TraceEntry{Step: "stellar.multiplicity"})

	system.Components = make([]StellarComponent, len(componentInputs))
	primaryMass := SolarMass(1)
	primaryID := componentID(0)
	for i, componentInput := range componentInputs {
		mass := componentInput.Mass
		if !componentInput.HasMass {
			mass = randomStellarMass(random, i)
		}
		mass = normalizeStellarMass(mass)
		if i == 0 {
			primaryMass = mass
		}

		id := componentInput.ID
		if id == "" {
			id = componentID(i)
		}
		if i == 0 {
			primaryID = id
		}

		component := StellarComponent{
			ID:   id,
			Star: BuildStar(mass, system.Age),
		}
		component.Trace.Add(TraceEntry{Step: "stellar.component"})
		if i == 0 {
			component.Trace.Add(TraceEntry{Step: "stellar.primary-mass"})
		} else {
			component.Trace.Add(TraceEntry{Step: "stellar.companion-mass"})
		}

		if i > 0 || componentInput.HasOrbit {
			component.Orbit = componentInput.Orbit
			if !componentInput.HasOrbit {
				component.Orbit = randomStellarOrbit(random, primaryMass, mass, primaryID, id, i)
			}
			component.HasOrbit = true
		}

		system.Components[i] = component
	}

	return system
}

// BuildStar derives commonly used stellar values from mass and age.
func BuildStar(mass SolarMass, age Year) Star {
	mass = normalizeStellarMass(mass)
	if age <= 0 {
		age = DefaultStellarAgeYears
	}

	m := float64(mass)
	stage := classifyEvolutionStage(mass, age)
	luminosity := SolarLuminosity(math.Pow(m, 3.5))
	radius := SolarRadius(math.Pow(m, 0.8))
	temperature := Kelvin(5772 * math.Pow(m, 0.505))

	if stage == StellarStageSubgiant {
		luminosity *= 2
		radius *= 2.5
		temperature *= 0.85
	} else if stage == StellarStageGiant {
		luminosity *= 12
		radius *= 10
		temperature *= 0.65
	} else if stage == StellarStageWhiteDwarf {
		luminosity = SolarLuminosity(0.01)
		radius = SolarRadius(0.012)
		temperature = Kelvin(9000)
	}

	star := Star{
		Mass:        mass,
		Luminosity:  luminosity,
		Radius:      radius,
		Temperature: temperature,
		Stage:       stage,
	}
	star.Class = ClassifyStar(temperature, stage)
	star.Trace.Add(TraceEntry{Step: "stellar.parameters"})
	star.Trace.Add(TraceEntry{Step: "stellar.evolution"})
	star.Trace.Add(TraceEntry{Step: "stellar.classification"})
	return star
}

// ClassifyStar assigns a compact spectral and luminosity class.
func ClassifyStar(temperature Kelvin, stage StellarEvolutionStage) StellarClass {
	spectral := "M"
	switch {
	case temperature >= 30_000:
		spectral = "O"
	case temperature >= 10_000:
		spectral = "B"
	case temperature >= 7_500:
		spectral = "A"
	case temperature >= 6_000:
		spectral = "F"
	case temperature >= 5_200:
		spectral = "G"
	case temperature >= 3_700:
		spectral = "K"
	}

	luminosityClass := "V"
	switch stage {
	case StellarStageSubgiant:
		luminosityClass = "IV"
	case StellarStageGiant:
		luminosityClass = "III"
	case StellarStageWhiteDwarf:
		luminosityClass = "D"
	}

	return StellarClass{
		SpectralType:    spectral,
		LuminosityClass: luminosityClass,
		Label:           spectral + luminosityClass,
	}
}

func classifyEvolutionStage(mass SolarMass, age Year) StellarEvolutionStage {
	mainSequenceYears := mainSequenceLifetimeYears(mass)
	if float64(age) <= mainSequenceYears {
		return StellarStageMainSequence
	}
	if float64(age) <= mainSequenceYears*1.1 {
		return StellarStageSubgiant
	}
	if float64(age) <= mainSequenceYears*1.25 {
		return StellarStageGiant
	}
	return StellarStageWhiteDwarf
}

func mainSequenceLifetimeYears(mass SolarMass) float64 {
	mass = normalizeStellarMass(mass)
	return 10_000_000_000 / math.Pow(float64(mass), 2.5)
}

func normalizeStellarMass(mass SolarMass) SolarMass {
	if mass <= 0 {
		return 1
	}
	return mass
}

func randomComponentCount(random *prng.PRNG) int {
	roll := random.D6(1)
	switch {
	case roll <= 3:
		return 1
	case roll <= 5:
		return 2
	default:
		return 3
	}
}

func randomStellarAge(random *prng.PRNG) Year {
	return Year(100_000_000 + random.Float64()*11_900_000_000)
}

func randomStellarMetallicity(random *prng.PRNG) float64 {
	return -1.0 + random.Float64()*1.5
}

func randomStellarMass(random *prng.PRNG, componentIndex int) SolarMass {
	maximum := 2.0
	if componentIndex > 0 {
		maximum = 1.2
	}
	return SolarMass(0.08 + math.Pow(random.Float64(), 2.2)*(maximum-0.08))
}

func randomStellarOrbit(random *prng.PRNG, primaryMass, companionMass SolarMass, primaryID, companionID string, componentIndex int) StellarOrbit {
	semiMajorAxis := AstronomicalUnit((2 + float64(componentIndex)*8) * (0.75 + random.Float64()))
	eccentricity := random.Float64() * 0.75
	period := Year(math.Sqrt(math.Pow(float64(semiMajorAxis), 3) / float64(primaryMass+companionMass)))

	orbit := StellarOrbit{
		PrimaryID:     primaryID,
		CompanionID:   companionID,
		SemiMajorAxis: semiMajorAxis,
		Eccentricity:  eccentricity,
		Period:        period,
	}
	orbit.Trace.Add(TraceEntry{Step: "stellar.orbital-parameters"})
	return orbit
}

func componentID(index int) string {
	if index < 26 {
		return string(rune('A' + index))
	}
	return fmt.Sprintf("C%d", index+1)
}

func clampInt(value, low, high int) int {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}
