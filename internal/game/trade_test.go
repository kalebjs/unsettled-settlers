package game

import (
	"testing"

	"github.com/kalebsmith/unsettled-settlers/internal/board"
)

func harborEdge(t *testing.T, s *State, kind board.HarborType) int {
	t.Helper()
	for _, e := range s.Board.Edges {
		if e.Harbor == kind {
			return e.ID
		}
	}
	t.Fatalf("no %s harbor on board", kind)
	return -1
}

func TestBankTradeRatesAndLimits(t *testing.T) {
	t.Parallel()

	s := readyAction(actionState(t, 3, 101))
	cur := s.Current
	actor := s.Players[cur].ID
	clearBoardPieces(s)
	resetEconomy(s)

	// Default: 4:1 with no harbor.
	rates := s.ratesFor(cur)
	for _, r := range ResourceOrder {
		if rates[r] != 4 {
			t.Fatalf("default rate for %s = %d, want 4", r, rates[r])
		}
	}

	// A generic harbor gives 3:1 everywhere.
	generic := harborEdge(t, s, board.HarborThreeToOne)
	s.Settlements[s.Board.Edges[generic].A] = actor
	rates = s.ratesFor(cur)
	for _, r := range ResourceOrder {
		if rates[r] != 3 {
			t.Fatalf("generic harbor rate for %s = %d, want 3", r, rates[r])
		}
	}
	give(t, s, cur, ResourceCounts{Brick: 4})
	beforeBank := s.Bank
	s, events := applyOK(t, s, cur, Command{Type: CmdBankTrade, Give: resourcePtr(Brick), Receive: resourcePtr(Lumber)})
	if s.Players[cur].Resources != (ResourceCounts{Brick: 1, Lumber: 1}) {
		t.Fatalf("hand after 3:1 trade = %+v", s.Players[cur].Resources)
	}
	if s.Bank.Brick != beforeBank.Brick+3 || s.Bank.Lumber != beforeBank.Lumber-1 {
		t.Fatalf("bank after 3:1 trade = %+v", s.Bank)
	}
	if len(events) != 1 || events[0].Type != "trade_bank" {
		t.Fatalf("trade events = %+v", events)
	}

	// A resource harbor gives 2:1 on that resource and 4:1 (not 3:1) on the rest.
	clearBoardPieces(s)
	brickHarbor := harborEdge(t, s, board.HarborBrick)
	s.Cities[s.Board.Edges[brickHarbor].A] = actor // cities also grant harbor access
	rates = s.ratesFor(cur)
	if rates[Brick] != 2 || rates[Lumber] != 4 || rates[Wool] != 4 {
		t.Fatalf("brick harbor rates = %v, want brick 2 and others 4", rates)
	}
	// 2:1 trade works.
	give(t, s, cur, ResourceCounts{Brick: 2})
	beforeGrain := s.Players[cur].Resources.Grain
	beforeBank = s.Bank
	s, _ = applyOK(t, s, cur, Command{Type: CmdBankTrade, Give: resourcePtr(Brick), Receive: resourcePtr(Grain)})
	if s.Players[cur].Resources.Grain != beforeGrain+1 || s.Bank.Brick != beforeBank.Brick+2 || s.Bank.Grain != beforeBank.Grain-1 {
		t.Fatalf("2:1 trade wrong: hand=%+v bank=%+v", s.Players[cur].Resources, s.Bank)
	}

	// With a generic harbor as well, non-matching resources drop to 3:1.
	generic2 := -1
	for _, e := range s.Board.Edges {
		if e.Harbor == board.HarborThreeToOne && e.ID != generic {
			// Pick one that does not share a vertex with the brick harbor if possible.
			generic2 = e.ID
			break
		}
	}
	s.Settlements[s.Board.Edges[generic2].A] = actor
	rates = s.ratesFor(cur)
	if rates[Brick] != 2 || rates[Lumber] != 3 || rates[Ore] != 3 {
		t.Fatalf("combined harbor rates = %v, want brick 2 and others 3", rates)
	}

	// Validation failures.
	s.Players[cur].Resources = ResourceCounts{Wool: 2}
	applyErr(t, s, cur, Command{Type: CmdBankTrade, Give: resourcePtr(Wool), Receive: resourcePtr(Ore)}) // needs 3 at the generic harbor
	s.Players[cur].Resources = ResourceCounts{Lumber: 2}
	applyErr(t, s, cur, Command{Type: CmdBankTrade, Give: resourcePtr(Lumber), Receive: resourcePtr(Lumber)}) // same resource
	s.Players[cur].Resources = ResourceCounts{Brick: 1}
	applyErr(t, s, cur, Command{Type: CmdBankTrade, Give: resourcePtr(Brick), Receive: resourcePtr(Wool)}) // needs 2 brick
	s.Players[cur].Resources = ResourceCounts{Brick: 2}
	s.Bank = s.Bank.With(Ore, -s.Bank.Ore)
	applyErr(t, s, cur, Command{Type: CmdBankTrade, Give: resourcePtr(Brick), Receive: resourcePtr(Ore)}) // bank empty
	// Missing fields.
	s.Bank = s.Bank.With(Ore, 5)
	applyErr(t, s, cur, Command{Type: CmdBankTrade, Give: resourcePtr(Brick)})
	// Bank trades are not allowed before rolling.
	s.Phase = PhaseRoll
	s.Players[cur].Resources = ResourceCounts{Brick: 2}
	applyErr(t, s, cur, Command{Type: CmdBankTrade, Give: resourcePtr(Brick), Receive: resourcePtr(Ore)})
}

func offerCmd(give, want ResourceCounts, target *int) Command {
	return Command{Type: CmdCreateOffer, Offer: &OfferInput{Give: give, Want: want, Target: target}}
}

func TestDomesticTradeOffers(t *testing.T) {
	t.Parallel()

	s := readyAction(actionState(t, 4, 202))
	active := s.Current
	p1, p2, p3 := -1, -1, -1
	for i := range 4 {
		if i == active {
			continue
		}
		if p1 < 0 {
			p1 = i
		} else if p2 < 0 {
			p2 = i
		} else {
			p3 = i
		}
	}
	resetEconomy(s)
	give(t, s, active, ResourceCounts{Brick: 3, Lumber: 1, Wool: 2})
	give(t, s, p1, ResourceCounts{Ore: 2, Grain: 1})
	give(t, s, p2, ResourceCounts{Ore: 1, Grain: 2})

	// Validation of malformed offers.
	applyErr(t, s, active, offerCmd(ResourceCounts{}, ResourceCounts{Ore: 1}, nil))
	applyErr(t, s, active, offerCmd(ResourceCounts{Brick: 1}, ResourceCounts{}, nil))
	applyErr(t, s, active, offerCmd(ResourceCounts{Brick: -1}, ResourceCounts{Ore: 1}, nil))
	applyErr(t, s, active, offerCmd(ResourceCounts{Ore: 1}, ResourceCounts{Brick: 1}, nil)) // not held
	applyErr(t, s, active, offerCmd(ResourceCounts{Brick: 1}, ResourceCounts{Ore: 1}, intPtr(active)))
	applyErr(t, s, active, offerCmd(ResourceCounts{Brick: 1}, ResourceCounts{Ore: 1}, intPtr(9)))
	applyErr(t, s, active, Command{Type: CmdCreateOffer})
	// Only the active player may create an offer.
	applyErr(t, s, p1, offerCmd(ResourceCounts{Ore: 1}, ResourceCounts{Brick: 1}, nil))

	// Broadcast offer: 2 brick for 1 ore.
	s, events := applyOK(t, s, active, offerCmd(ResourceCounts{Brick: 2}, ResourceCounts{Ore: 1}, nil))
	if len(s.TradeOffers) != 1 || s.TradeOffers[0].ID != 1 || s.TradeOffers[0].Target != -1 {
		t.Fatalf("offers = %+v", s.TradeOffers)
	}
	if len(events) != 1 || events[0].Type != "trade_offer" {
		t.Fatalf("offer events = %+v", events)
	}
	viewP1 := s.View(ViewOptions{ViewerID: s.Players[p1].ID, HostID: s.Players[0].ID})
	if len(viewP1.TradeOffers) != 1 || !viewP1.TradeOffers[0].YouCanAccept || viewP1.TradeOffers[0].YouCanCancel {
		t.Fatalf("p1 offer view = %+v", viewP1.TradeOffers)
	}
	viewActive := s.View(ViewOptions{ViewerID: s.Players[active].ID, HostID: s.Players[0].ID})
	if viewActive.TradeOffers[0].YouCanAccept || !viewActive.TradeOffers[0].YouCanCancel {
		t.Fatalf("active offer view = %+v", viewActive.TradeOffers)
	}

	// Owner cannot accept their own offer; cancel is only for the owner.
	applyErr(t, s, active, Command{Type: CmdAcceptOffer, OfferID: intPtr(1)})
	applyErr(t, s, p1, Command{Type: CmdCancelOffer, OfferID: intPtr(1)})
	applyErr(t, s, p1, Command{Type: CmdAcceptOffer, OfferID: intPtr(99)})
	applyErr(t, s, p1, Command{Type: CmdAcceptOffer})

	// A player without the requested cards cannot accept.
	give(t, s, p3, ResourceCounts{Brick: 1}) // p3 has no ore
	viewP3 := s.View(ViewOptions{ViewerID: s.Players[p3].ID, HostID: s.Players[0].ID})
	if viewP3.TradeOffers[0].YouCanAccept {
		t.Fatal("p3 cannot afford the offer but view says they can accept")
	}
	applyErr(t, s, p3, Command{Type: CmdAcceptOffer, OfferID: intPtr(1)})

	// p1 accepts: 2 brick to p1, 1 ore to active, offer consumed.
	bankBefore := s.Bank
	activeBefore := s.Players[active].Resources
	p1Before := s.Players[p1].Resources
	s, events = applyOK(t, s, p1, Command{Type: CmdAcceptOffer, OfferID: intPtr(1)})
	wantActive := activeBefore.Sub(ResourceCounts{Brick: 2}).Add(ResourceCounts{Ore: 1})
	wantP1 := p1Before.Sub(ResourceCounts{Ore: 1}).Add(ResourceCounts{Brick: 2})
	if s.Players[active].Resources != wantActive || s.Players[p1].Resources != wantP1 {
		t.Fatalf("after accept active=%+v p1=%+v, want %+v and %+v", s.Players[active].Resources, s.Players[p1].Resources, wantActive, wantP1)
	}
	if len(s.TradeOffers) != 0 {
		t.Fatalf("offer not consumed: %+v", s.TradeOffers)
	}
	if len(events) != 1 || events[0].Type != "trade_accept" {
		t.Fatalf("accept events = %+v", events)
	}
	if s.Bank != bankBefore {
		t.Fatal("domestic trade changed the bank")
	}
	assertResourceConservation(t, s)

	// Targeted offer to p2 can only be accepted by p2.
	s, _ = applyOK(t, s, active, offerCmd(ResourceCounts{Brick: 1}, ResourceCounts{Grain: 1}, intPtr(p2)))
	targetedID := s.TradeOffers[len(s.TradeOffers)-1].ID
	applyErr(t, s, p1, Command{Type: CmdAcceptOffer, OfferID: intPtr(targetedID)})
	s, _ = applyOK(t, s, p2, Command{Type: CmdAcceptOffer, OfferID: intPtr(targetedID)})
	if s.Players[active].Resources.Grain != 1 || s.Players[p2].Resources.Brick != 1 {
		t.Fatalf("targeted trade result wrong: active=%+v p2=%+v", s.Players[active].Resources, s.Players[p2].Resources)
	}

	// Withdrawing an offer.
	s, _ = applyOK(t, s, active, offerCmd(ResourceCounts{Wool: 1}, ResourceCounts{Ore: 1}, nil))
	cancelID := s.TradeOffers[len(s.TradeOffers)-1].ID
	applyErr(t, s, p1, Command{Type: CmdCancelOffer, OfferID: intPtr(cancelID)})
	s, _ = applyOK(t, s, active, Command{Type: CmdCancelOffer, OfferID: intPtr(cancelID)})
	if len(s.TradeOffers) != 0 {
		t.Fatalf("offer not withdrawn: %+v", s.TradeOffers)
	}

	// Active player spending offered cards prunes invalid offers.
	give(t, s, active, ResourceCounts{Lumber: 1})
	s.Players[active].Resources = ResourceCounts{Brick: 1, Lumber: 1}
	// Remove any existing offers and create one offering the only brick.
	s.TradeOffers = nil
	s, _ = applyOK(t, s, active, offerCmd(ResourceCounts{Brick: 1}, ResourceCounts{Ore: 1}, nil))
	if len(s.TradeOffers) != 1 {
		t.Fatal("offer not created")
	}
	prunedOfferID := s.TradeOffers[0].ID
	roadEdge := -1
	for eid := range s.Board.Edges {
		if s.roadConnects(active, eid) {
			roadEdge = eid
			break
		}
	}
	if roadEdge < 0 {
		// Clear and build a tiny network if setup pieces block every extension.
		clearBoardPieces(s)
		v := 0
		for _, vv := range s.Board.Vertices {
			if len(vv.Hexes) == 3 {
				v = vv.ID
				break
			}
		}
		s.Settlements[v] = s.Players[active].ID
		roadEdge = s.Board.Vertices[v].Edges[0]
	}
	s, _ = applyOK(t, s, active, Command{Type: CmdBuildRoad, Edge: intPtr(roadEdge)})
	if len(s.TradeOffers) != 0 {
		t.Fatalf("invalid offer was not pruned after spending: %+v", s.TradeOffers)
	}
	applyErr(t, s, p1, Command{Type: CmdAcceptOffer, OfferID: intPtr(prunedOfferID)})

	// Ending the turn clears offers and the next player cannot create one during roll.
	give(t, s, active, ResourceCounts{Brick: 2})
	s, _ = applyOK(t, s, active, offerCmd(ResourceCounts{Brick: 1}, ResourceCounts{Ore: 1}, nil))
	s, _ = applyOK(t, s, active, Command{Type: CmdEndTurn})
	if len(s.TradeOffers) != 0 {
		t.Fatalf("offers survived end of turn: %+v", s.TradeOffers)
	}
	next := s.Current
	if s.Phase != PhaseRoll || next == active {
		t.Fatalf("after end turn current=%d phase=%s", next, s.Phase)
	}
	give(t, s, next, ResourceCounts{Brick: 1})
	applyErr(t, s, next, offerCmd(ResourceCounts{Brick: 1}, ResourceCounts{Ore: 1}, nil))
	// Offers cannot be created during setup either.
	setup := newTestGame(t, 3, 5)
	give(t, setup, setup.Current, ResourceCounts{Brick: 1})
	applyErr(t, setup, setup.Current, offerCmd(ResourceCounts{Brick: 1}, ResourceCounts{Ore: 1}, nil))
}
