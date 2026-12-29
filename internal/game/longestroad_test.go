package game

import "testing"

func ownEdges(s *State, player int, pairs ...[2]int) {
	id := s.Players[player].ID
	for _, p := range pairs {
		for eid, e := range s.Board.Edges {
			if (e.A == p[0] && e.B == p[1]) || (e.A == p[1] && e.B == p[0]) {
				s.Roads[eid] = id
				break
			}
		}
	}
}

func TestLongestPathStraightBranchAndCycle(t *testing.T) {
	t.Parallel()

	// Straight path 0-1-2-3-4-5.
	s := syntheticState(t, 6, [2]int{0, 1}, [2]int{1, 2}, [2]int{2, 3}, [2]int{3, 4}, [2]int{4, 5})
	ownEdges(s, 0, [2]int{0, 1}, [2]int{1, 2}, [2]int{2, 3}, [2]int{3, 4}, [2]int{4, 5})
	if got := s.longestPathLen(0); got != 5 {
		t.Fatalf("straight path length = %d, want 5", got)
	}
	// A branch at vertex 2 does not extend the single longest branch.
	// Use vertices 6-7 as a two-edge side branch.
	sb := syntheticState(t, 8,
		[2]int{0, 1}, [2]int{1, 2}, [2]int{2, 3}, [2]int{3, 4},
		[2]int{2, 5}, [2]int{5, 6}, [2]int{6, 7},
	)
	ownEdges(sb, 0, [2]int{0, 1}, [2]int{1, 2}, [2]int{2, 3}, [2]int{3, 4}, [2]int{2, 5}, [2]int{5, 6}, [2]int{6, 7})
	// Path 7-6-5-2-1-0 = 5 edges; it cannot also take 2-3-4.
	if got := sb.longestPathLen(0); got != 5 {
		t.Fatalf("branched network length = %d, want 5", got)
	}

	// A cycle must not be traversed by revisiting its starting vertex.
	sc := syntheticState(t, 5,
		[2]int{0, 1}, [2]int{1, 2}, [2]int{2, 0}, // triangle
		[2]int{2, 3}, [2]int{3, 4}, // tail
	)
	ownEdges(sc, 0, [2]int{0, 1}, [2]int{1, 2}, [2]int{2, 0}, [2]int{2, 3}, [2]int{3, 4})
	if got := sc.longestPathLen(0); got != 4 {
		t.Fatalf("cycle + tail length = %d, want 4", got)
	}
}

func TestLongestRoadAwardTiesAndBlocking(t *testing.T) {
	t.Parallel()

	pairs := [][2]int{
		// Alice path 0..5 (5 edges)
		{0, 1},
		{1, 2},
		{2, 3},
		{3, 4},
		{4, 5},
		// Bob path 10..16 (6 edges)
		{10, 11},
		{11, 12},
		{12, 13},
		{13, 14},
		{14, 15},
		{15, 16},
	}
	s := syntheticState(t, 20, pairs...)
	ownEdges(s, 0, [2]int{0, 1}, [2]int{1, 2}, [2]int{2, 3}, [2]int{3, 4}, [2]int{4, 5})
	ownEdges(s, 1, [2]int{10, 11}, [2]int{11, 12}, [2]int{12, 13}, [2]int{13, 14}, [2]int{14, 15})
	if got := s.longestPathLen(1); got != 5 {
		t.Fatalf("Bob initial length = %d, want 5", got)
	}

	// No holder and a 5-5 tie: card stays unclaimed.
	s.updateLongestRoad()
	if s.LongestRoad != -1 {
		t.Fatalf("holder with 5-5 tie and no incumbent = %d, want -1", s.LongestRoad)
	}

	// Bob breaks the tie with a sixth road and takes it.
	ownEdges(s, 1, [2]int{15, 16})
	s.updateLongestRoad()
	if s.LongestRoad != 1 {
		t.Fatalf("holder after Bob reaches 6 = %d, want 1", s.LongestRoad)
	}

	// Alice ties at 6: the incumbent keeps the card.
	// Extend Alice with a 6th edge by adding a new edge in a fresh state.
	pairs2 := append(append([][2]int(nil), pairs...), [2]int{5, 6})
	s2 := syntheticState(t, 20, pairs2...)
	ownEdges(s2, 0, [2]int{0, 1}, [2]int{1, 2}, [2]int{2, 3}, [2]int{3, 4}, [2]int{4, 5}, [2]int{5, 6})
	ownEdges(s2, 1, [2]int{10, 11}, [2]int{11, 12}, [2]int{12, 13}, [2]int{13, 14}, [2]int{14, 15}, [2]int{15, 16})
	s2.LongestRoad = 0
	s2.updateLongestRoad()
	if s2.LongestRoad != 0 {
		t.Fatalf("incumbent lost a 6-6 tie: holder = %d, want 0", s2.LongestRoad)
	}
	// If the incumbent's road is broken so they are no longer tied for the
	// longest, and two others tie, the card becomes unclaimed.
	// Here Bob is the only other player, so block Bob's path and confirm Alice
	// (still at 6) keeps it; then block Alice too and confirm it is unclaimed.
	s2.Settlements[13] = s2.Players[0].ID // Alice's building blocks Bob at 13
	if got := s2.longestPathLen(1); got != 3 {
		t.Fatalf("Bob blocked length = %d, want 3", got)
	}
	s2.updateLongestRoad()
	if s2.LongestRoad != 0 {
		t.Fatalf("holder after blocking Bob = %d, want 0", s2.LongestRoad)
	}
	s2.Settlements[2] = s2.Players[1].ID // Bob blocks Alice into 2 and 4 edges
	if got := s2.longestPathLen(0); got != 4 {
		t.Fatalf("Alice blocked length = %d, want 4", got)
	}
	s2.updateLongestRoad()
	if s2.LongestRoad != -1 {
		t.Fatalf("holder with nobody at 5+ = %d, want -1", s2.LongestRoad)
	}
}

func TestLongestRoadBlockedByOpponentNotOwn(t *testing.T) {
	t.Parallel()

	s := syntheticState(t, 6, [2]int{0, 1}, [2]int{1, 2}, [2]int{2, 3}, [2]int{3, 4}, [2]int{4, 5})
	ownEdges(s, 0, [2]int{0, 1}, [2]int{1, 2}, [2]int{2, 3}, [2]int{3, 4}, [2]int{4, 5})
	s.Settlements[2] = s.Players[0].ID // own settlement does not break the road
	if got := s.longestPathLen(0); got != 5 {
		t.Fatalf("own settlement broke path: length = %d, want 5", got)
	}
	s.Settlements[2] = s.Players[1].ID // opponent settlement splits 2-2 (2->3->4->5 is 3, 2->1->0 is 2)
	if got := s.longestPathLen(0); got != 3 {
		t.Fatalf("opponent settlement did not block path: length = %d, want 3", got)
	}
	// Opponent city blocks too.
	s.Settlements[2] = ""
	s.Cities[3] = s.Players[1].ID
	if got := s.longestPathLen(0); got != 3 {
		t.Fatalf("opponent city did not block path: length = %d, want 3", got)
	}
}
