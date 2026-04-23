// Copyright (c) 2026 Michael D Henderson. All rights reserved.

package worgen

import (
	"errors"
	"fmt"
	"math"
)

// ErrUnsupportedSpecialCase identifies special-case inputs this package does not model yet.
var ErrUnsupportedSpecialCase = errors.New("unsupported special case")

// HeatSource describes one luminous body as seen from a world.
type HeatSource struct {
	ID          string
	Name        string
	Luminosity  SolarLuminosity
	Radius      SolarRadius
	Temperature Kelvin
	Distance    AstronomicalUnit
	Trace       Trace
}

// Insolation stores combined irradiance in Earth-relative units.
type Insolation struct {
	Flux                 float64
	BlackbodyTemperature Kelvin
	DominantSourceID     string
	Trace                Trace
}

// SkyObject stores apparent sky values for one heat source.
type SkyObject struct {
	ID                     string
	Name                   string
	AngularDiameterDegrees float64
	Brightness             float64
	Color                  string
	Trace                  Trace
}

// SpecialFeatureKind labels compact non-planetary system features.
type SpecialFeatureKind string

const (
	SpecialFeatureAsteroidBelt  SpecialFeatureKind = "asteroid-belt"
	SpecialFeatureCometaryCloud SpecialFeatureKind = "cometary-cloud"
	SpecialFeatureKuiperBelt    SpecialFeatureKind = "kuiper-belt"
	SpecialFeatureOortCloud     SpecialFeatureKind = "oort-cloud"
	SpecialFeatureTrojanGroup   SpecialFeatureKind = "trojan-group"
	SpecialFeatureRoguePlanet   SpecialFeatureKind = "rogue-planet"
)

// SpecialFeature stores compact game-facing belts, clouds, and co-orbital groups.
type SpecialFeature struct {
	ID               string
	Name             string
	Kind             SpecialFeatureKind
	InnerLimit       AstronomicalUnit
	OuterLimit       AstronomicalUnit
	AssociatedBodyID string
	Mass             EarthMass
	Trace            Trace
}

// SpecialFeatureInput lets callers build and validate special system features.
type SpecialFeatureInput struct {
	ID               string
	Name             string
	Kind             SpecialFeatureKind
	InnerLimit       AstronomicalUnit
	OuterLimit       AstronomicalUnit
	AssociatedBodyID string
	Mass             EarthMass
}

// UnusualStarKind identifies special stellar branches with explicit support boundaries.
type UnusualStarKind string

const (
	UnusualStarGiant       UnusualStarKind = "giant"
	UnusualStarWhiteDwarf  UnusualStarKind = "white-dwarf"
	UnusualStarBrownDwarf  UnusualStarKind = "brown-dwarf"
	UnusualStarNeutronStar UnusualStarKind = "neutron-star"
	UnusualStarBlackHole   UnusualStarKind = "black-hole"
	UnusualStarFlare       UnusualStarKind = "flare-star"
	UnusualStarMassive     UnusualStarKind = "massive-star"
)

// HeatSourceFromStar creates a heat source from a star and observer distance.
func HeatSourceFromStar(id string, star Star, distance AstronomicalUnit) HeatSource {
	if id == "" {
		id = "star"
	}
	source := HeatSource{
		ID:          id,
		Name:        id,
		Luminosity:  star.Luminosity,
		Radius:      star.Radius,
		Temperature: star.Temperature,
		Distance:    distance,
	}
	source.Trace.Add(TraceEntry{Step: "special.multiple-heat-sources"})
	return source
}

// NewSpecialFeature validates and normalizes one special system feature.
func NewSpecialFeature(input SpecialFeatureInput) (SpecialFeature, error) {
	if input.Kind == "" {
		return SpecialFeature{}, fmt.Errorf("%w: special feature kind is required", ErrUnsupportedSpecialCase)
	}
	if input.Kind == SpecialFeatureRoguePlanet {
		return SpecialFeature{}, fmt.Errorf("%w: rogue planets are not modeled as bound system features", ErrUnsupportedSpecialCase)
	}
	if !supportedSpecialFeatureKind(input.Kind) {
		return SpecialFeature{}, fmt.Errorf("%w: special feature kind %q", ErrUnsupportedSpecialCase, input.Kind)
	}
	if input.InnerLimit <= 0 {
		return SpecialFeature{}, fmt.Errorf("%w: special feature %q inner limit must be positive", ErrUnsupportedSpecialCase, input.Kind)
	}
	if input.OuterLimit < input.InnerLimit {
		return SpecialFeature{}, fmt.Errorf("%w: special feature %q outer limit must be at least inner limit", ErrUnsupportedSpecialCase, input.Kind)
	}
	if input.Kind == SpecialFeatureTrojanGroup && input.AssociatedBodyID == "" {
		return SpecialFeature{}, fmt.Errorf("%w: trojan groups require an associated body", ErrUnsupportedSpecialCase)
	}
	if input.Mass < 0 {
		return SpecialFeature{}, fmt.Errorf("%w: special feature %q mass cannot be negative", ErrUnsupportedSpecialCase, input.Kind)
	}

	feature := SpecialFeature{
		ID:               input.ID,
		Name:             input.Name,
		Kind:             input.Kind,
		InnerLimit:       input.InnerLimit,
		OuterLimit:       input.OuterLimit,
		AssociatedBodyID: input.AssociatedBodyID,
		Mass:             input.Mass,
	}
	if feature.ID == "" {
		feature.ID = string(feature.Kind)
	}
	if feature.Name == "" {
		feature.Name = feature.ID
	}
	feature.Trace.Add(TraceEntry{Step: "special.planetary-features"})
	return feature, nil
}

// NewSpecialFeatures validates and normalizes a list of special system features.
func NewSpecialFeatures(inputs []SpecialFeatureInput) ([]SpecialFeature, error) {
	features := make([]SpecialFeature, len(inputs))
	for i, input := range inputs {
		feature, err := NewSpecialFeature(input)
		if err != nil {
			return nil, err
		}
		features[i] = feature
	}
	return features, nil
}

// InsolationFromHeatSources combines one or more luminous sources.
func InsolationFromHeatSources(sources []HeatSource, albedo float64) (Insolation, error) {
	if len(sources) == 0 {
		return Insolation{}, fmt.Errorf("%w: at least one heat source is required", ErrUnsupportedSpecialCase)
	}

	insolation := Insolation{}
	albedo = clampFloat(albedo, 0, 0.95)
	dominantFlux := 0.0
	for i, source := range sources {
		if source.ID == "" {
			source.ID = fmt.Sprintf("source-%d", i+1)
		}
		if source.Luminosity <= 0 {
			return Insolation{}, fmt.Errorf("%w: heat source %q luminosity must be positive", ErrUnsupportedSpecialCase, source.ID)
		}
		if source.Distance <= 0 {
			return Insolation{}, fmt.Errorf("%w: heat source %q distance must be positive", ErrUnsupportedSpecialCase, source.ID)
		}
		flux := float64(source.Luminosity) / math.Pow(float64(source.Distance), 2)
		insolation.Flux += flux
		if flux > dominantFlux {
			dominantFlux = flux
			insolation.DominantSourceID = source.ID
		}
	}
	insolation.BlackbodyTemperature = Kelvin(278.5 * math.Pow(insolation.Flux*(1-albedo), 0.25))
	insolation.Trace.Add(TraceEntry{Step: "special.multiple-heat-sources"})
	return insolation, nil
}

// ValidateUnusualStarSupport returns nil for unusual-star branches with foundation support.
func ValidateUnusualStarSupport(kind UnusualStarKind) error {
	switch kind {
	case UnusualStarGiant, UnusualStarWhiteDwarf:
		return nil
	case UnusualStarBrownDwarf, UnusualStarNeutronStar, UnusualStarBlackHole, UnusualStarFlare, UnusualStarMassive:
		return fmt.Errorf("%w: unusual star kind %q", ErrUnsupportedSpecialCase, kind)
	default:
		return fmt.Errorf("%w: unusual star kind %q", ErrUnsupportedSpecialCase, kind)
	}
}

// AlienSkies returns apparent sky values for each supplied heat source.
func AlienSkies(sources []HeatSource) ([]SkyObject, error) {
	if len(sources) == 0 {
		return nil, fmt.Errorf("%w: at least one heat source is required", ErrUnsupportedSpecialCase)
	}

	skies := make([]SkyObject, len(sources))
	for i, source := range sources {
		sky, err := AlienSky(source)
		if err != nil {
			return nil, err
		}
		skies[i] = sky
	}
	return skies, nil
}

// AlienSky returns apparent sky values for one heat source.
func AlienSky(source HeatSource) (SkyObject, error) {
	if source.ID == "" {
		source.ID = "source"
	}
	if source.Luminosity <= 0 {
		return SkyObject{}, fmt.Errorf("%w: heat source %q luminosity must be positive", ErrUnsupportedSpecialCase, source.ID)
	}
	if source.Distance <= 0 {
		return SkyObject{}, fmt.Errorf("%w: heat source %q distance must be positive", ErrUnsupportedSpecialCase, source.ID)
	}
	if source.Radius < 0 {
		return SkyObject{}, fmt.Errorf("%w: heat source %q radius cannot be negative", ErrUnsupportedSpecialCase, source.ID)
	}

	sky := SkyObject{
		ID:         source.ID,
		Name:       source.Name,
		Brightness: float64(source.Luminosity) / math.Pow(float64(source.Distance), 2),
		Color:      skyColor(source.Temperature),
	}
	if sky.Name == "" {
		sky.Name = sky.ID
	}
	if source.Radius > 0 {
		radiusKm := source.Radius.Kilometers()
		distanceKm := source.Distance.Kilometers()
		sky.AngularDiameterDegrees = 2 * math.Atan(radiusKm/distanceKm) * 180 / math.Pi
	}
	sky.Trace.Add(TraceEntry{Step: "special.alien-skies"})
	return sky, nil
}

func supportedSpecialFeatureKind(kind SpecialFeatureKind) bool {
	switch kind {
	case SpecialFeatureAsteroidBelt, SpecialFeatureCometaryCloud, SpecialFeatureKuiperBelt, SpecialFeatureOortCloud, SpecialFeatureTrojanGroup:
		return true
	default:
		return false
	}
}

func skyColor(temperature Kelvin) string {
	switch {
	case temperature <= 0:
		return "unknown"
	case temperature < 3_700:
		return "red-orange"
	case temperature < 5_200:
		return "orange"
	case temperature < 6_000:
		return "yellow-white"
	case temperature < 7_500:
		return "white"
	case temperature < 10_000:
		return "blue-white"
	default:
		return "blue"
	}
}
