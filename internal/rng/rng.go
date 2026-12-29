// Package rng provides a tiny deterministic random number generator whose
// entire state is one uint64. Game state can be serialized and resumed without
// replaying prior events, which keeps snapshots and tests simple.
package rng

import "math/bits"

// SplitMix is a SplitMix64 generator. The zero value is a valid generator.
type SplitMix struct {
	state uint64
}

// New returns a generator seeded with seed.
func New(seed uint64) *SplitMix {
	return &SplitMix{state: seed}
}

// FromState resumes a generator from a previously saved state.
func FromState(state uint64) *SplitMix {
	return &SplitMix{state: state}
}

// State returns the current internal state.
func (r *SplitMix) State() uint64 {
	return r.state
}

// Uint64 returns the next pseudo-random 64-bit value.
func (r *SplitMix) Uint64() uint64 {
	r.state += 0x9e3779b97f4a7c15
	z := r.state
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}

// IntN returns a uniform value in [0, n). It panics when n <= 0.
func (r *SplitMix) IntN(n int) int {
	if n <= 0 {
		panic("rng: IntN requires n > 0")
	}
	bound := uint64(n)
	hi, lo := bits.Mul64(r.Uint64(), bound)
	if lo < bound {
		threshold := -bound % bound
		for lo < threshold {
			hi, lo = bits.Mul64(r.Uint64(), bound)
		}
	}
	return int(hi)
}

// Shuffle performs a Fisher-Yates shuffle over n elements.
func (r *SplitMix) Shuffle(n int, swap func(i, j int)) {
	for i := n - 1; i > 0; i-- {
		j := r.IntN(i + 1)
		swap(i, j)
	}
}
