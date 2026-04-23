// Copyright (c) 2026 Michael D Henderson. All rights reserved.

package prng

import (
	"encoding"
	"math/rand/v2"
)

var (
	_ encoding.BinaryMarshaler   = (*PRNG)(nil)
	_ encoding.BinaryUnmarshaler = (*PRNG)(nil)
)

type PRNG struct {
	r *rand.Rand
	p *rand.PCG
}

func NewFromSeed(s1, s2 uint64) *PRNG {
	return newFromPCG(rand.NewPCG(s1, s2))
}

func newFromPCG(source *rand.PCG) *PRNG {
	return &PRNG{
		r: rand.New(source),
		p: source,
	}
}

func (p *PRNG) MarshalBinary() ([]byte, error) {
	return p.p.MarshalBinary()
}

func (p *PRNG) UnmarshalBinary(data []byte) error {
	if p.p == nil {
		p.p = rand.NewPCG(0, 0)
	}
	if err := p.p.UnmarshalBinary(data); err != nil {
		return err
	}
	p.r = rand.New(p.p)
	return nil
}

func (p *PRNG) D4(n int) int {
	result := 0
	for ; n > 0; n-- {
		result += p.Roll(1, 4)
	}
	return result
}

func (p *PRNG) D6(n int) int {
	result := 0
	for ; n > 0; n-- {
		result += p.Roll(1, 6)
	}
	return result
}

func (p *PRNG) D8(n int) int {
	result := 0
	for ; n > 0; n-- {
		result += p.Roll(1, 8)
	}
	return result
}

func (p *PRNG) D10(n int) int {
	result := 0
	for ; n > 0; n-- {
		result += p.Roll(1, 10)
	}
	return result
}

func (p *PRNG) D12(n int) int {
	result := 0
	for ; n > 0; n-- {
		result += p.Roll(1, 12)
	}
	return result
}

func (p *PRNG) D20(n int) int {
	result := 0
	for ; n > 0; n-- {
		result += p.Roll(1, 20)
	}
	return result
}

func (p *PRNG) D100(n int) int {
	result := 0
	for ; n > 0; n-- {
		result += p.Roll(1, 100)
	}
	return result
}

func (p *PRNG) Percentile() float64 {
	return float64(p.D100(1)) / 100.0
}

func (p *PRNG) Float64() float64 {
	return p.r.Float64()
}

func (p *PRNG) Uint64() uint64 {
	return p.r.Uint64()
}

func (p *PRNG) Shuffle(n int, swap func(i, j int)) {
	p.r.Shuffle(n, swap)
}

func (p *PRNG) Split() *PRNG {
	s1, s2 := p.r.Uint64(), p.r.Uint64()
	return NewFromSeed(s1, s2)
}

func (p *PRNG) Vary5Percent(x int) float64 {
	return float64(x) * (0.93 + float64(p.D6(2))/100.0)
}

func (p *PRNG) Vary10Percent(x int) float64 {
	return float64(x) * (0.86 + float64(p.D6(4))/100.0)
}

// Roll returns a uniformly distributed random integer in the range [low, high] (inclusive on both ends).
// intentionally ignores over and under flow.
func (p *PRNG) Roll(low, high int) int {
	if high < low {
		low, high = high, low
	}
	delta := high - low + 1
	return low + p.r.IntN(delta)
}
