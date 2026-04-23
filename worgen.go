// Package worgen provides deterministic world-generation data structures for games.
package worgen

import "math/rand"

// Options configures a Generator.
type Options struct {
	Seed int64
}

// Generator produces deterministic generated output.
type Generator struct {
	seed   int64
	random *rand.Rand
}

// NewGenerator creates a generator using the supplied options.
func NewGenerator(options Options) *Generator {
	return &Generator{
		seed:   options.Seed,
		random: rand.New(rand.NewSource(options.Seed)),
	}
}

// Input contains caller-supplied controls for generation.
//
// Fields are intentionally sparse until the corresponding generator stages are implemented.
type Input struct{}

// Output is the top-level exported result produced by the generator.
//
// The struct is expected to grow as generation stages are translated.
type Output struct {
	Seed     int64
	Sequence int64
}

// Generate runs the current generator pipeline.
func (g *Generator) Generate(input Input) Output {
	_ = input

	return Output{
		Seed:     g.seed,
		Sequence: g.random.Int63(),
	}
}
