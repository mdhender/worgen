// Copyright (c) 2026 Michael D Henderson. All rights reserved.

package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/mdhender/worgen"
	"github.com/mdhender/worgen/prng"
)

const schemaVersion = "worgen.export.v1"

type commandOptions struct {
	kind       string
	format     string
	seed1      uint64
	seed2      uint64
	name       string
	components int
	planets    int
	satellites bool
	mapStars   int
	mapRadius  float64
	pretty     bool
}

type exportDocument struct {
	Schema          string                  `json:"schema"`
	Kind            string                  `json:"kind"`
	Seed1           uint64                  `json:"seed1"`
	Seed2           uint64                  `json:"seed2"`
	StarMap         *worgen.StarMap         `json:"star_map,omitempty"`
	StarSystem      *worgen.StarSystem      `json:"star_system,omitempty"`
	PlanetarySystem *worgen.PlanetarySystem `json:"planetary_system,omitempty"`
	Worlds          []worgen.World          `json:"worlds,omitempty"`
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	options, err := parseOptions(args, stderr)
	if err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintf(stderr, "worgen: %v\n", err)
		}
		return 2
	}

	document, err := buildExport(options)
	if err != nil {
		fmt.Fprintf(stderr, "worgen: %v\n", err)
		return 1
	}

	switch options.format {
	case "json":
		if err := writeJSON(stdout, document, options.pretty); err != nil {
			fmt.Fprintf(stderr, "worgen: %v\n", err)
			return 1
		}
	case "text":
		writeText(stdout, document)
	default:
		fmt.Fprintf(stderr, "worgen: unsupported format %q\n", options.format)
		return 2
	}
	return 0
}

func parseOptions(args []string, stderr io.Writer) (commandOptions, error) {
	options := commandOptions{
		kind:       "full",
		format:     "json",
		name:       "Seeded System",
		components: 1,
		planets:    4,
		mapStars:   8,
		mapRadius:  10,
	}

	flags := flag.NewFlagSet("worgen", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.StringVar(&options.kind, "kind", options.kind, "output kind: map, system, planetary, world, or full")
	flags.StringVar(&options.format, "format", options.format, "output format: json or text")
	flags.Uint64Var(&options.seed1, "seed1", options.seed1, "first deterministic seed")
	flags.Uint64Var(&options.seed2, "seed2", options.seed2, "second deterministic seed")
	flags.StringVar(&options.name, "name", options.name, "generated star-system name")
	flags.IntVar(&options.components, "components", options.components, "stellar component count")
	flags.IntVar(&options.planets, "planets", options.planets, "planet count")
	flags.BoolVar(&options.satellites, "satellites", options.satellites, "generate natural satellites")
	flags.IntVar(&options.mapStars, "map-stars", options.mapStars, "synthetic star-map entry count")
	flags.Float64Var(&options.mapRadius, "map-radius", options.mapRadius, "synthetic star-map radius in light-years")
	flags.BoolVar(&options.pretty, "pretty", options.pretty, "pretty-print JSON output")

	if err := flags.Parse(args); err != nil {
		return commandOptions{}, err
	}
	if flags.NArg() != 0 {
		return commandOptions{}, fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	if options.components < 1 {
		return commandOptions{}, errors.New("components must be at least 1")
	}
	if options.planets < 0 {
		return commandOptions{}, errors.New("planets cannot be negative")
	}
	if options.mapStars < 0 {
		return commandOptions{}, errors.New("map-stars cannot be negative")
	}
	if options.mapRadius < 0 {
		return commandOptions{}, errors.New("map-radius cannot be negative")
	}
	return options, nil
}

func buildExport(options commandOptions) (exportDocument, error) {
	document := exportDocument{
		Schema: schemaVersion,
		Kind:   options.kind,
		Seed1:  options.seed1,
		Seed2:  options.seed2,
	}

	random := prng.NewFromSeed(options.seed1, options.seed2)
	switch options.kind {
	case "map":
		starMap := buildStarMap(options, random.Split())
		document.StarMap = &starMap
	case "system":
		starSystem := buildStarSystem(options, random.Split())
		document.StarSystem = &starSystem
	case "planetary":
		starSystem := buildStarSystem(options, random.Split())
		planetarySystem := buildPlanetarySystem(options, starSystem, random.Split())
		document.StarSystem = &starSystem
		document.PlanetarySystem = &planetarySystem
	case "world":
		starSystem := buildStarSystem(options, random.Split())
		planetarySystem := buildPlanetarySystem(withAtLeastOnePlanet(options), starSystem, random.Split())
		worlds := buildWorlds(planetarySystem, random.Split(), 1)
		document.StarSystem = &starSystem
		document.PlanetarySystem = &planetarySystem
		document.Worlds = worlds
	case "full":
		starMap := buildStarMap(options, random.Split())
		starSystem := buildStarSystem(options, random.Split())
		planetarySystem := buildPlanetarySystem(options, starSystem, random.Split())
		worlds := buildWorlds(planetarySystem, random.Split(), len(planetarySystem.Planets))
		document.StarMap = &starMap
		document.StarSystem = &starSystem
		document.PlanetarySystem = &planetarySystem
		document.Worlds = worlds
	default:
		return exportDocument{}, fmt.Errorf("unsupported kind %q", options.kind)
	}
	return document, nil
}

func buildStarMap(options commandOptions, random *prng.PRNG) worgen.StarMap {
	return worgen.NewStarMap(worgen.StarMapInput{
		Synthetic: worgen.SyntheticStarPopulation{
			Enabled:  options.mapStars > 0,
			Volume:   worgen.SphereVolume{Radius: worgen.LightYear(options.mapRadius)},
			Count:    options.mapStars,
			IDPrefix: "SYN",
		},
	}, random)
}

func buildStarSystem(options commandOptions, random *prng.PRNG) worgen.StarSystem {
	return worgen.NewStarSystem(worgen.StarSystemInput{
		Name:           options.name,
		ComponentCount: options.components,
	}, random)
}

func buildPlanetarySystem(options commandOptions, starSystem worgen.StarSystem, random *prng.PRNG) worgen.PlanetarySystem {
	return worgen.NewPlanetarySystem(worgen.PlanetarySystemInput{
		StarSystem:         starSystem,
		PlanetCount:        options.planets,
		GenerateSatellites: options.satellites,
	}, random)
}

func buildWorlds(system worgen.PlanetarySystem, random *prng.PRNG, limit int) []worgen.World {
	if limit <= 0 || len(system.Planets) == 0 {
		return nil
	}
	if limit > len(system.Planets) {
		limit = len(system.Planets)
	}

	worlds := make([]worgen.World, limit)
	for i := 0; i < limit; i++ {
		worlds[i] = worgen.NewWorld(worgen.WorldInput{
			PlanetarySystem: system,
			Planet:          system.Planets[i],
		}, random.Split())
	}
	return worlds
}

func withAtLeastOnePlanet(options commandOptions) commandOptions {
	if options.planets < 1 {
		options.planets = 1
	}
	return options
}

func writeJSON(writer io.Writer, document exportDocument, pretty bool) error {
	encoder := json.NewEncoder(writer)
	if pretty {
		encoder.SetIndent("", "  ")
	}
	return encoder.Encode(document)
}

func writeText(writer io.Writer, document exportDocument) {
	fmt.Fprintf(writer, "worgen %s\n", document.Schema)
	fmt.Fprintf(writer, "kind: %s\n", document.Kind)
	fmt.Fprintf(writer, "seed: %d %d\n", document.Seed1, document.Seed2)
	if document.StarMap != nil {
		fmt.Fprintf(writer, "star map: %d entries\n", len(document.StarMap.Stars))
	}
	if document.StarSystem != nil {
		fmt.Fprintf(writer, "star system: %s (%d components)\n", document.StarSystem.Name, len(document.StarSystem.Components))
	}
	if document.PlanetarySystem != nil {
		fmt.Fprintf(writer, "planetary system: %d planets\n", len(document.PlanetarySystem.Planets))
	}
	if len(document.Worlds) > 0 {
		fmt.Fprintf(writer, "worlds: %d\n", len(document.Worlds))
	}
}
