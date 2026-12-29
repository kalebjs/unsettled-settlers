package rng_test

import (
	"testing"

	"github.com/kalebsmith/unsettled-settlers/internal/rng"
)

func TestDeterministicFromState(t *testing.T) {
	t.Parallel()

	a := rng.New(42)
	for range 10 {
		a.Uint64()
	}
	state := a.State()
	want := a.Uint64()

	b := rng.FromState(state)
	if got := b.Uint64(); got != want {
		t.Fatalf("resumed value = %d, want %d", got, want)
	}
}

func TestIntNRangeAndCoverage(t *testing.T) {
	t.Parallel()

	r := rng.New(7)
	seen := make([]int, 6)
	for range 6000 {
		v := r.IntN(len(seen))
		if v < 0 || v >= len(seen) {
			t.Fatalf("IntN(6) = %d, out of range", v)
		}
		seen[v]++
	}
	for i, count := range seen {
		if count < 800 || count > 1200 {
			t.Fatalf("bucket %d count = %d, want roughly 1000", i, count)
		}
	}
}

func TestShuffleIsPermutation(t *testing.T) {
	t.Parallel()

	items := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	r := rng.New(99)
	r.Shuffle(len(items), func(i, j int) { items[i], items[j] = items[j], items[i] })

	seen := make([]bool, len(items))
	for _, v := range items {
		if seen[v] {
			t.Fatalf("shuffle duplicated %d in %v", v, items)
		}
		seen[v] = true
	}
}
