// Copyright (c) 2026 Michael D Henderson. All rights reserved.

// Package worgen provides deterministic world-generation data structures for
// games, simulations, generators, and authoring tools.
//
// Callers provide fixed inputs where they have them, plus a deterministic PRNG
// or seed pair where they want generated values. Exported result structs keep
// physical values, game-facing classifications, and compact trace IDs separate
// from presentation concerns.
package worgen
