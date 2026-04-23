// Package worgen provides deterministic world-generation data structures for games.
package worgen

import "github.com/mdhender/worgen/prng"

// Options configures a Generator.
type Options struct {
	Seed1 uint64
	Seed2 uint64
}

// Generator produces deterministic generated output.
type Generator struct {
	seed1  uint64
	seed2  uint64
	random *prng.PRNG
}

// NewGenerator creates a generator using the supplied options.
func NewGenerator(options Options) *Generator {
	return &Generator{
		seed1:  options.Seed1,
		seed2:  options.Seed2,
		random: prng.NewFromSeed(options.Seed1, options.Seed2),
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
	Seed1    uint64
	Seed2    uint64
	Sequence uint64
}

// Generate runs the current generator pipeline.
func (g *Generator) Generate(input Input) Output {
	_ = input

	return Output{
		Seed1:    g.seed1,
		Seed2:    g.seed2,
		Sequence: g.random.Uint64(),
	}
}
