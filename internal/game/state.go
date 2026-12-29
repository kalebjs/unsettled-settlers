package game

import (
	"sort"

	"github.com/kalebsmith/unsettled-settlers/internal/board"
)

func (s *State) resourceTotal(player int) int {
	return s.Players[player].Resources.Total()
}

func (s *State) publicVP(player int) int {
	id := s.Players[player].ID
	points := 0
	for _, owner := range s.Settlements {
		if owner == id {
			points++
		}
	}
	for _, owner := range s.Cities {
		if owner == id {
			points += 2
		}
	}
	if s.LongestRoad == player {
		points += 2
	}
	if s.LargestArmy == player {
		points += 2
	}
	return points
}

func (s *State) trueVP(player int) int {
	points := s.publicVP(player)
	for _, c := range s.Players[player].DevCards {
		if c.Kind == DevVictoryPoint {
			points++
		}
	}
	return points
}

// ownerAt returns the player index owning a building on vertex, or -1.
func (s *State) ownerAt(vertex int) int {
	id := s.Cities[vertex]
	if id == "" {
		id = s.Settlements[vertex]
	}
	if id == "" {
		return -1
	}
	return s.playerIndex(id)
}

func (s *State) playerIndex(id string) int {
	for i := range s.Players {
		if s.Players[i].ID == id {
			return i
		}
	}
	return -1
}

func (s *State) ownsVertex(player, vertex int) bool {
	id := s.Players[player].ID
	return s.Settlements[vertex] == id || s.Cities[vertex] == id
}

// ratesFor returns the best bank trade rate per resource for a player: 2:1 at
// a matching resource harbor, 3:1 at any generic harbor, otherwise 4:1.
func (s *State) ratesFor(player int) map[Resource]int {
	rates := map[Resource]int{Brick: 4, Lumber: 4, Wool: 4, Grain: 4, Ore: 4}
	hasGeneric := false
	for _, e := range s.Board.Edges {
		if e.Harbor == "" {
			continue
		}
		if !s.ownsVertex(player, e.A) && !s.ownsVertex(player, e.B) {
			continue
		}
		switch e.Harbor {
		case board.HarborThreeToOne:
			hasGeneric = true
		case board.HarborBrick:
			rates[Brick] = 2
		case board.HarborLumber:
			rates[Lumber] = 2
		case board.HarborWool:
			rates[Wool] = 2
		case board.HarborGrain:
			rates[Grain] = 2
		case board.HarborOre:
			rates[Ore] = 2
		}
	}
	if hasGeneric {
		for _, r := range ResourceOrder {
			if rates[r] > 3 {
				rates[r] = 3
			}
		}
	}
	return rates
}

// longestPathLen computes a player's longest continuous road, treating
// opponent settlements and cities as blocking vertices. The board's maximum
// degree is three and each player owns at most 15 roads, so an exhaustive DFS
// is both exact and tiny.
func (s *State) longestPathLen(player int) int {
	id := s.Players[player].ID
	n := len(s.Board.Vertices)
	adj := make([][]int, n)
	for eid, owner := range s.Roads {
		if owner != id {
			continue
		}
		e := s.Board.Edges[eid]
		adj[e.A] = append(adj[e.A], e.B)
		adj[e.B] = append(adj[e.B], e.A)
	}
	blocked := func(v int) bool {
		occ := s.Cities[v]
		if occ == "" {
			occ = s.Settlements[v]
		}
		return occ != "" && occ != id
	}
	best := 0
	var walk func(cur, depth int, visited []bool)
	walk = func(cur, depth int, visited []bool) {
		if depth > best {
			best = depth
		}
		if depth > 0 && blocked(cur) {
			return
		}
		for _, next := range adj[cur] {
			if visited[next] {
				continue
			}
			visited[next] = true
			walk(next, depth+1, visited)
			visited[next] = false
		}
	}
	for v := range n {
		if len(adj[v]) == 0 {
			continue
		}
		visited := make([]bool, n)
		visited[v] = true
		walk(v, 0, visited)
	}
	return best
}

// updateLongestRoad re-evaluates the Longest Road holder. A current holder who
// remains tied for the longest road keeps the card; otherwise a unique leader
// with at least five roads takes it, or it becomes unclaimed.
func (s *State) updateLongestRoad() {
	n := len(s.Players)
	lens := make([]int, n)
	maxLen := 0
	for i := range n {
		lens[i] = s.longestPathLen(i)
		maxLen = max(maxLen, lens[i])
	}
	if maxLen < 5 {
		s.LongestRoad = -1
		return
	}
	if s.LongestRoad >= 0 && lens[s.LongestRoad] == maxLen {
		return
	}
	leader := -1
	for i, l := range lens {
		if l != maxLen {
			continue
		}
		if leader != -1 {
			s.LongestRoad = -1
			return
		}
		leader = i
	}
	s.LongestRoad = leader
}

// updateLargestArmy re-evaluates Largest Army after a knight is played.
func (s *State) updateLargestArmy() {
	n := len(s.Players)
	maxKnights := 0
	for i := range n {
		maxKnights = max(maxKnights, s.Players[i].PlayedKnights)
	}
	if maxKnights < 3 {
		s.LargestArmy = -1
		return
	}
	if s.LargestArmy >= 0 && s.Players[s.LargestArmy].PlayedKnights == maxKnights {
		return
	}
	leader := -1
	for i := range n {
		if s.Players[i].PlayedKnights != maxKnights {
			continue
		}
		if leader != -1 {
			s.LargestArmy = -1
			return
		}
		leader = i
	}
	s.LargestArmy = leader
}

// canPlaceSettlement enforces the distance rule and empty vertex.
func (s *State) canPlaceSettlement(vertex int) bool {
	if s.Settlements[vertex] != "" || s.Cities[vertex] != "" {
		return false
	}
	for _, eid := range s.Board.Vertices[vertex].Edges {
		e := s.Board.Edges[eid]
		other := e.B
		if e.A != vertex {
			other = e.A
		}
		if s.Settlements[other] != "" || s.Cities[other] != "" {
			return false
		}
	}
	return true
}

// canBuildSettlementAt applies the regular settlement placement rule: the
// intersection must satisfy the distance rule and touch at least one of the
// player's existing roads.
func (s *State) canBuildSettlementAt(player, vertex int) bool {
	if !s.canPlaceSettlement(vertex) {
		return false
	}
	id := s.Players[player].ID
	for _, eid := range s.Board.Vertices[vertex].Edges {
		if s.Roads[eid] == id {
			return true
		}
	}
	return false
}

// buildableSettlementsFor lists intersections where a player may found a new
// settlement during regular play.
func (s *State) buildableSettlementsFor(player int) []int {
	var out []int
	for v := range s.Board.Vertices {
		if s.canBuildSettlementAt(player, v) {
			out = append(out, v)
		}
	}
	return out
}

// roadConnects reports whether a player may build a road on edge: the edge is
// empty and at least one endpoint has the player's building or an existing
// road of theirs. An endpoint occupied by an opponent's building cannot be
// used to continue a route, so no new road may branch from it.
func (s *State) roadConnects(player, edge int) bool {
	if s.Roads[edge] != "" {
		return false
	}
	id := s.Players[player].ID
	e := s.Board.Edges[edge]
	for _, v := range []int{e.A, e.B} {
		if s.ownsVertex(player, v) {
			return true
		}
		occ := s.Cities[v]
		if occ == "" {
			occ = s.Settlements[v]
		}
		if occ != "" {
			// Occupied by an opponent: cannot connect through this vertex.
			continue
		}
		for _, eid := range s.Board.Vertices[v].Edges {
			if eid != edge && s.Roads[eid] == id {
				return true
			}
		}
	}
	return false
}

// buildableRoads returns all edges the player may build on right now.
func (s *State) buildableRoads(player int) []int {
	var out []int
	for eid := range s.Board.Edges {
		if s.roadConnects(player, eid) {
			out = append(out, eid)
		}
	}
	return out
}

// buildableSettlements returns all legal settlement vertices on the board.
func (s *State) buildableSettlements() []int {
	var out []int
	for v := range s.Board.Vertices {
		if s.canPlaceSettlement(v) {
			out = append(out, v)
		}
	}
	return out
}

// buildableCities returns all vertices where the player may upgrade.
func (s *State) buildableCities(player int) []int {
	id := s.Players[player].ID
	var out []int
	for v, owner := range s.Settlements {
		if owner == id {
			out = append(out, v)
		}
	}
	return out
}

// grantSetupResources gives the adjacent terrain cards for a player's second
// settlement. Bank shortages are handled card by card; with 19 of each at
// game start this never runs short in practice.
func (s *State) grantSetupResources(player, vertex int) ResourceCounts {
	got := ResourceCounts{}
	for _, hexID := range s.Board.Vertices[vertex].Hexes {
		h := s.Board.Hexes[hexID]
		res, ok := terrainResource(h.Terrain)
		if !ok {
			continue
		}
		if s.Bank.Get(res) > 0 {
			s.Bank = s.Bank.With(res, -1)
			s.Players[player].Resources = s.Players[player].Resources.With(res, 1)
			got = got.With(res, 1)
		}
	}
	return got
}

// produce distributes resources for a non-seven roll. If the bank cannot
// cover total demand for a resource, nobody receives that resource this turn.
func (s *State) produce(roll int) []ProductionGain {
	n := len(s.Players)
	demand := ResourceCounts{}
	perPlayer := make([]ResourceCounts, n)
	for _, h := range s.Board.Hexes {
		if h.Number != roll || h.ID == s.RobberHex {
			continue
		}
		res, ok := terrainResource(h.Terrain)
		if !ok {
			continue
		}
		for _, vid := range h.Vertices {
			owner := -1
			amount := 0
			if id := s.Cities[vid]; id != "" {
				owner = s.playerIndex(id)
				amount = 2
			} else if id := s.Settlements[vid]; id != "" {
				owner = s.playerIndex(id)
				amount = 1
			}
			if owner < 0 {
				continue
			}
			demand = demand.With(res, amount)
			perPlayer[owner] = perPlayer[owner].With(res, amount)
		}
	}
	// Resource types the bank can fully cover.
	payable := map[Resource]bool{}
	for _, res := range ResourceOrder {
		payable[res] = s.Bank.Get(res) >= demand.Get(res)
	}
	gains := make([]ProductionGain, 0, n)
	for i := range n {
		got := ResourceCounts{}
		for _, res := range ResourceOrder {
			amt := perPlayer[i].Get(res)
			if amt > 0 && payable[res] {
				got = got.With(res, amt)
			}
		}
		if got.Empty() {
			continue
		}
		s.Players[i].Resources = s.Players[i].Resources.Add(got)
		s.Bank = s.Bank.Sub(got)
		gains = append(gains, ProductionGain{Player: i, Resources: got})
	}
	return gains
}

// discardRequirement is the number of cards a player must discard on a seven.
func discardRequirement(cards int) int {
	if cards > 7 {
		return cards / 2
	}
	return 0
}

// stealTargetsFor lists opponents adjacent to hex who hold at least one
// resource card, in seat order.
func (s *State) stealTargetsFor(player, hex int) []int {
	seen := map[int]bool{}
	var out []int
	for _, vid := range s.Board.Hexes[hex].Vertices {
		owner := s.ownerAt(vid)
		if owner < 0 || owner == player || seen[owner] {
			continue
		}
		if s.resourceTotal(owner) == 0 {
			continue
		}
		seen[owner] = true
		out = append(out, owner)
	}
	sort.Ints(out)
	return out
}

// pruneOffers drops offers the active player can no longer fulfil.
func (s *State) pruneOffers() {
	active := s.Current
	kept := s.TradeOffers[:0]
	for _, offer := range s.TradeOffers {
		if offer.From == active && s.Players[active].Resources.Covers(offer.Give) {
			kept = append(kept, offer)
		}
	}
	s.TradeOffers = kept
}

// finishIfWon ends the game when the active player has reached ten victory
// points. It returns true when the game ended.
func (s *State) finishIfWon(actor int, events *[]Event) bool {
	if s.Phase == PhaseGameOver || s.trueVP(actor) < 10 {
		return false
	}
	s.Phase = PhaseGameOver
	s.Winner = actor
	s.TradeOffers = nil
	*events = append(*events, Event{Type: "game_over", Actor: actor, Target: intPtr(actor)})
	s.addLog(s.Players[actor].Name+" reached 10 victory points and wins the game!", "system")
	return true
}
