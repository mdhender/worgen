// Copyright (c) 2026 Michael D Henderson. All rights reserved.

package worgen_test

import (
	"encoding/json"
	"os"

	"github.com/mdhender/worgen"
	"github.com/mdhender/worgen/prng"
)

func ExampleNewStarMap() {
	random := prng.NewFromSeed(1, 2)
	starMap := worgen.NewStarMap(worgen.StarMapInput{
		Synthetic: worgen.SyntheticStarPopulation{
			Enabled: true,
			Volume:  worgen.SphereVolume{Radius: 8},
			Count:   12,
		},
	}, random)
	_ = starMap
}

func ExampleNewStarSystem() {
	random := prng.NewFromSeed(3, 4)
	system := worgen.NewStarSystem(worgen.StarSystemInput{
		Name:           "Example",
		ComponentCount: 1,
	}, random)
	_ = system
}

func ExampleNewWorld() {
	random := prng.NewFromSeed(5, 6)
	starSystem := worgen.NewStarSystem(worgen.StarSystemInput{ComponentCount: 1}, random.Split())
	planetary := worgen.NewPlanetarySystem(worgen.PlanetarySystemInput{
		StarSystem:  starSystem,
		PlanetCount: 1,
	}, random.Split())
	world := worgen.NewWorld(worgen.WorldInput{
		PlanetarySystem: planetary,
		Biosphere: worgen.BiosphereInput{
			Present: true, HasPresent: true,
			Habitability: "garden", HasHabitability: true,
		},
	}, random.Split())
	_ = world
}

func Example_jsonExport() {
	random := prng.NewFromSeed(7, 8)
	starSystem := worgen.NewStarSystem(worgen.StarSystemInput{ComponentCount: 1}, random.Split())
	planetary := worgen.NewPlanetarySystem(worgen.PlanetarySystemInput{
		StarSystem:  starSystem,
		PlanetCount: 1,
	}, random.Split())
	world := worgen.NewWorld(worgen.WorldInput{PlanetarySystem: planetary}, random.Split())

	encoder := json.NewEncoder(os.Stdout)
	_ = encoder.Encode(world)
}
