package game

import (
	"fmt"
	"slices"
	"testing"

	"github.com/kalebsmith/unsettled-settlers/internal/rng"
)

// TestRandomFullGames drives complete games through the public command API
// with randomized legal agents. Every step is checked for global invariants,
// hidden-information safety, piece/resource conservation and correct bonus
// bookkeeping. The agents also create and accept domestic offers.
func TestRandomFullGames(t *testing.T) {
	t.Parallel()

	const games = 24
	for i := range games {
		n := 3
		if i%2 == 1 {
			n = 4
		}
		seed := uint64(9000 + i*37)
		t.Run(fmt.Sprintf("players%d-seed%d", n, seed), func(t *testing.T) {
			t.Parallel()
			runRandomGame(t, n, seed)
		})
	}
}

func runRandomGame(t *testing.T, n int, seed uint64) {
	t.Helper()
	s := newTestGame(t, n, seed)
	r := rng.New(seed ^ 0x00c0_ffee_1234_5678)
	// Use a separate RNG for in-game rolls after setup so the agent's choices
	// do not depend on the game RNG state.
	s.RNGState = seed ^ 0xfeed_face_dead_beef

	applied := 0
	offersAccepted := 0
	offersCreated := 0
	devCardsPlayed := 0
	maxCommands := 60000
	for s.Phase != PhaseGameOver {
		if applied >= maxCommands {
			t.Fatalf("game did not finish after %d commands: phase=%s turn=%d current=%d devDeck=%d largestArmy=%d longestRoad=%d\n%s",
				applied, s.Phase, s.Turn, s.Current, len(s.DevDeck), s.LargestArmy, s.LongestRoad, describeState(s))
		}
		actor, cmd, kind := chooseAgentCommand(t, s, r)
		next, events, err := s.Apply(s.Players[actor].ID, cmd)
		if err != nil {
			t.Fatalf("step %d: agent command %s by %s in phase %s failed: %v", applied, cmd.Type, s.Players[actor].Name, s.Phase, err)
		}
		if kind == "offer" {
			offersCreated++
		}
		if kind == "accept" {
			offersAccepted++
		}
		if cmd.Type == CmdPlayDev {
			devCardsPlayed++
		}
		for _, e := range events {
			if e.Type == "steal" && e.Resource != nil {
				t.Fatalf("step %d: steal event leaked resource: %+v", applied, e)
			}
			if e.Type == "buy_dev" && e.Card != "" {
				t.Fatalf("step %d: buy_dev event leaked card kind: %+v", applied, e)
			}
		}
		s = next
		applied++
		checkInvariants(t, s, fmt.Sprintf("step %d (%s by %s)", applied, cmd.Type, s.Players[actor].Name))
		if applied%25 == 0 {
			checkViews(t, s)
		}
	}
	checkViews(t, s)
	if s.Winner < 0 || s.trueVP(s.Winner) < 10 {
		t.Fatalf("game over without a valid winner: winner=%d vp=%d", s.Winner, s.trueVP(s.Winner))
	}
	for i := range n {
		if s.trueVP(i) >= 10 && i != s.Winner {
			t.Fatalf("non-winner %d also has 10+ VP", i)
		}
	}
	t.Logf("finished in %d commands, %d turns; offers %d/%d, dev cards played %d",
		applied, s.Turn, offersAccepted, offersCreated, devCardsPlayed)
}

func describeState(s *State) string {
	out := ""
	for i, p := range s.Players {
		settlements, cities, roads := 0, 0, 0
		for _, o := range s.Settlements {
			if o == p.ID {
				settlements++
			}
		}
		for _, o := range s.Cities {
			if o == p.ID {
				cities++
			}
		}
		for _, o := range s.Roads {
			if o == p.ID {
				roads++
			}
		}
		out += fmt.Sprintf("  %s: vp true=%d public=%d settlements=%d(%d left) cities=%d(%d left) roads=%d(%d left) devCards=%d knights=%d hand=%+v\n",
			p.Name, s.trueVP(i), s.publicVP(i), settlements, p.SettlementsLeft, cities, p.CitiesLeft, roads, p.RoadsLeft, len(p.DevCards), p.PlayedKnights, p.Resources)
	}
	return out
}

func chooseAgentCommand(t *testing.T, s *State, r *rng.SplitMix) (actor int, cmd Command, kind string) {
	t.Helper()
	n := len(s.Players)
	cur := s.Current

	// While offers are open, sometimes let an eligible opponent accept.
	if s.Phase == PhaseAction && len(s.TradeOffers) > 0 && r.IntN(100) < 55 {
		type acceptChoice struct{ player, offerID int }
		var choices []acceptChoice
		for _, o := range s.TradeOffers {
			if !s.Players[o.From].Resources.Covers(o.Give) {
				continue
			}
			for p := range n {
				if p == o.From {
					continue
				}
				if o.Target != -1 && o.Target != p {
					continue
				}
				if s.Players[p].Resources.Covers(o.Want) {
					choices = append(choices, acceptChoice{player: p, offerID: o.ID})
				}
			}
		}
		if len(choices) > 0 {
			c := choices[r.IntN(len(choices))]
			return c.player, Command{Type: CmdAcceptOffer, OfferID: intPtr(c.offerID)}, "accept"
		}
	}

	switch s.Phase {
	case PhaseSetupSettlement:
		verts := s.legalFor(cur).SettlementVertices
		return cur, Command{Type: CmdPlaceSettlement, Vertex: intPtr(verts[r.IntN(len(verts))])}, ""
	case PhaseSetupRoad:
		edges := s.legalFor(cur).RoadEdges
		return cur, Command{Type: CmdPlaceRoad, Edge: intPtr(edges[r.IntN(len(edges))])}, ""
	case PhaseDiscard:
		var owing []int
		for p, owed := range s.PendingDiscards {
			if owed > 0 {
				owing = append(owing, p)
			}
		}
		p := owing[r.IntN(len(owing))]
		picked := randomDiscard(r, s.Players[p].Resources, s.PendingDiscards[p])
		return p, Command{Type: CmdDiscard, Resources: &picked}, ""
	case PhaseMoveRobber:
		hexes := s.legalFor(cur).RobberHexes
		return cur, Command{Type: CmdMoveRobber, Hex: intPtr(hexes[r.IntN(len(hexes))])}, ""
	case PhaseSteal:
		targets := s.legalFor(cur).StealTargets
		return cur, Command{Type: CmdSteal, Target: intPtr(targets[r.IntN(len(targets))])}, ""
	case PhaseRoadBuilding:
		edges := s.legalFor(cur).RoadEdges
		return cur, Command{Type: CmdBuildRoad, Edge: intPtr(edges[r.IntN(len(edges))])}, ""
	case PhaseYearOfPlenty:
		var res []Resource
		for _, rr := range ResourceOrder {
			if s.Bank.Get(rr) > 0 {
				res = append(res, rr)
			}
		}
		rr := res[r.IntN(len(res))]
		return cur, Command{Type: CmdChooseResource, Resource: resourcePtr(rr)}, ""
	case PhaseRoll:
		playable := s.legalFor(cur).PlayableDevCards
		if len(playable) > 0 && r.IntN(100) < 35 {
			card := playable[r.IntN(len(playable))]
			cmd := Command{Type: CmdPlayDev, DevCardID: intPtr(card.ID)}
			if card.Kind == DevMonopoly {
				cmd.Resource = resourcePtr(s.bestMonopolyResource(cur, r))
			}
			return cur, cmd, ""
		}
		return cur, Command{Type: CmdRoll}, ""
	case PhaseAction:
		return chooseActionCommand(t, s, cur, r)
	default:
		t.Fatalf("agent has no policy for phase %s", s.Phase)
		return 0, Command{}, ""
	}
}

func chooseActionCommand(t *testing.T, s *State, cur int, r *rng.SplitMix) (int, Command, string) {
	t.Helper()
	legal := s.legalFor(cur)
	type option struct {
		weight int
		build  func() (Command, string)
	}
	var options []option
	if len(legal.CityVertices) > 0 {
		options = append(options, option{45, func() (Command, string) {
			return Command{Type: CmdBuildCity, Vertex: intPtr(legal.CityVertices[r.IntN(len(legal.CityVertices))])}, ""
		}})
	}
	if len(legal.SettlementVertices) > 0 {
		options = append(options, option{42, func() (Command, string) {
			return Command{Type: CmdBuildSettlement, Vertex: intPtr(legal.SettlementVertices[r.IntN(len(legal.SettlementVertices))])}, ""
		}})
	}
	if len(legal.RoadEdges) > 0 {
		options = append(options, option{22, func() (Command, string) {
			return Command{Type: CmdBuildRoad, Edge: intPtr(legal.RoadEdges[r.IntN(len(legal.RoadEdges))])}, ""
		}})
	}
	if len(legal.PlayableDevCards) > 0 {
		options = append(options, option{20, func() (Command, string) {
			card := legal.PlayableDevCards[r.IntN(len(legal.PlayableDevCards))]
			cmd := Command{Type: CmdPlayDev, DevCardID: intPtr(card.ID)}
			if card.Kind == DevMonopoly {
				cmd.Resource = resourcePtr(s.bestMonopolyResource(cur, r))
			}
			return cmd, ""
		}})
	}
	if legal.CanBuyDev {
		options = append(options, option{20, func() (Command, string) {
			return Command{Type: CmdBuyDev}, ""
		}})
	}
	// Bank/harbor trades let the agent convert surplus into missing resources,
	// which keeps simulation games moving even on lopsided random boards.
	if len(legal.Rates) > 0 {
		hand := s.Players[cur].Resources
		var giveOptions []Resource
		for _, res := range ResourceOrder {
			rate := legal.Rates[string(res)]
			if rate > 0 && hand.Get(res) >= rate && s.Bank.Total() > 0 {
				giveOptions = append(giveOptions, res)
			}
		}
		if len(giveOptions) > 0 {
			options = append(options, option{18, func() (Command, string) {
				giveRes := giveOptions[r.IntN(len(giveOptions))]
				// Prefer receiving a resource the player has the fewest of.
				lowest := 1 << 30
				var receiveOptions []Resource
				for _, res := range ResourceOrder {
					if res == giveRes || s.Bank.Get(res) == 0 {
						continue
					}
					count := hand.Get(res)
					if count < lowest {
						lowest = count
						receiveOptions = []Resource{res}
					} else if count == lowest {
						receiveOptions = append(receiveOptions, res)
					}
				}
				if len(receiveOptions) == 0 {
					return Command{Type: CmdEndTurn}, ""
				}
				return Command{Type: CmdBankTrade, Give: resourcePtr(giveRes), Receive: resourcePtr(receiveOptions[r.IntN(len(receiveOptions))])}, ""
			}})
		}
	}
	if len(s.TradeOffers) == 0 {
		// Occasionally propose a simple one-for-one trade.
		var have, want []Resource
		hand := s.Players[cur].Resources
		for _, res := range ResourceOrder {
			if hand.Get(res) > 0 {
				have = append(have, res)
			}
			want = append(want, res)
		}
		if len(have) > 0 {
			options = append(options, option{9, func() (Command, string) {
				giveRes := have[r.IntN(len(have))]
				wantRes := want[r.IntN(len(want))]
				give := ResourceCounts{}.With(giveRes, 1)
				if hand.Get(giveRes) >= 2 && wantRes != giveRes && r.IntN(3) == 0 {
					give = give.With(giveRes, 1)
				}
				var target *int
				if r.IntN(2) == 0 {
					// Target a random opponent.
					for {
						p := r.IntN(len(s.Players))
						if p != cur {
							target = intPtr(p)
							break
						}
					}
				}
				return Command{Type: CmdCreateOffer, Offer: &OfferInput{
					Give: give, Want: ResourceCounts{}.With(wantRes, 1), Target: target,
				}}, "offer"
			}})
		}
	}
	// Ending the turn is always available in the action phase.
	options = append(options, option{24, func() (Command, string) {
		return Command{Type: CmdEndTurn}, ""
	}})

	total := 0
	for _, o := range options {
		total += o.weight
	}
	pick := r.IntN(total)
	for _, o := range options {
		pick -= o.weight
		if pick < 0 {
			cmd, kind := o.build()
			return cur, cmd, kind
		}
	}
	last := options[len(options)-1]
	cmd, kind := last.build()
	return cur, cmd, kind
}

func (s *State) bestMonopolyResource(cur int, r *rng.SplitMix) Resource {
	var best []Resource
	maxCards := 0
	for _, res := range ResourceOrder {
		count := 0
		for i := range s.Players {
			if i != cur {
				count += s.Players[i].Resources.Get(res)
			}
		}
		if count > maxCards {
			maxCards = count
			best = []Resource{res}
		} else if count == maxCards && count > 0 {
			best = append(best, res)
		}
	}
	if len(best) == 0 {
		return ResourceOrder[r.IntN(len(ResourceOrder))]
	}
	return best[r.IntN(len(best))]
}

func randomDiscard(r *rng.SplitMix, hand ResourceCounts, owe int) ResourceCounts {
	left := hand
	picked := ResourceCounts{}
	remaining := owe
	for remaining > 0 {
		var avail []Resource
		for _, res := range ResourceOrder {
			if left.Get(res) > 0 {
				avail = append(avail, res)
			}
		}
		res := avail[r.IntN(len(avail))]
		// Take a random chunk so discards are not always one card at a time.
		maxTake := min(left.Get(res), remaining)
		take := 1 + r.IntN(maxTake)
		picked = picked.With(res, take)
		left = left.With(res, -take)
		remaining -= take
	}
	return picked
}

func checkInvariants(t *testing.T, s *State, where string) {
	t.Helper()
	n := len(s.Players)
	// Resources conserved and non-negative.
	for _, res := range ResourceOrder {
		if s.Bank.Get(res) < 0 {
			t.Fatalf("%s: bank %s is negative (%d)", where, res, s.Bank.Get(res))
		}
		total := s.Bank.Get(res)
		for i := range n {
			got := s.Players[i].Resources.Get(res)
			if got < 0 {
				t.Fatalf("%s: player %d has negative %s (%d)", where, i, res, got)
			}
			total += got
		}
		if total != BankPerResource {
			t.Fatalf("%s: resource %s total = %d, want %d", where, res, total, BankPerResource)
		}
	}
	// Pieces and supplies.
	roadCount := make([]int, n)
	settlementCount := make([]int, n)
	cityCount := make([]int, n)
	ids := make([]string, n)
	for i := range n {
		ids[i] = s.Players[i].ID
		if s.Players[i].RoadsLeft < 0 || s.Players[i].SettlementsLeft < 0 || s.Players[i].CitiesLeft < 0 {
			t.Fatalf("%s: negative piece supply for player %d", where, i)
		}
	}
	for e, owner := range s.Roads {
		if owner == "" {
			continue
		}
		p := slices.Index(ids, owner)
		if p < 0 {
			t.Fatalf("%s: edge %d owned by unknown player %q", where, e, owner)
		}
		roadCount[p]++
	}
	occupied := make([]int, len(s.Board.Vertices))
	for i := range occupied {
		occupied[i] = -1
	}
	for v, owner := range s.Settlements {
		if owner == "" {
			continue
		}
		p := slices.Index(ids, owner)
		if p < 0 {
			t.Fatalf("%s: settlement at %d owned by unknown player %q", where, v, owner)
		}
		if s.Cities[v] != "" {
			t.Fatalf("%s: vertex %d has both settlement and city", where, v)
		}
		settlementCount[p]++
		occupied[v] = p
	}
	for v, owner := range s.Cities {
		if owner == "" {
			continue
		}
		p := slices.Index(ids, owner)
		if p < 0 {
			t.Fatalf("%s: city at %d owned by unknown player %q", where, v, owner)
		}
		cityCount[p]++
		occupied[v] = p
	}
	for i := range n {
		if roadCount[i]+s.Players[i].RoadsLeft != 15 {
			t.Fatalf("%s: player %d roads on board %d + supply %d != 15", where, i, roadCount[i], s.Players[i].RoadsLeft)
		}
		if cityCount[i]+s.Players[i].CitiesLeft != 4 {
			t.Fatalf("%s: player %d cities on board %d + supply %d != 4", where, i, cityCount[i], s.Players[i].CitiesLeft)
		}
		// Upgrading returns the settlement to its own supply, so the five
		// settlement pieces are conserved independently of cities.
		if settlementCount[i]+s.Players[i].SettlementsLeft != 5 {
			t.Fatalf("%s: player %d settlements on board %d + supply %d != 5", where, i, settlementCount[i], s.Players[i].SettlementsLeft)
		}
	}
	// Distance rule everywhere.
	for v, p := range occupied {
		if p < 0 {
			continue
		}
		for _, eid := range s.Board.Vertices[v].Edges {
			e := s.Board.Edges[eid]
			other := e.B
			if e.A != v {
				other = e.A
			}
			if occupied[other] >= 0 {
				t.Fatalf("%s: adjacent vertices %d and %d are both occupied", where, v, other)
			}
			// Existing settlement at v must be the endpoint of the edge; the
			// neighbor vertex check above is what the distance rule forbids.
			_ = other
		}
	}
	// Every settlement and city has at least one touching road of its owner,
	// except a freshly placed setup settlement whose road is not placed yet.
	if s.Phase != PhaseSetupRoad {
		for v, p := range occupied {
			if p < 0 {
				continue
			}
			touches := false
			for _, eid := range s.Board.Vertices[v].Edges {
				if s.Roads[eid] == ids[p] {
					touches = true
				}
			}
			if !touches {
				t.Fatalf("%s: player %d building at vertex %d has no adjacent road", where, p, v)
			}
		}
	}
	// Bonus holders must match a fresh re-evaluation.
	lr := s.Clone()
	lr.updateLongestRoad()
	if lr.LongestRoad != s.LongestRoad {
		t.Fatalf("%s: LongestRoad holder stale: got %d, recomputed %d", where, s.LongestRoad, lr.LongestRoad)
	}
	if s.LongestRoad >= 0 {
		best := 0
		for i := range n {
			best = max(best, s.longestPathLen(i))
		}
		if s.longestPathLen(s.LongestRoad) < 5 || s.longestPathLen(s.LongestRoad) != best {
			t.Fatalf("%s: LongestRoad holder %d has length %d, best %d", where, s.LongestRoad, s.longestPathLen(s.LongestRoad), best)
		}
	}
	la := s.Clone()
	la.updateLargestArmy()
	if la.LargestArmy != s.LargestArmy {
		t.Fatalf("%s: LargestArmy holder stale: got %d, recomputed %d", where, s.LargestArmy, la.LargestArmy)
	}
	if s.LargestArmy >= 0 && s.Players[s.LargestArmy].PlayedKnights < 3 {
		t.Fatalf("%s: LargestArmy holder %d has only %d knights", where, s.LargestArmy, s.Players[s.LargestArmy].PlayedKnights)
	}
	// Phase-specific state.
	if s.Phase == PhaseGameOver {
		if s.Winner < 0 || s.trueVP(s.Winner) < 10 {
			t.Fatalf("%s: game over with invalid winner %d (vp %d)", where, s.Winner, s.trueVP(s.Winner))
		}
	} else {
		for i := range n {
			if s.trueVP(i) >= 10 {
				t.Fatalf("%s: player %d already has %d VP but game is not over", where, i, s.trueVP(i))
			}
		}
	}
	if s.Phase != PhaseDiscard {
		for i, owed := range s.PendingDiscards {
			if owed != 0 {
				t.Fatalf("%s: pending discard for player %d left outside discard phase", where, i)
			}
		}
	}
	if s.Phase != PhaseSteal && s.Phase != PhaseMoveRobber && len(s.StealTargets) > 0 {
		// StealTargets are cleared on resume; harmless to leave empty check strict.
		t.Fatalf("%s: steal targets left over in phase %s", where, s.Phase)
	}
	// Offers belong to the active player's action phase and may lie dormant
	// while a knight, Road Building or Year of Plenty interrupts it.
	switch s.Phase {
	case PhaseSetupSettlement, PhaseSetupRoad, PhaseRoll, PhaseDiscard, PhaseGameOver:
		if len(s.TradeOffers) > 0 {
			t.Fatalf("%s: trade offers survived into phase %s", where, s.Phase)
		}
	}
	for _, o := range s.TradeOffers {
		if o.From != s.Current || o.Give.Empty() || o.Want.Empty() || !s.Players[o.From].Resources.Covers(o.Give) {
			t.Fatalf("%s: invalid open offer %+v", where, o)
		}
	}
	if s.Current < 0 || s.Current >= n {
		t.Fatalf("%s: invalid current player %d", where, s.Current)
	}
	if s.RobberHex < 0 || s.RobberHex >= len(s.Board.Hexes) {
		t.Fatalf("%s: invalid robber hex %d", where, s.RobberHex)
	}
}

func checkViews(t *testing.T, s *State) {
	t.Helper()
	gameOver := s.Phase == PhaseGameOver
	for viewer := range s.Players {
		v := s.View(ViewOptions{
			ViewerID: s.Players[viewer].ID,
			HostID:   s.Players[0].ID,
			Online:   map[string]bool{s.Players[0].ID: true, s.Players[viewer].ID: true},
			Version:  int64(viewer + 1),
		})
		if v.YourIndex != viewer {
			t.Fatalf("view yourIndex = %d, want %d", v.YourIndex, viewer)
		}
		for i, p := range v.Players {
			if i == viewer || gameOver {
				if p.Resources == nil || p.DevCards == nil {
					t.Fatalf("viewer %d missing private data for player %d", viewer, i)
				}
				if p.VictoryPoints != s.trueVP(i) {
					t.Fatalf("viewer %d sees VP %d for player %d, want true %d", viewer, p.VictoryPoints, i, s.trueVP(i))
				}
			} else {
				if p.Resources != nil || p.DevCards != nil {
					t.Fatalf("viewer %d sees hidden hand/dev cards of player %d", viewer, i)
				}
				if p.VictoryPoints != s.publicVP(i) {
					t.Fatalf("viewer %d sees VP %d for opponent %d, want public %d", viewer, p.VictoryPoints, i, s.publicVP(i))
				}
			}
			if p.IsYou != (i == viewer) {
				t.Fatalf("viewer %d IsYou wrong for player %d", viewer, i)
			}
		}
		// Legal board targets must be in range.
		for _, x := range v.Legal.SettlementVertices {
			if x < 0 || x >= len(s.Board.Vertices) {
				t.Fatalf("viewer %d: legal vertex %d out of range", viewer, x)
			}
		}
		for _, x := range v.Legal.RoadEdges {
			if x < 0 || x >= len(s.Board.Edges) {
				t.Fatalf("viewer %d: legal edge %d out of range", viewer, x)
			}
		}
		for _, x := range v.Legal.RobberHexes {
			if x < 0 || x >= len(s.Board.Hexes) {
				t.Fatalf("viewer %d: legal robber hex %d out of range", viewer, x)
			}
		}
	}
}
