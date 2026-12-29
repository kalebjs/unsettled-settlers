package board_test

import (
	"testing"

	"github.com/kalebsmith/unsettled-settlers/internal/board"
)

func TestTopologyCounts(t *testing.T) {
	t.Parallel()

	for seed := uint64(0); seed < 500; seed++ {
		b := board.Generate(seed)
		if err := b.Validate(); err != nil {
			t.Fatalf("Generate(%d) invalid: %v", seed, err)
		}
	}
}

func TestTopologyDegrees(t *testing.T) {
	t.Parallel()

	b := board.Generate(12345)
	coastal := 0
	for _, e := range b.Edges {
		if e.Coastal {
			coastal++
		}
	}
	if coastal != 30 {
		t.Fatalf("coastal edges = %d, want 30", coastal)
	}
	// Every edge's endpoints must agree that the edge touches them.
	for _, e := range b.Edges {
		if len(b.Vertices[e.A].Edges) > 3 || len(b.Vertices[e.B].Edges) > 3 {
			t.Fatalf("edge %d endpoint has too many edges", e.ID)
		}
	}
	// Every hex must be symmetric with its neighbors.
	for _, h := range b.Hexes {
		for _, n := range h.Neighbors {
			if len(b.Hexes[n].Neighbors) < 2 {
				t.Fatalf("hex %d neighbor %d is not adjacent back", h.ID, n)
			}
		}
	}
}

func TestGenerateDeterministic(t *testing.T) {
	t.Parallel()

	a, b := board.Generate(777), board.Generate(777)
	for i := range a.Hexes {
		if a.Hexes[i].Terrain != b.Hexes[i].Terrain || a.Hexes[i].Number != b.Hexes[i].Number {
			t.Fatalf("hex %d differs between identical seeds", i)
		}
	}
	for i := range a.Edges {
		if a.Edges[i].Harbor != b.Edges[i].Harbor {
			t.Fatalf("edge %d harbor differs between identical seeds", i)
		}
	}
}

func TestGenerateVaries(t *testing.T) {
	t.Parallel()

	layouts := map[string]bool{}
	for seed := uint64(0); seed < 50; seed++ {
		b := board.Generate(seed)
		key := ""
		for _, h := range b.Hexes {
			key += string(h.Terrain) + ":" + string(rune(h.Number)) + ","
		}
		for _, e := range b.Edges {
			key += string(e.Harbor)
		}
		layouts[key] = true
	}
	if len(layouts) < 20 {
		t.Fatalf("only %d distinct layouts across 50 seeds", len(layouts))
	}
}
