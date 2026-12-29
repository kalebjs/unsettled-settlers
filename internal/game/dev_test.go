package game

import (
	"strings"
	"testing"
)

func devCards(cards ...DevCard) []DevCard { return cards }

func giveDevCard(s *State, player int, card DevCard) {
	s.Players[player].DevCards = append(s.Players[player].DevCards, card)
}

func emptyHex(s *State) int {
	for _, h := range s.Board.Hexes {
		if h.ID != s.RobberHex {
			return h.ID
		}
	}
	return 0
}

func TestBuyDevIsPrivateAndCannotBePlayedSameTurn(t *testing.T) {
	t.Parallel()

	s := readyAction(actionState(t, 3, 301))
	cur := s.Current
	other := (cur + 1) % 3
	resetEconomy(s)
	give(t, s, cur, CostDevCard)
	top := s.DevDeck[len(s.DevDeck)-1]
	deckBefore := len(s.DevDeck)

	s, events := applyOK(t, s, cur, Command{Type: CmdBuyDev})
	if len(s.DevDeck) != deckBefore-1 {
		t.Fatalf("deck size = %d, want %d", len(s.DevDeck), deckBefore-1)
	}
	hand := s.Players[cur].DevCards
	if len(hand) != 1 || hand[0].Kind != top || hand[0].BoughtTurn != s.Turn || hand[0].ID != 1 {
		t.Fatalf("bought card = %+v, want top %s bought turn %d", hand, top, s.Turn)
	}
	if s.Players[cur].Resources != (ResourceCounts{}) {
		t.Fatalf("hand after buying dev = %+v, want empty", s.Players[cur].Resources)
	}
	// The public event and log must not reveal which card was drawn.
	if len(events) != 1 || events[0].Type != "buy_dev" || events[0].Card != "" {
		t.Fatalf("buy events = %+v", events)
	}
	logText := strings.ToLower(s.Log[len(s.Log)-1].Text)
	for _, kind := range []DevCardKind{DevKnight, DevRoadBuilding, DevYearOfPlenty, DevMonopoly, DevVictoryPoint} {
		if strings.Contains(logText, strings.ReplaceAll(string(kind), "_", " ")) {
			t.Fatalf("buy log leaks card kind: %q", logText)
		}
	}

	// Opponent view hides the hand and its kind; own view shows it.
	oppView := s.View(ViewOptions{ViewerID: s.Players[other].ID, HostID: s.Players[0].ID})
	opp := oppView.Players[cur]
	if opp.DevCards != nil || opp.DevCardCount != 1 || opp.Resources != nil {
		t.Fatalf("opponent sees private dev info: %+v", opp)
	}
	ownView := s.View(ViewOptions{ViewerID: s.Players[cur].ID, HostID: s.Players[0].ID})
	own := ownView.Players[cur]
	if len(own.DevCards) != 1 || own.DevCards[0].Kind != top || own.DevCards[0].Playable {
		t.Fatalf("own dev view = %+v", own.DevCards)
	}

	// A development card cannot be played on the turn it was bought.
	applyErr(t, s, cur, Command{Type: CmdPlayDev, DevCardID: intPtr(hand[0].ID), Resource: resourcePtr(Ore)})
	if top == DevVictoryPoint {
		// VP cards are never "played"; they simply count toward victory.
		applyErr(t, s, cur, Command{Type: CmdPlayDev, DevCardID: intPtr(hand[0].ID)})
	} else {
		// Even on the following turn, a card can only be played on its owner's turn.
		s.Turn++
		s.DevPlayedThisTurn = false
		s.Phase = PhaseAction
		applyErr(t, s, other, Command{Type: CmdPlayDev, DevCardID: intPtr(hand[0].ID)})
	}
}

func TestKnightRobberFlowAndLargestArmy(t *testing.T) {
	t.Parallel()

	s := readyAction(actionState(t, 3, 302))
	cur := s.Current
	other := (cur + 1) % 3
	clearBoardPieces(s)
	resetEconomy(s)
	s.RobberHex = s.Board.Desert
	s.Players[cur].DevCards = devCards(
		DevCard{ID: 101, Kind: DevKnight, BoughtTurn: 0},
		DevCard{ID: 102, Kind: DevKnight, BoughtTurn: 0},
		DevCard{ID: 103, Kind: DevKnight, BoughtTurn: 0},
		DevCard{ID: 104, Kind: DevKnight, BoughtTurn: 0},
	)

	playKnight := func(id int, wantResume Phase) *State {
		t.Helper()
		next, events := applyOK(t, s, cur, Command{Type: CmdPlayDev, DevCardID: intPtr(id)})
		if next.Phase != PhaseMoveRobber {
			t.Fatalf("after knight phase = %s, want move_robber", next.Phase)
		}
		if len(events) == 0 || events[0].Type != "play_dev" || events[0].Card != DevKnight {
			t.Fatalf("knight events = %+v", events)
		}
		hex := emptyHex(next)
		next, _ = applyOK(t, next, cur, Command{Type: CmdMoveRobber, Hex: intPtr(hex)})
		if next.Phase != wantResume {
			t.Fatalf("after robber move phase = %s, want %s", next.Phase, wantResume)
		}
		return next
	}

	s = playKnight(101, PhaseAction)
	if s.Players[cur].PlayedKnights != 1 || s.LargestArmy != -1 {
		t.Fatalf("after 1 knight: knights=%d largestArmy=%d", s.Players[cur].PlayedKnights, s.LargestArmy)
	}
	// One development card per turn.
	applyErr(t, s, cur, Command{Type: CmdPlayDev, DevCardID: intPtr(102)})

	s.DevPlayedThisTurn = false
	s.Turn++
	s = playKnight(102, PhaseAction)
	if s.LargestArmy != -1 {
		t.Fatal("Largest Army awarded at two knights")
	}
	s.DevPlayedThisTurn = false
	s.Turn++
	s, events := applyOK(t, s, cur, Command{Type: CmdPlayDev, DevCardID: intPtr(103)})
	if s.LargestArmy != cur {
		t.Fatalf("Largest Army after third knight = %d, want %d", s.LargestArmy, cur)
	}
	if s.Phase != PhaseMoveRobber {
		t.Fatalf("phase after third knight = %s, want move_robber", s.Phase)
	}
	if events[len(events)-1].Type != "play_dev" {
		t.Fatalf("events = %+v", events)
	}
	s, _ = applyOK(t, s, cur, Command{Type: CmdMoveRobber, Hex: intPtr(emptyHex(s))})
	if s.Phase != PhaseAction {
		t.Fatalf("phase after robber = %s, want action", s.Phase)
	}

	// A knight played before rolling returns to the roll phase afterwards.
	s.DevPlayedThisTurn = false
	s.Turn++
	s.Phase = PhaseRoll
	s = playKnight(104, PhaseRoll)
	if s.Phase != PhaseRoll || !s.DevPlayedThisTurn {
		t.Fatalf("after pre-roll knight: phase=%s devPlayed=%v", s.Phase, s.DevPlayedThisTurn)
	}
	// The played card is gone from hand and cannot be replayed.
	applyErr(t, s, cur, Command{Type: CmdPlayDev, DevCardID: intPtr(104)})

	// Largest Army tie rules: incumbent keeps a tie; a strictly higher count takes it.
	s.Players[other].PlayedKnights = 4
	s.updateLargestArmy()
	if s.LargestArmy != cur {
		t.Fatalf("incumbent lost a tie: holder=%d, want %d", s.LargestArmy, cur)
	}
	s.Players[other].PlayedKnights = 5
	s.updateLargestArmy()
	if s.LargestArmy != other {
		t.Fatalf("strictly more knights did not take Largest Army: holder=%d, want %d", s.LargestArmy, other)
	}
}

func TestKnightWinEndsGameBeforeRobberMove(t *testing.T) {
	t.Parallel()

	s := readyAction(actionState(t, 3, 303))
	cur := s.Current
	clearBoardPieces(s)
	resetEconomy(s)
	// Four cities (8 VP) + two played knights. Third knight gives Largest Army
	// for 10 VP; the game must end immediately without a robber move.
	for v := range 4 {
		s.Cities[v] = s.Players[cur].ID
	}
	s.Players[cur].PlayedKnights = 2
	s.LargestArmy = -1
	s.Players[cur].DevCards = devCards(DevCard{ID: 55, Kind: DevKnight, BoughtTurn: 0})
	s.Players[(cur+1)%3].DevCards = devCards(DevCard{ID: 77, Kind: DevVictoryPoint, BoughtTurn: 0})
	s.Players[(cur+1)%3].Resources = ResourceCounts{Ore: 2}

	if s.publicVP(cur) != 8 {
		t.Fatalf("setup public VP = %d, want 8", s.publicVP(cur))
	}
	next, events := applyOK(t, s, cur, Command{Type: CmdPlayDev, DevCardID: intPtr(55)})
	if next.Phase != PhaseGameOver || next.Winner != cur {
		t.Fatalf("phase=%s winner=%d, want game_over and %d", next.Phase, next.Winner, cur)
	}
	if next.LargestArmy != cur || next.trueVP(cur) != 10 {
		t.Fatalf("largestArmy=%d trueVP=%d, want %d and 10", next.LargestArmy, next.trueVP(cur), cur)
	}
	if events[len(events)-1].Type != "game_over" {
		t.Fatalf("last event = %+v, want game_over", events[len(events)-1])
	}
	// At game over all hands, dev cards and true VP are revealed.
	oppView := next.View(ViewOptions{ViewerID: next.Players[(cur+1)%3].ID, HostID: next.Players[0].ID})
	for _, p := range oppView.Players {
		if p.Resources == nil || p.DevCards == nil {
			t.Fatalf("player %s not revealed at game over: %+v", p.Name, p)
		}
	}
	if got := oppView.Players[(cur+1)%3].VictoryPoints; got != 1 {
		t.Fatalf("hidden VP at game over = %d, want 1", got)
	}
	// No further commands are accepted.
	applyErr(t, next, cur, Command{Type: CmdEndTurn})
}

func TestRoadBuildingFreeRoadsAndResume(t *testing.T) {
	t.Parallel()

	s := readyAction(actionState(t, 3, 304))
	cur := s.Current
	actor := s.Players[cur].ID
	clearBoardPieces(s)
	resetEconomy(s)
	v := 0
	for _, vv := range s.Board.Vertices {
		if len(vv.Hexes) == 3 {
			v = vv.ID
			break
		}
	}
	s.Settlements[v] = actor
	s.Players[cur].SettlementsLeft--
	s.Players[cur].DevCards = devCards(DevCard{ID: 201, Kind: DevRoadBuilding, BoughtTurn: 0})
	// Play before the roll to check the resume phase.
	s.Phase = PhaseRoll
	s, events := applyOK(t, s, cur, Command{Type: CmdPlayDev, DevCardID: intPtr(201)})
	if s.Phase != PhaseRoadBuilding || s.RoadsRemaining != 2 || !s.DevPlayedThisTurn {
		t.Fatalf("after Road Building: phase=%s remaining=%d devPlayed=%v", s.Phase, s.RoadsRemaining, s.DevPlayedThisTurn)
	}
	if events[0].Card != DevRoadBuilding {
		t.Fatalf("events = %+v", events)
	}
	handBefore := s.Players[cur].Resources
	bankBefore := s.Bank
	legal := s.legalFor(cur)
	if len(legal.RoadEdges) < 2 {
		t.Fatalf("expected at least two free road targets at an interior vertex, got %v", legal.RoadEdges)
	}
	s, _ = applyOK(t, s, cur, Command{Type: CmdBuildRoad, Edge: intPtr(legal.RoadEdges[0])})
	if s.Phase != PhaseRoadBuilding || s.RoadsRemaining != 1 {
		t.Fatalf("after first free road: phase=%s remaining=%d", s.Phase, s.RoadsRemaining)
	}
	if s.Players[cur].Resources != handBefore || s.Bank != bankBefore {
		t.Fatal("Road Building charged resources or changed the bank")
	}
	// Regular builds remain blocked while resolving the card.
	applyErr(t, s, cur, Command{Type: CmdEndTurn})
	nextLegal := s.legalFor(cur)
	if len(nextLegal.RoadEdges) == 0 {
		t.Fatal("no second free road target")
	}
	s, _ = applyOK(t, s, cur, Command{Type: CmdBuildRoad, Edge: intPtr(nextLegal.RoadEdges[0])})
	if s.Phase != PhaseRoll || s.RoadsRemaining != 0 {
		t.Fatalf("after second free road: phase=%s remaining=%d, want roll and 0", s.Phase, s.RoadsRemaining)
	}
	if s.Players[cur].Resources != handBefore || s.Bank != bankBefore {
		t.Fatal("Road Building charged resources or changed the bank")
	}

	// With only one road left in supply, the card finishes after that road.
	s.Players[cur].DevCards = devCards(DevCard{ID: 202, Kind: DevRoadBuilding, BoughtTurn: 0})
	s.DevPlayedThisTurn = false
	s.Turn++
	s.Phase = PhaseAction
	s.Players[cur].RoadsLeft = 1
	s, _ = applyOK(t, s, cur, Command{Type: CmdPlayDev, DevCardID: intPtr(202)})
	nextLegal = s.legalFor(cur)
	if len(nextLegal.RoadEdges) == 0 {
		t.Fatal("no free road target before supply runs out")
	}
	s, _ = applyOK(t, s, cur, Command{Type: CmdBuildRoad, Edge: intPtr(nextLegal.RoadEdges[0])})
	if s.Phase != PhaseAction || s.RoadsRemaining != 0 {
		t.Fatalf("supply-limited Road Building phase=%s remaining=%d, want action and 0", s.Phase, s.RoadsRemaining)
	}

	// With no legal road target at all, Road Building cannot be played.
	clearBoardPieces(s)
	s.Players[cur].DevCards = devCards(DevCard{ID: 203, Kind: DevRoadBuilding, BoughtTurn: 0})
	s.DevPlayedThisTurn = false
	s.Turn++
	s.Phase = PhaseAction
	applyErr(t, s, cur, Command{Type: CmdPlayDev, DevCardID: intPtr(203)})
}

func TestYearOfPlentyPicksAndBankLimits(t *testing.T) {
	t.Parallel()

	s := readyAction(actionState(t, 3, 305))
	cur := s.Current
	resetEconomy(s)
	giveDevCard(s, cur, DevCard{ID: 301, Kind: DevYearOfPlenty, BoughtTurn: 0})
	// Play before rolling; should resume in the roll phase.
	s.Phase = PhaseRoll
	s, events := applyOK(t, s, cur, Command{Type: CmdPlayDev, DevCardID: intPtr(301)})
	if s.Phase != PhaseYearOfPlenty || s.PicksRemaining != 2 || s.ResumePhase != PhaseRoll {
		t.Fatalf("after Year of Plenty: phase=%s picks=%d resume=%s", s.Phase, s.PicksRemaining, s.ResumePhase)
	}
	if events[0].Card != DevYearOfPlenty {
		t.Fatalf("events = %+v", events)
	}
	applyErr(t, s, cur, Command{Type: CmdPlayDev, DevCardID: intPtr(301)}) // already consumed
	bankBefore := s.Bank
	handBefore := s.Players[cur].Resources

	// Invalid choices do not consume picks.
	applyErr(t, s, cur, Command{Type: CmdChooseResource})
	applyErr(t, s, cur, Command{Type: CmdChooseResource, Resource: resourcePtr(Resource("gold"))})
	// Other players cannot act during the active player's card resolution.
	other := (cur + 1) % 3
	applyErr(t, s, other, Command{Type: CmdChooseResource, Resource: resourcePtr(Brick)})

	s, _ = applyOK(t, s, cur, Command{Type: CmdChooseResource, Resource: resourcePtr(Brick)})
	if s.PicksRemaining != 1 || s.Phase != PhaseYearOfPlenty {
		t.Fatalf("after first pick: picks=%d phase=%s", s.PicksRemaining, s.Phase)
	}
	if s.Players[cur].Resources.Brick != handBefore.Brick+1 || s.Bank.Brick != bankBefore.Brick-1 {
		t.Fatalf("first pick wrong: hand=%+v bank=%+v", s.Players[cur].Resources, s.Bank)
	}
	// The same resource can be chosen twice if the bank has copies.
	s, _ = applyOK(t, s, cur, Command{Type: CmdChooseResource, Resource: resourcePtr(Brick)})
	if s.PicksRemaining != 0 || s.Phase != PhaseRoll {
		t.Fatalf("after second pick: picks=%d phase=%s, want 0 and roll", s.PicksRemaining, s.Phase)
	}
	if s.Players[cur].Resources.Brick != handBefore.Brick+2 || s.Bank.Brick != bankBefore.Brick-2 {
		t.Fatalf("second pick wrong: hand=%+v bank=%+v", s.Players[cur].Resources, s.Bank)
	}
	// Picks are impossible after resuming.
	applyErr(t, s, cur, Command{Type: CmdChooseResource, Resource: resourcePtr(Brick)})

	// If the bank runs dry after the first pick, resolution ends early.
	s.Players[cur].DevCards = devCards(DevCard{ID: 302, Kind: DevYearOfPlenty, BoughtTurn: 0})
	s.DevPlayedThisTurn = false
	s.Turn++
	s.Phase = PhaseAction
	s.Bank = ResourceCounts{Ore: 1}
	s, _ = applyOK(t, s, cur, Command{Type: CmdPlayDev, DevCardID: intPtr(302)})
	if s.Phase != PhaseYearOfPlenty || s.PicksRemaining != 2 {
		t.Fatalf("second Year of Plenty did not start: phase=%s picks=%d", s.Phase, s.PicksRemaining)
	}
	applyErr(t, s, cur, Command{Type: CmdChooseResource, Resource: resourcePtr(Brick)}) // bank empty for brick
	s, _ = applyOK(t, s, cur, Command{Type: CmdChooseResource, Resource: resourcePtr(Ore)})
	if s.Phase != PhaseAction || s.PicksRemaining != 0 {
		t.Fatalf("dry bank did not end Year of Plenty: phase=%s picks=%d", s.Phase, s.PicksRemaining)
	}
	if s.Bank.Total() != 0 {
		t.Fatalf("bank total = %d, want 0", s.Bank.Total())
	}

	// With an empty bank the card cannot be played at all.
	s.Players[cur].DevCards = devCards(DevCard{ID: 303, Kind: DevYearOfPlenty, BoughtTurn: 0})
	s.DevPlayedThisTurn = false
	s.Turn++
	s.Phase = PhaseAction
	applyErr(t, s, cur, Command{Type: CmdPlayDev, DevCardID: intPtr(303)})
}

func TestMonopolyTransfersAllCopies(t *testing.T) {
	t.Parallel()

	s := readyAction(actionState(t, 3, 306))
	cur := s.Current
	opponents := []int{}
	for i := range 3 {
		if i != cur {
			opponents = append(opponents, i)
		}
	}
	resetEconomy(s)
	give(t, s, cur, ResourceCounts{Ore: 2})
	give(t, s, opponents[0], ResourceCounts{Ore: 3, Brick: 1, Grain: 2})
	give(t, s, opponents[1], ResourceCounts{Ore: 1, Wool: 2})
	giveDevCard(s, cur, DevCard{ID: 401, Kind: DevMonopoly, BoughtTurn: 0})
	bankBefore := s.Bank

	// Monopoly requires choosing a resource; a missing choice must not consume the card.
	applyErr(t, s, cur, Command{Type: CmdPlayDev, DevCardID: intPtr(401)})
	applyErr(t, s, cur, Command{Type: CmdPlayDev, DevCardID: intPtr(401), Resource: resourcePtr(Resource("gold"))})
	if len(s.Players[cur].DevCards) != 1 || s.DevPlayedThisTurn {
		t.Fatal("failed Monopoly consumed the card or marked it played")
	}

	s, events := applyOK(t, s, cur, Command{Type: CmdPlayDev, DevCardID: intPtr(401), Resource: resourcePtr(Ore)})
	if s.Players[cur].Resources.Ore != 6 {
		t.Fatalf("monopolist ore = %d, want 6", s.Players[cur].Resources.Ore)
	}
	for _, o := range opponents {
		if s.Players[o].Resources.Ore != 0 {
			t.Fatalf("opponent %d still has %d ore", o, s.Players[o].Resources.Ore)
		}
	}
	// Other resources and the bank are untouched.
	if s.Players[opponents[0]].Resources.Brick != 1 || s.Players[opponents[0]].Resources.Grain != 2 || s.Players[opponents[1]].Resources.Wool != 2 {
		t.Fatal("Monopoly touched non-chosen resources")
	}
	if s.Bank != bankBefore {
		t.Fatal("Monopoly changed the bank")
	}
	if s.Phase != PhaseAction {
		t.Fatalf("phase after Monopoly = %s, want action", s.Phase)
	}
	last := events[len(events)-1]
	if last.Type != "play_dev" || last.Card != DevMonopoly || last.Resource == nil || *last.Resource != Ore || last.Amount != 4 {
		t.Fatalf("Monopoly event = %+v", last)
	}
	// One dev card per turn: another card cannot be played now.
	giveDevCard(s, cur, DevCard{ID: 402, Kind: DevKnight, BoughtTurn: 0})
	applyErr(t, s, cur, Command{Type: CmdPlayDev, DevCardID: intPtr(402)})
	// Other players cannot play the active player's card.
	applyErr(t, s, opponents[0], Command{Type: CmdPlayDev, DevCardID: intPtr(402)})
	assertResourceConservation(t, s)
}

func TestHiddenVictoryPointsAndPurchaseWin(t *testing.T) {
	t.Parallel()

	s := readyAction(actionState(t, 3, 307))
	cur := s.Current
	other := (cur + 1) % 3
	clearBoardPieces(s)
	resetEconomy(s)
	// Public VP 8 via four cities.
	for v := range 4 {
		s.Cities[v] = s.Players[cur].ID
	}
	// One hidden VP card and a public hand of 1 ore for the opponent to see.
	giveDevCard(s, cur, DevCard{ID: 501, Kind: DevVictoryPoint, BoughtTurn: 0})
	give(t, s, cur, ResourceCounts{Wool: 1, Grain: 1, Ore: 1})
	// A hidden VP card for the opponent too, to check endgame reveals.
	giveDevCard(s, other, DevCard{ID: 502, Kind: DevVictoryPoint, BoughtTurn: 0})
	give(t, s, other, ResourceCounts{Ore: 2})
	// Make the very next development card a victory point card.
	s.DevDeck[len(s.DevDeck)-1] = DevVictoryPoint

	// Own view counts hidden VP; opponent view only shows public VP (8).
	own := s.View(ViewOptions{ViewerID: s.Players[cur].ID, HostID: s.Players[0].ID})
	if got := own.Players[cur].VictoryPoints; got != 9 {
		t.Fatalf("own VP = %d, want 9", got)
	}
	if got := own.Players[cur].PublicVictoryPoints; got != 8 {
		t.Fatalf("own public VP = %d, want 8", got)
	}
	opp := s.View(ViewOptions{ViewerID: s.Players[other].ID, HostID: s.Players[0].ID})
	if got := opp.Players[cur].VictoryPoints; got != 8 {
		t.Fatalf("opponent sees VP = %d, want public 8 (hidden VP must stay hidden)", got)
	}
	if opp.Players[other].VictoryPoints != 1 || opp.Players[cur].DevCards != nil {
		t.Fatalf("opponent view leaks hidden VP cards: %+v", opp.Players)
	}

	// Buying the VP card takes the active player to 10 and wins immediately,
	// even though the card was bought this turn.
	s, events := applyOK(t, s, cur, Command{Type: CmdBuyDev})
	if s.Phase != PhaseGameOver || s.Winner != cur {
		t.Fatalf("phase=%s winner=%d, want game over by %d", s.Phase, s.Winner, cur)
	}
	if s.trueVP(cur) != 10 {
		t.Fatalf("winner true VP = %d, want 10", s.trueVP(cur))
	}
	foundGameOver := false
	for _, e := range events {
		if e.Type == "game_over" {
			foundGameOver = true
		}
	}
	if !foundGameOver {
		t.Fatalf("events missing game_over: %+v", events)
	}
	// Endgame view reveals both players' true VP, hands and dev cards.
	revealed := s.View(ViewOptions{ViewerID: s.Players[other].ID, HostID: s.Players[0].ID})
	if revealed.Players[cur].VictoryPoints != 10 || revealed.Players[other].VictoryPoints != 1 {
		t.Fatalf("revealed VP = %d and %d, want 10 and 1", revealed.Players[cur].VictoryPoints, revealed.Players[other].VictoryPoints)
	}
	for _, p := range revealed.Players {
		if p.Resources == nil || p.DevCards == nil {
			t.Fatalf("player %s not revealed at endgame: %+v", p.Name, p)
		}
	}
	if len(revealed.Players[cur].DevCards) != 2 {
		t.Fatalf("winner dev cards revealed = %d, want 2", len(revealed.Players[cur].DevCards))
	}
}

func TestDevCardsUnplayableDuringSetup(t *testing.T) {
	t.Parallel()

	s := newTestGame(t, 3, 309)
	cur := s.Current
	giveDevCard(s, cur, DevCard{ID: 601, Kind: DevKnight, BoughtTurn: 0})
	applyErr(t, s, cur, Command{Type: CmdPlayDev, DevCardID: intPtr(601)})
	// Setup placement is still possible afterwards.
	legal := s.legalFor(cur)
	_, _ = applyOK(t, s, cur, Command{Type: CmdPlaceSettlement, Vertex: intPtr(legal.SettlementVertices[0])})
}
