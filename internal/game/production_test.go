package game

import (
	"strings"
	"testing"
)

func clearBoardPieces(s *State) {
	for i := range s.Roads {
		s.Roads[i] = ""
	}
	for i := range s.Settlements {
		s.Settlements[i] = ""
		s.Cities[i] = ""
	}
}

func TestProductionRespectsBuildingsRobberAndBank(t *testing.T) {
	t.Parallel()

	s := actionState(t, 3, 55)
	clearBoardPieces(s)
	resetEconomy(s)
	hexID := -1
	for _, h := range s.Board.Hexes {
		if h.Number != 0 && h.ID != s.RobberHex {
			hexID = h.ID
			break
		}
	}
	h := s.Board.Hexes[hexID]
	res, ok := terrainResource(h.Terrain)
	if !ok {
		t.Fatal("chosen hex has no resource")
	}
	// Alice gets a settlement (1 card), Bob a city (2 cards) on the rolled hex.
	s.Settlements[h.Vertices[0]] = s.Players[0].ID
	s.Cities[h.Vertices[1]] = s.Players[1].ID
	s.RobberHex = s.Board.Desert
	bankBefore := s.Bank

	gains := s.produce(h.Number)
	want := []ProductionGain{
		{Player: 0, Resources: ResourceCounts{}.With(res, 1)},
		{Player: 1, Resources: ResourceCounts{}.With(res, 2)},
	}
	if len(gains) != 2 || gains[0] != want[0] || gains[1] != want[1] {
		t.Fatalf("gains = %+v, want %+v", gains, want)
	}
	if s.Players[0].Resources.Get(res) != 1 || s.Players[1].Resources.Get(res) != 2 {
		t.Fatalf("hands not credited: %+v, %+v", s.Players[0].Resources, s.Players[1].Resources)
	}
	if got := s.Bank.Get(res); got != bankBefore.Get(res)-3 {
		t.Fatalf("bank %s = %d, want %d", res, got, bankBefore.Get(res)-3)
	}

	// Robber on the hex blocks all production.
	s.RobberHex = hexID
	s.Players[0].Resources = ResourceCounts{}
	s.Players[1].Resources = ResourceCounts{}
	bankBefore = s.Bank
	if gains := s.produce(h.Number); len(gains) != 0 {
		t.Fatalf("robber hex produced %+v", gains)
	}
	if s.Bank != bankBefore {
		t.Fatal("bank changed while robber blocked production")
	}

	// Bank shortage: if the bank cannot cover total demand for a resource,
	// nobody receives that resource.
	s.RobberHex = s.Board.Desert
	s.Bank = s.Bank.With(res, -s.Bank.Get(res)).With(res, 2) // only 2 copies, demand is 3
	s.Players[0].Resources = ResourceCounts{}
	s.Players[1].Resources = ResourceCounts{}
	gains = s.produce(h.Number)
	if len(gains) != 0 {
		t.Fatalf("short bank still produced %+v", gains)
	}
	if s.Players[0].Resources != (ResourceCounts{}) || s.Players[1].Resources != (ResourceCounts{}) {
		t.Fatal("players were paid despite bank shortage")
	}
	if s.Bank.Get(res) != 2 {
		t.Fatalf("short bank changed: %d", s.Bank.Get(res))
	}

	// With exactly enough in the bank, everyone is paid.
	s.Bank = s.Bank.With(res, 3-s.Bank.Get(res))
	gains = s.produce(h.Number)
	if len(gains) != 2 || s.Bank.Get(res) != 0 {
		t.Fatalf("exact bank production = %+v, bank=%d", gains, s.Bank.Get(res))
	}
}

func TestSevenDiscardRobberAndSteal(t *testing.T) {
	t.Parallel()

	s := actionState(t, 3, 77)
	clearBoardPieces(s)
	resetEconomy(s)
	active := s.Current
	opponents := []int{}
	for i := range 3 {
		if i != active {
			opponents = append(opponents, i)
		}
	}
	// Active holds 8 cards, first opponent 5, second opponent 9.
	give(t, s, active, ResourceCounts{Brick: 4, Lumber: 4})
	give(t, s, opponents[0], ResourceCounts{Wool: 3, Grain: 2})
	give(t, s, opponents[1], ResourceCounts{Ore: 5, Brick: 4})

	forceNextRoll(s, 7)
	s, events := applyOK(t, s, active, Command{Type: CmdRoll})
	if len(events) == 0 || events[0].Type != "roll" || events[0].Dice[0]+events[0].Dice[1] != 7 {
		t.Fatalf("roll events = %+v", events)
	}
	if s.Phase != PhaseDiscard {
		t.Fatalf("phase = %s, want discard", s.Phase)
	}
	wantPending := make([]int, 3)
	wantPending[active] = 4
	wantPending[opponents[1]] = 4
	for i := range wantPending {
		if s.PendingDiscards[i] != wantPending[i] {
			t.Fatalf("pending discards = %v, want %v", s.PendingDiscards, wantPending)
		}
	}
	if s.legalFor(active).OweDiscard != 4 || s.legalFor(opponents[0]).OweDiscard != 0 {
		t.Fatal("owe-discard hints wrong")
	}
	// Rolling, ending turn, and moving the robber are all blocked while discards are pending.
	applyErr(t, s, active, Command{Type: CmdRoll})
	applyErr(t, s, active, Command{Type: CmdEndTurn})
	applyErr(t, s, active, Command{Type: CmdMoveRobber, Hex: intPtr(s.Board.Desert)})

	// The player with five cards cannot discard.
	applyErr(t, s, opponents[0], Command{Type: CmdDiscard, Resources: &ResourceCounts{Wool: 2}})
	// Wrong totals and cards not held are rejected.
	applyErr(t, s, active, Command{Type: CmdDiscard, Resources: &ResourceCounts{Brick: 1, Lumber: 1}})
	applyErr(t, s, active, Command{Type: CmdDiscard, Resources: &ResourceCounts{Wool: 2, Grain: 2}})
	// Valid discards.
	bankBefore := s.Bank
	s, _ = applyOK(t, s, active, Command{Type: CmdDiscard, Resources: &ResourceCounts{Brick: 2, Lumber: 2}})
	if s.Phase != PhaseDiscard {
		t.Fatalf("phase after first discard = %s, want discard", s.Phase)
	}
	if s.Players[active].Resources != (ResourceCounts{Brick: 2, Lumber: 2}) {
		t.Fatalf("hand after discard = %+v", s.Players[active].Resources)
	}
	if s.Bank.Brick != bankBefore.Brick+2 || s.Bank.Lumber != bankBefore.Lumber+2 {
		t.Fatal("discarded cards did not return to the bank")
	}
	// The last owing player discards and unlocks robber movement.
	s, _ = applyOK(t, s, opponents[1], Command{Type: CmdDiscard, Resources: &ResourceCounts{Ore: 2, Brick: 2}})
	if s.Phase != PhaseMoveRobber {
		t.Fatalf("phase after all discards = %s, want move_robber", s.Phase)
	}

	// Prepare a hex next to two opponents: the active player will steal there.
	targetHex := -1
	for _, h := range s.Board.Hexes {
		if h.ID == s.RobberHex {
			continue
		}
		// Clear vertices we use; choose two belonging to opponents-to-be.
		targetHex = h.ID
		break
	}
	h := s.Board.Hexes[targetHex]
	s.Settlements[h.Vertices[0]] = s.Players[opponents[0]].ID
	s.Settlements[h.Vertices[1]] = s.Players[opponents[1]].ID
	// Ensure both opponents hold at least one card; the opponents just discarded some.
	if s.resourceTotal(opponents[0]) == 0 {
		give(t, s, opponents[0], ResourceCounts{Wool: 1})
	}
	if s.resourceTotal(opponents[1]) == 0 {
		give(t, s, opponents[1], ResourceCounts{Grain: 1})
	}
	// Moving to the same hex is rejected.
	applyErr(t, s, active, Command{Type: CmdMoveRobber, Hex: intPtr(s.RobberHex)})
	s, events = applyOK(t, s, active, Command{Type: CmdMoveRobber, Hex: intPtr(targetHex)})
	if s.RobberHex != targetHex {
		t.Fatal("robber did not move")
	}
	if len(events) != 1 || events[0].Type != "robber" {
		t.Fatalf("robber events = %+v", events)
	}
	if s.Phase != PhaseSteal {
		t.Fatalf("phase after robber move = %s, want steal", s.Phase)
	}
	if len(s.StealTargets) != 2 {
		t.Fatalf("steal targets = %v, want both opponents", s.StealTargets)
	}
	// Choosing a player who is not adjacent or not in targets is rejected.
	applyErr(t, s, active, Command{Type: CmdSteal, Target: intPtr(active)})

	beforeTarget := s.Players[opponents[0]].Resources
	beforeActor := s.Players[active].Resources
	s, events = applyOK(t, s, active, Command{Type: CmdSteal, Target: intPtr(opponents[0])})
	if s.Phase != PhaseAction {
		t.Fatalf("phase after steal = %s, want action", s.Phase)
	}
	if got := s.Players[opponents[0]].Resources.Total(); got != beforeTarget.Total()-1 {
		t.Fatalf("victim cards = %d, want %d", got, beforeTarget.Total()-1)
	}
	if got := s.Players[active].Resources.Total(); got != beforeActor.Total()+1 {
		t.Fatalf("thief cards = %d, want %d", got, beforeActor.Total()+1)
	}
	if len(events) != 1 || events[0].Type != "steal" || events[0].Resource != nil {
		t.Fatalf("steal events leaked or malformed: %+v", events)
	}
	logText := s.Log[len(s.Log)-1].Text
	for _, res := range ResourceOrder {
		if strings.Contains(logText, string(res)) {
			t.Fatalf("steal log leaks stolen resource: %q", logText)
		}
	}
	assertResourceConservation(t, s)
}

func TestSevenWithNoDiscardsGoesStraightToRobber(t *testing.T) {
	t.Parallel()

	s := actionState(t, 3, 88)
	clearBoardPieces(s)
	resetEconomy(s)
	for i := range s.Players {
		s.Players[i].Resources = ResourceCounts{Brick: 3, Lumber: 3} // six cards each
	}
	active := s.Current
	forceNextRoll(s, 7)
	s, _ = applyOK(t, s, active, Command{Type: CmdRoll})
	if s.Phase != PhaseMoveRobber {
		t.Fatalf("phase = %s, want move_robber", s.Phase)
	}
	if s.PendingDiscards[active] != 0 || s.PendingDiscards[(active+1)%3] != 0 {
		t.Fatalf("pending discards = %v, want none", s.PendingDiscards)
	}
	// Move to an empty hex: no steal targets, so the game returns to action.
	target := s.Board.Desert
	if target == s.RobberHex {
		target = (s.RobberHex + 1) % len(s.Board.Hexes)
	}
	s, _ = applyOK(t, s, active, Command{Type: CmdMoveRobber, Hex: intPtr(target)})
	if s.Phase != PhaseAction {
		t.Fatalf("phase after empty robber move = %s, want action", s.Phase)
	}
}

func TestSevenDiscardRequirement(t *testing.T) {
	t.Parallel()

	cases := []struct {
		cards int
		want  int
	}{
		{0, 0}, {7, 0}, {8, 4}, {9, 4}, {10, 5}, {11, 5}, {12, 6}, {21, 10},
	}
	for _, tc := range cases {
		if got := discardRequirement(tc.cards); got != tc.want {
			t.Errorf("discardRequirement(%d) = %d, want %d", tc.cards, got, tc.want)
		}
	}
}
