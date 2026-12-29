package game

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/kalebsmith/unsettled-settlers/internal/board"
)

func expectedSetupResources(b *board.Board, vertex int) ResourceCounts {
	out := ResourceCounts{}
	for _, hid := range b.Vertices[vertex].Hexes {
		if res, ok := terrainResource(b.Hexes[hid].Terrain); ok {
			out = out.With(res, 1)
		}
	}
	return out
}

func TestSetupSnakeOrderAndStartingResources(t *testing.T) {
	t.Parallel()

	for _, n := range []int{3, 4} {
		for seed := uint64(0); seed < 12; seed++ {
			s := newTestGame(t, n, seed)
			order := append([]int(nil), s.SetupOrder...)
			if len(order) != 2*n {
				t.Fatalf("setup order len = %d, want %d", len(order), 2*n)
			}
			// Round one clockwise from the starting player, round two back again.
			for i := range n {
				if order[i] != (s.StartPlayer+i)%n {
					t.Fatalf("order[%d] = %d, want %d", i, order[i], (s.StartPlayer+i)%n)
				}
				if order[2*n-1-i] != order[i] {
					t.Fatalf("second round is not the reverse of the first: %v", order)
				}
			}

			recorded := []int{}
			secondVertex := map[int]int{}
			for s.Phase == PhaseSetupSettlement || s.Phase == PhaseSetupRoad {
				cur := s.Current
				recorded = append(recorded, cur)
				legal := s.legalFor(cur)
				if s.Phase == PhaseSetupSettlement {
					if !s.Players[cur].Resources.Empty() && s.SetupIndex < n {
						t.Fatalf("player %d has resources before their second settlement", cur)
					}
					if len(legal.SettlementVertices) == 0 {
						t.Fatal("no legal setup settlement")
					}
					v := legal.SettlementVertices[0]
					before := s
					s, _ = applyOK(t, s, cur, Command{Type: CmdPlaceSettlement, Vertex: intPtr(v)})
					if s.Phase != PhaseSetupRoad {
						t.Fatalf("after setup settlement phase = %s, want setup_road", s.Phase)
					}
					if s.SetupIndex >= n {
						secondVertex[cur] = v
						want := expectedSetupResources(before.Board, v)
						if got := s.Players[cur].Resources; got != want {
							t.Fatalf("seed %d: player %d starting resources = %+v, want %+v", seed, cur, got, want)
						}
					} else if !s.Players[cur].Resources.Empty() {
						t.Fatalf("player %d got resources from their first settlement", cur)
					}
				} else {
					if len(legal.RoadEdges) == 0 {
						t.Fatal("no legal setup road")
					}
					s, _ = applyOK(t, s, cur, Command{Type: CmdPlaceRoad, Edge: intPtr(legal.RoadEdges[0])})
				}
			}
			if len(recorded) != 4*n {
				t.Fatalf("recorded %d setup placements, want %d", len(recorded), 4*n)
			}
			for i := range order {
				if recorded[2*i] != order[i] || recorded[2*i+1] != order[i] {
					t.Fatalf("setup turn %d actors = %d, %d; want both %d (order %v)", i, recorded[2*i], recorded[2*i+1], order[i], order)
				}
			}
			if s.Current != s.StartPlayer || s.Turn != 1 || s.Phase != PhaseRoll {
				t.Fatalf("after setup current=%d start=%d turn=%d phase=%s", s.Current, s.StartPlayer, s.Turn, s.Phase)
			}
			for p := range n {
				id := s.Players[p].ID
				settlements, roads := 0, 0
				for _, owner := range s.Settlements {
					if owner == id {
						settlements++
					}
				}
				for _, owner := range s.Roads {
					if owner == id {
						roads++
					}
				}
				if settlements != 2 || roads != 2 {
					t.Fatalf("player %d after setup has %d settlements, %d roads; want 2 and 2", p, settlements, roads)
				}
				if s.Players[p].SettlementsLeft != 3 || s.Players[p].RoadsLeft != 13 {
					t.Fatalf("player %d supply = %d settlements, %d roads; want 3 and 13", p, s.Players[p].SettlementsLeft, s.Players[p].RoadsLeft)
				}
				if got := expectedSetupResources(s.Board, secondVertex[p]); s.Players[p].Resources != got {
					t.Fatalf("player %d final starting resources = %+v, want %+v", p, s.Players[p].Resources, got)
				}
				// Every setup settlement must touch at least one of the player's roads.
				for v, owner := range s.Settlements {
					if owner != id {
						continue
					}
					touches := false
					for _, eid := range s.Board.Vertices[v].Edges {
						if s.Roads[eid] == id {
							touches = true
						}
					}
					if !touches {
						t.Fatalf("player %d settlement at vertex %d has no adjacent road", p, v)
					}
				}
			}
			if err := s.Board.Validate(); err != nil {
				t.Fatalf("board invalid after setup: %v", err)
			}
		}
	}
}

func TestSetupValidation(t *testing.T) {
	t.Parallel()

	s := newTestGame(t, 3, 11)
	cur := s.Current
	other := (cur + 1) % 3

	// Wrong actor cannot place.
	applyErr(t, s, other, Command{Type: CmdPlaceSettlement, Vertex: intPtr(0)})
	// Missing vertex.
	applyErr(t, s, cur, Command{Type: CmdPlaceSettlement})
	// Out-of-range vertex.
	applyErr(t, s, cur, Command{Type: CmdPlaceSettlement, Vertex: intPtr(999)})
	// Cannot roll, build, or end turn during setup.
	applyErr(t, s, cur, Command{Type: CmdRoll})
	applyErr(t, s, cur, Command{Type: CmdEndTurn})

	v := s.legalFor(cur).SettlementVertices[0]
	s, _ = applyOK(t, s, cur, Command{Type: CmdPlaceSettlement, Vertex: intPtr(v)})
	if s.Phase != PhaseSetupRoad {
		t.Fatalf("phase = %s, want setup_road", s.Phase)
	}
	// A settlement directly adjacent is blocked by the distance rule.
	for _, eid := range s.Board.Vertices[v].Edges {
		e := s.Board.Edges[eid]
		adj := e.B
		if e.A != v {
			adj = e.A
		}
		if s.canPlaceSettlement(adj) {
			t.Fatalf("adjacent vertex %d accepted by distance rule", adj)
		}
	}
	// Road must touch the new settlement.
	legalEdges := map[int]bool{}
	for _, eid := range s.legalFor(cur).RoadEdges {
		legalEdges[eid] = true
	}
	var badEdge *int
	for eid := range s.Board.Edges {
		if !legalEdges[eid] {
			badEdge = intPtr(eid)
			break
		}
	}
	applyErr(t, s, cur, Command{Type: CmdPlaceRoad, Edge: badEdge})
	applyErr(t, s, other, Command{Type: CmdPlaceRoad, Edge: intPtr(s.legalFor(cur).RoadEdges[0])})
	goodEdge := s.legalFor(cur).RoadEdges[0]
	s, _ = applyOK(t, s, cur, Command{Type: CmdPlaceRoad, Edge: intPtr(goodEdge)})
	if s.Current != s.SetupOrder[1] || s.Phase != PhaseSetupSettlement {
		t.Fatalf("after first setup turn current=%d phase=%s", s.Current, s.Phase)
	}
	// Distance rule applies to the next player too: adjacent vertices are not legal.
	nextLegal := s.legalFor(s.Current).SettlementVertices
	for _, eid := range s.Board.Vertices[v].Edges {
		e := s.Board.Edges[eid]
		adj := e.B
		if e.A != v {
			adj = e.A
		}
		for _, cand := range nextLegal {
			if cand == adj {
				t.Fatalf("next player can place adjacent to existing settlement at %d", adj)
			}
		}
	}
}

func TestRegularBuildsCostsConnectivityAndCityUpgrade(t *testing.T) {
	t.Parallel()

	s := readyAction(actionState(t, 3, 21))
	clearBoardPieces(s)
	resetEconomy(s)
	// Restore the two setup-style starting settlements/roads so the player has
	// a network from which to expand. Put a short connected chain of roads in
	// the middle of the island and leave plenty of empty space around it.
	cur := s.Current
	actor := s.Players[cur].ID
	startVertex := -1
	for v := range s.Board.Vertices {
		if len(s.Board.Vertices[v].Hexes) == 3 {
			startVertex = v
			break
		}
	}
	s.Settlements[startVertex] = actor
	s.Players[cur].SettlementsLeft--
	give(t, s, cur, ResourceCounts{Brick: 12, Lumber: 12, Wool: 12, Grain: 12, Ore: 12})

	// A distance-valid vertex with no road connection must be rejected.
	legalBefore := s.legalFor(cur)
	legalSet := map[int]bool{}
	for _, v := range legalBefore.SettlementVertices {
		legalSet[v] = true
	}
	disconnected := -1
	for v := range s.Board.Vertices {
		if !legalSet[v] && s.canPlaceSettlement(v) {
			disconnected = v
			break
		}
	}
	if disconnected < 0 {
		t.Fatal("could not find a disconnected candidate vertex")
	}
	applyErr(t, s, cur, Command{Type: CmdBuildSettlement, Vertex: intPtr(disconnected)})

	// Extend the road network until a settlement spot is unlocked. The first
	// extension is checked in detail; further roads just set up the position.
	firstRoad := true
	for len(s.buildableSettlementsFor(cur)) == 0 {
		roads := s.buildableRoads(cur)
		if len(roads) == 0 {
			t.Fatal("no road extension available to unlock a settlement")
		}
		eid := roads[0]
		// Prefer an edge whose far endpoint is not adjacent to any building.
		for _, cand := range roads {
			e := s.Board.Edges[cand]
			for _, v := range []int{e.A, e.B} {
				if s.ownsVertex(cur, v) {
					continue
				}
				if s.canPlaceSettlement(v) {
					eid = cand
				}
			}
		}
		before := s.Players[cur].Resources
		var events []Event
		s, events = applyOK(t, s, cur, Command{Type: CmdBuildRoad, Edge: intPtr(eid)})
		if got, want := s.Players[cur].Resources, before.Sub(CostRoad); got != want {
			t.Fatalf("hand after road = %+v, want %+v", got, want)
		}
		if len(events) != 1 || events[0].Type != "build_road" {
			t.Fatalf("road events = %+v", events)
		}
		if s.Roads[eid] != actor {
			t.Fatal("road not recorded on board")
		}
		if firstRoad {
			// Building on the occupied edge again fails.
			applyErr(t, s, cur, Command{Type: CmdBuildRoad, Edge: intPtr(eid)})
			firstRoad = false
		}
	}
	chosenSettlement := s.buildableSettlementsFor(cur)[0]

	// Settlement at a road-connected, distance-valid vertex succeeds.
	before := s.Players[cur].Resources
	s, _ = applyOK(t, s, cur, Command{Type: CmdBuildSettlement, Vertex: intPtr(chosenSettlement)})
	wantHand := before.Sub(CostSettlement)
	if s.Players[cur].Resources != wantHand {
		t.Fatalf("hand after settlement = %+v, want %+v", s.Players[cur].Resources, wantHand)
	}
	if s.Settlements[chosenSettlement] != actor || s.Players[cur].SettlementsLeft != 1 {
		t.Fatalf("settlement not placed or supply wrong: left=%d", s.Players[cur].SettlementsLeft)
	}
	// Adjacent settlement to the new one is blocked.
	for _, eid := range s.Board.Vertices[chosenSettlement].Edges {
		e := s.Board.Edges[eid]
		adj := e.B
		if e.A != chosenSettlement {
			adj = e.A
		}
		if s.canPlaceSettlement(adj) {
			t.Fatalf("adjacent vertex %d allowed next to new settlement", adj)
		}
	}

	// Upgrade to a city: settlement returns to supply, city supply decreases.
	before = s.Players[cur].Resources
	s, _ = applyOK(t, s, cur, Command{Type: CmdBuildCity, Vertex: intPtr(chosenSettlement)})
	if s.Settlements[chosenSettlement] != "" || s.Cities[chosenSettlement] != actor {
		t.Fatal("city upgrade did not replace the settlement")
	}
	if s.Players[cur].CitiesLeft != 3 || s.Players[cur].SettlementsLeft != 2 {
		t.Fatalf("supplies after city: cities=%d settlements=%d, want 3 and 2", s.Players[cur].CitiesLeft, s.Players[cur].SettlementsLeft)
	}
	if s.Players[cur].Resources != before.Sub(CostCity) {
		t.Fatalf("hand after city = %+v, want %+v", s.Players[cur].Resources, before.Sub(CostCity))
	}
	// Upgrading something that is not your settlement fails.
	applyErr(t, s, cur, Command{Type: CmdBuildCity, Vertex: intPtr(chosenSettlement)})
	// Insufficient resources for a road fails.
	s.Players[cur].Resources = ResourceCounts{}
	applyErr(t, s, cur, Command{Type: CmdBuildRoad, Edge: intPtr(s.buildableRoads(cur)[0])})
}

func TestPieceSupplyLimits(t *testing.T) {
	t.Parallel()

	s := readyAction(actionState(t, 3, 33))
	clearBoardPieces(s)
	resetEconomy(s)
	cur := s.Current
	actor := s.Players[cur].ID
	give(t, s, cur, ResourceCounts{Brick: 12, Lumber: 12, Wool: 12, Grain: 12, Ore: 12})
	startVertex := -1
	for v := range s.Board.Vertices {
		if len(s.Board.Vertices[v].Hexes) == 3 {
			startVertex = v
			break
		}
	}
	s.Settlements[startVertex] = actor
	s.Players[cur].SettlementsLeft--
	firstEdge := s.Board.Vertices[startVertex].Edges[0]
	s.Roads[firstEdge] = actor
	secondEdge := s.Board.Vertices[startVertex].Edges[1]
	// Artificially exhaust piece supplies but keep resources.
	s.Players[cur].RoadsLeft = 0
	applyErr(t, s, cur, Command{Type: CmdBuildRoad, Edge: intPtr(secondEdge)})
	s.Players[cur].SettlementsLeft = 0
	applyErr(t, s, cur, Command{Type: CmdBuildSettlement, Vertex: intPtr(disconnectedVertex(s, cur))})
	s.Players[cur].CitiesLeft = 0
	applyErr(t, s, cur, Command{Type: CmdBuildCity, Vertex: intPtr(startVertex)})
}

func disconnectedVertex(s *State, player int) int {
	for v := range s.Board.Vertices {
		if s.canPlaceSettlement(v) {
			return v
		}
	}
	return 0
}

func TestUnknownCommandAndWrongActor(t *testing.T) {
	t.Parallel()

	s := actionState(t, 3, 44)
	cur := s.Current
	other := (cur + 1) % 3
	applyErr(t, s, cur, Command{Type: "teleport"})
	applyErr(t, s, other, Command{Type: CmdRoll})
	_, _, err := s.Apply("stranger", Command{Type: CmdRoll})
	var invalidErr *InvalidError
	if !errors.As(err, &invalidErr) {
		t.Fatalf("error = %v, want *InvalidError", err)
	}
}

func TestLegalHintsSerializeEmptyListsAsArrays(t *testing.T) {
	t.Parallel()

	s := readyAction(actionState(t, 3, 404))
	clearBoardPieces(s)
	resetEconomy(s)
	view := s.View(ViewOptions{ViewerID: s.Players[s.Current].ID, HostID: s.Players[0].ID})
	data, err := json.Marshal(view.Legal)
	if err != nil {
		t.Fatalf("marshal legal hints: %v", err)
	}
	for _, field := range []string{
		"settlementVertices", "cityVertices", "roadEdges",
		"robberHexes", "stealTargets", "playableDevCards",
	} {
		if strings.Contains(string(data), `"`+field+`":null`) {
			t.Fatalf("legal.%s serialized as null: %s", field, data)
		}
	}
}
