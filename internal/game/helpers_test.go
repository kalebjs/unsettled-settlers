package game

import (
	"fmt"
	"testing"

	"github.com/kalebsmith/unsettled-settlers/internal/board"
	"github.com/kalebsmith/unsettled-settlers/internal/rng"
)

func testPlayers(n int) []PlayerSpec {
	names := []string{"Alice", "Bob", "Cara", "Dan"}
	out := make([]PlayerSpec, n)
	for i := range n {
		out[i] = PlayerSpec{
			ID:    fmt.Sprintf("p%d", i),
			Name:  names[i],
			Color: ColorOrder[i],
		}
	}
	return out
}

func newTestGame(t *testing.T, n int, seed uint64) *State {
	t.Helper()
	s, err := New(testPlayers(n), seed)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return s
}

func applyOK(t *testing.T, s *State, actor int, cmd Command) (*State, []Event) {
	t.Helper()
	next, events, err := s.Apply(s.Players[actor].ID, cmd)
	if err != nil {
		t.Fatalf("Apply(%s by %s) in phase %s: %v", cmd.Type, s.Players[actor].Name, s.Phase, err)
	}
	return next, events
}

func applyErr(t *testing.T, s *State, actor int, cmd Command) {
	t.Helper()
	next, _, err := s.Apply(s.Players[actor].ID, cmd)
	if err == nil {
		t.Fatalf("Apply(%s by %s) in phase %s succeeded, want error", cmd.Type, s.Players[actor].Name, s.Phase)
	}
	if next != nil {
		t.Fatalf("Apply returned a state alongside error %v", err)
	}
}

func completeSetup(t *testing.T, s *State) *State {
	t.Helper()
	for s.Phase == PhaseSetupSettlement || s.Phase == PhaseSetupRoad {
		cur := s.Current
		legal := s.legalFor(cur)
		switch s.Phase {
		case PhaseSetupSettlement:
			if len(legal.SettlementVertices) == 0 {
				t.Fatal("no legal setup settlement")
			}
			s, _ = applyOK(t, s, cur, Command{Type: CmdPlaceSettlement, Vertex: intPtr(legal.SettlementVertices[0])})
		case PhaseSetupRoad:
			if len(legal.RoadEdges) == 0 {
				t.Fatal("no legal setup road")
			}
			s, _ = applyOK(t, s, cur, Command{Type: CmdPlaceRoad, Edge: intPtr(legal.RoadEdges[0])})
		}
	}
	return s
}

// stateForRoll finds an RNG state whose next two dice sum to want.
func stateForRoll(sum int) uint64 {
	for seed := uint64(1); ; seed++ {
		r := rng.New(seed)
		if r.IntN(6)+1+r.IntN(6)+1 == sum {
			return seed
		}
	}
}

func forceNextRoll(s *State, sum int) {
	s.RNGState = stateForRoll(sum)
}

// resetEconomy restores full bank stacks and empty hands so focused tests can
// grant exact hands without inheriting setup production.
func resetEconomy(s *State) {
	for i := range s.Players {
		s.Players[i].Resources = ResourceCounts{}
	}
	s.Bank = ResourceCounts{Brick: BankPerResource, Lumber: BankPerResource, Wool: BankPerResource, Grain: BankPerResource, Ore: BankPerResource}
}

func give(t *testing.T, s *State, player int, c ResourceCounts) {
	t.Helper()
	if !s.Bank.Covers(c) {
		t.Fatalf("bank cannot cover %+v", c)
	}
	s.Bank = s.Bank.Sub(c)
	s.Players[player].Resources = s.Players[player].Resources.Add(c)
}

func actionState(t *testing.T, n int, seed uint64) *State {
	t.Helper()
	s := completeSetup(t, newTestGame(t, n, seed))
	if s.Phase != PhaseRoll {
		t.Fatalf("setup ended in phase %s, want roll", s.Phase)
	}
	return s
}

// assertResourceConservation checks that every resource card is either in the
// bank or in a player's hand.
func assertResourceConservation(t *testing.T, s *State) {
	t.Helper()
	for _, res := range ResourceOrder {
		total := s.Bank.Get(res)
		for i := range s.Players {
			total += s.Players[i].Resources.Get(res)
		}
		if total != BankPerResource {
			t.Fatalf("resource %s total = %d, want %d", res, total, BankPerResource)
		}
	}
}

// readyAction moves a freshly set-up game into its first action phase so
// build/trade/dev tests can skip the opening roll.
func readyAction(s *State) *State {
	s.Phase = PhaseAction
	return s
}

// syntheticBoard builds a tiny graph for focused Longest Road tests. Vertices
// are joined by the listed edges; no hex/vertex adjacency metadata is needed
// by the longest-path algorithm beyond edges.
func syntheticBoard(vertexCount int, pairs ...[2]int) *board.Board {
	b := &board.Board{
		Vertices: make([]board.Vertex, vertexCount),
		Edges:    make([]board.Edge, len(pairs)),
	}
	for i := range vertexCount {
		b.Vertices[i] = board.Vertex{ID: i}
	}
	for i, p := range pairs {
		b.Edges[i] = board.Edge{ID: i, A: p[0], B: p[1], Hexes: []int{0}}
		b.Vertices[p[0]].Edges = append(b.Vertices[p[0]].Edges, i)
		b.Vertices[p[1]].Edges = append(b.Vertices[p[1]].Edges, i)
	}
	return b
}

// syntheticState creates a state with the requested board and default players.
func syntheticState(t *testing.T, vertexCount int, pairs ...[2]int) *State {
	t.Helper()
	b := syntheticBoard(vertexCount, pairs...)
	s := &State{
		Board:       b,
		Players:     nil,
		Bank:        ResourceCounts{Brick: BankPerResource, Lumber: BankPerResource, Wool: BankPerResource, Grain: BankPerResource, Ore: BankPerResource},
		Roads:       make([]string, len(b.Edges)),
		Settlements: make([]string, vertexCount),
		Cities:      make([]string, vertexCount),
		LongestRoad: -1,
		LargestArmy: -1,
		Winner:      -1,
		Phase:       PhaseAction,
		NextOfferID: 1,
		NextDevID:   1,
		NextLogID:   1,
		RobberHex:   -1,
	}
	for _, p := range testPlayers(4) {
		s.Players = append(s.Players, PlayerState{
			ID: p.ID, Name: p.Name, Color: p.Color,
			RoadsLeft: 15, SettlementsLeft: 5, CitiesLeft: 4,
		})
	}
	return s
}
