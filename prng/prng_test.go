// Copyright (c) 2026 Michael D Henderson. All rights reserved.

package prng

import "testing"

// TestSplit_Determinism verifies that splitting the same master seed twice
// yields identical substream sequences, and that consuming the master via
// another method doesn't change that invariant.
func TestSplit_Determinism(t *testing.T) {
	m1 := NewFromSeed(42, 43)
	s1a := m1.Split()
	s1b := m1.Split()

	m2 := NewFromSeed(42, 43)
	s2a := m2.Split()
	s2b := m2.Split()

	for i := 0; i < 256; i++ {
		if got, want := s1a.Roll(1, 1_000_000), s2a.Roll(1, 1_000_000); got != want {
			t.Fatalf("substream a diverged at iteration %d: %d vs %d", i, got, want)
		}
		if got, want := s1b.Roll(1, 1_000_000), s2b.Roll(1, 1_000_000); got != want {
			t.Fatalf("substream b diverged at iteration %d: %d vs %d", i, got, want)
		}
	}
}

// TestSplit_Independence verifies that successive splits yield distinct
// streams (consecutive splits advance the master state).
func TestSplit_Independence(t *testing.T) {
	m := NewFromSeed(42, 43)
	a := m.Split()
	b := m.Split()

	// First 64 rolls should not all match — any match across 64 rolls of
	// a 1-billion range is astronomically unlikely unless the streams
	// are identical.
	matches := 0
	for i := 0; i < 64; i++ {
		if a.Roll(1, 1_000_000_000) == b.Roll(1, 1_000_000_000) {
			matches++
		}
	}
	if matches == 64 {
		t.Fatalf("splits a and b produced identical sequences; Split() is not advancing master state")
	}
}

// TestSplit_ConsumesMasterState verifies that Split() advances the master
// PRNG such that the same master, freshly seeded, yields a different
// substream on its Nth split than on its (N-1)th.
func TestSplit_ConsumesMasterState(t *testing.T) {
	m1 := NewFromSeed(42, 43)
	first := m1.Split()

	m2 := NewFromSeed(42, 43)
	m2.Split() // consume
	second := m2.Split()

	// First Roll of each should almost certainly differ.
	a := first.Roll(1, 1_000_000_000)
	b := second.Roll(1, 1_000_000_000)
	if a == b {
		t.Fatalf("first and second splits of fresh master produced identical first roll: %d", a)
	}
}

// TestSplit_DoesNotPerturbSiblingStream verifies that operations on one
// substream do not affect another substream split earlier. This is the
// load-bearing property for stage isolation: re-seeding or heavily
// consuming one stage must not shift another stage's output.
func TestSplit_DoesNotPerturbSiblingStream(t *testing.T) {
	// Baseline: split A and B from the same master, capture B's first roll.
	m1 := NewFromSeed(42, 43)
	_ = m1.Split()
	b1 := m1.Split()
	baseline := b1.Roll(1, 1_000_000_000)

	// Variant: split A, consume it heavily, then split B, capture its roll.
	m2 := NewFromSeed(42, 43)
	a := m2.Split()
	for i := 0; i < 10_000; i++ {
		a.Roll(1, 100)
	}
	b2 := m2.Split()
	variant := b2.Roll(1, 1_000_000_000)

	if baseline != variant {
		t.Fatalf("consuming substream A perturbed substream B: baseline=%d variant=%d", baseline, variant)
	}
}

func TestMarshalBinary_RestoresStream(t *testing.T) {
	original := NewFromSeed(42, 43)
	for i := 0; i < 32; i++ {
		original.Roll(1, 100)
	}

	state, err := original.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary() error = %v", err)
	}

	want := make([]int, 128)
	for i := range want {
		want[i] = original.Roll(1, 1_000_000_000)
	}

	restored := NewFromSeed(0, 0)
	if err := restored.UnmarshalBinary(state); err != nil {
		t.Fatalf("UnmarshalBinary() error = %v", err)
	}

	for i, expected := range want {
		if got := restored.Roll(1, 1_000_000_000); got != expected {
			t.Fatalf("restored stream diverged at iteration %d: got=%d want=%d", i, got, expected)
		}
	}
}

func TestUnmarshalBinary_RestoresSamePRNG(t *testing.T) {
	p := NewFromSeed(42, 43)
	state, err := p.MarshalBinary()
	if err != nil {
		t.Fatalf("MarshalBinary() error = %v", err)
	}

	want := p.Roll(1, 1_000_000_000)
	for i := 0; i < 32; i++ {
		p.Roll(1, 100)
	}

	if err := p.UnmarshalBinary(state); err != nil {
		t.Fatalf("UnmarshalBinary() error = %v", err)
	}

	if got := p.Roll(1, 1_000_000_000); got != want {
		t.Fatalf("restored same PRNG produced %d, want %d", got, want)
	}
}

func TestDiceRanges(t *testing.T) {
	p := NewFromSeed(42, 43)
	tests := []struct {
		name string
		roll func() int
		low  int
		high int
	}{
		{name: "d6", roll: func() int { return p.D6(1) }, low: 1, high: 6},
		{name: "2d6", roll: func() int { return p.D6(2) }, low: 2, high: 12},
		{name: "3d6", roll: func() int { return p.D6(3) }, low: 3, high: 18},
		{name: "d100", roll: func() int { return p.D100(1) }, low: 1, high: 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for i := 0; i < 1_000; i++ {
				got := tt.roll()
				if got < tt.low || got > tt.high {
					t.Fatalf("roll = %d, want range [%d,%d]", got, tt.low, tt.high)
				}
			}
		})
	}
}

func TestPercentileRange(t *testing.T) {
	p := NewFromSeed(42, 43)
	for i := 0; i < 1_000; i++ {
		got := p.Percentile()
		if got < 0.01 || got > 1.0 {
			t.Fatalf("Percentile() = %g, want range [0.01,1.0]", got)
		}
	}
}

func TestVariationRanges(t *testing.T) {
	p := NewFromSeed(42, 43)
	for i := 0; i < 1_000; i++ {
		if got := p.Vary5Percent(100); got < 0.95*100 || got > 1.05*100 {
			t.Fatalf("Vary5Percent(100) = %g, want range [95,105]", got)
		}
		if got := p.Vary10Percent(100); got < 0.90*100 || got > 1.10*100 {
			t.Fatalf("Vary10Percent(100) = %g, want range [90,110]", got)
		}
	}
}
