package game

import (
	"fmt"
	"strings"

	"github.com/kalebsmith/unsettled-settlers/internal/rng"
)

// InvalidError is a rule violation with a message that is safe to show to the
// player who sent the command.
type InvalidError struct {
	Reason string
}

func (e *InvalidError) Error() string { return e.Reason }

func invalid(format string, args ...any) error {
	return &InvalidError{Reason: fmt.Sprintf(format, args...)}
}

// CommandType enumerates player intents.
type CommandType string

// Command types accepted by Apply. CommandType-prefixed names form the TS
// union; Cmd* aliases keep call sites terse.
const (
	CommandTypePlaceSettlement CommandType = "place_settlement"
	CommandTypePlaceRoad       CommandType = "place_road"
	CommandTypeBuildRoad       CommandType = "build_road"
	CommandTypeBuildSettlement CommandType = "build_settlement"
	CommandTypeBuildCity       CommandType = "build_city"
	CommandTypeBuyDev          CommandType = "buy_dev"
	CommandTypePlayDev         CommandType = "play_dev"
	CommandTypeChooseResource  CommandType = "choose_resource"
	CommandTypeDiscard         CommandType = "discard"
	CommandTypeMoveRobber      CommandType = "move_robber"
	CommandTypeSteal           CommandType = "steal"
	CommandTypeRoll            CommandType = "roll"
	CommandTypeEndTurn         CommandType = "end_turn"
	CommandTypeBankTrade       CommandType = "bank_trade"
	CommandTypeCreateOffer     CommandType = "create_offer"
	CommandTypeCancelOffer     CommandType = "cancel_offer"
	CommandTypeAcceptOffer     CommandType = "accept_offer"
)

// Command aliases.
const (
	CmdPlaceSettlement = CommandTypePlaceSettlement
	CmdPlaceRoad       = CommandTypePlaceRoad
	CmdBuildRoad       = CommandTypeBuildRoad
	CmdBuildSettlement = CommandTypeBuildSettlement
	CmdBuildCity       = CommandTypeBuildCity
	CmdBuyDev          = CommandTypeBuyDev
	CmdPlayDev         = CommandTypePlayDev
	CmdChooseResource  = CommandTypeChooseResource
	CmdDiscard         = CommandTypeDiscard
	CmdMoveRobber      = CommandTypeMoveRobber
	CmdSteal           = CommandTypeSteal
	CmdRoll            = CommandTypeRoll
	CmdEndTurn         = CommandTypeEndTurn
	CmdBankTrade       = CommandTypeBankTrade
	CmdCreateOffer     = CommandTypeCreateOffer
	CmdCancelOffer     = CommandTypeCancelOffer
	CmdAcceptOffer     = CommandTypeAcceptOffer
)

// OfferInput describes a domestic trade proposal.
type OfferInput struct {
	Give   ResourceCounts `json:"give"`
	Want   ResourceCounts `json:"want"`
	Target *int           `json:"target,omitempty"`
}

// Command is one player intent. Pointer fields distinguish "not supplied"
// from legitimate zero values such as vertex 0.
type Command struct {
	Type      CommandType     `json:"type"`
	Vertex    *int            `json:"vertex,omitempty"`
	Edge      *int            `json:"edge,omitempty"`
	Hex       *int            `json:"hex,omitempty"`
	Target    *int            `json:"target,omitempty"`
	Give      *Resource       `json:"give,omitempty"`
	Receive   *Resource       `json:"receive,omitempty"`
	Resource  *Resource       `json:"resource,omitempty"`
	DevCardID *int            `json:"devCardId,omitempty"`
	Resources *ResourceCounts `json:"resources,omitempty"`
	Offer     *OfferInput     `json:"offer,omitempty"`
	OfferID   *int            `json:"offerId,omitempty"`
}

// Apply validates and applies a command from actorID. It never mutates the
// receiver: on success it returns a new state, the events to animate and nil.
func (s *State) Apply(actorID string, cmd Command) (*State, []Event, error) {
	if s.Phase == PhaseGameOver {
		return nil, nil, invalid("the game is already over")
	}
	actor := s.playerIndex(actorID)
	if actor < 0 {
		return nil, nil, invalid("you are not seated in this game")
	}
	next := s.Clone()
	r := newRNG(next.RNGState)
	events := []Event{}
	err := next.apply(actor, cmd, r, &events)
	if err != nil {
		return nil, nil, err
	}
	next.RNGState = r.State()
	if events == nil {
		events = []Event{}
	}
	return next, events, nil
}

func (s *State) apply(actor int, cmd Command, r *rng.SplitMix, events *[]Event) error {
	switch cmd.Type {
	case CmdPlaceSettlement:
		return s.placeSetupSettlement(actor, cmd, events)
	case CmdPlaceRoad:
		return s.placeSetupRoad(actor, cmd, events)
	case CmdRoll:
		return s.roll(actor, r, events)
	case CmdDiscard:
		return s.discard(actor, cmd, events)
	case CmdMoveRobber:
		return s.moveRobber(actor, cmd, events)
	case CmdSteal:
		return s.steal(actor, cmd, r, events)
	case CmdBuildRoad:
		return s.buildRoad(actor, cmd, events)
	case CmdBuildSettlement:
		return s.buildSettlement(actor, cmd, events)
	case CmdBuildCity:
		return s.buildCity(actor, cmd, events)
	case CmdBuyDev:
		return s.buyDev(actor, events)
	case CmdPlayDev:
		return s.playDev(actor, cmd, events)
	case CmdChooseResource:
		return s.chooseResource(actor, cmd, events)
	case CmdEndTurn:
		return s.endTurn(actor, events)
	case CmdBankTrade:
		return s.bankTrade(actor, cmd, events)
	case CmdCreateOffer:
		return s.createOffer(actor, cmd, events)
	case CmdCancelOffer:
		return s.cancelOffer(actor, cmd, events)
	case CmdAcceptOffer:
		return s.acceptOffer(actor, cmd, events)
	default:
		return invalid("unknown command %q", cmd.Type)
	}
}

func (s *State) requireCurrent(actor int) error {
	if s.Current != actor {
		return invalid("it is not your turn")
	}
	return nil
}

func (s *State) requirePhase(want Phase) error {
	if s.Phase != want {
		return invalid("you cannot do that right now")
	}
	return nil
}

func requireInt(v *int, name string) (int, error) {
	if v == nil {
		return 0, invalid("missing %s", name)
	}
	return *v, nil
}

func requireResource(v *Resource, name string) (Resource, error) {
	if v == nil {
		return "", invalid("missing %s", name)
	}
	res, ok := ParseResource(string(*v))
	if !ok {
		return "", invalid("unknown resource %q", *v)
	}
	return res, nil
}

// spend removes a cost from a player's hand and returns the cards to the bank.
func (s *State) spend(player int, cost ResourceCounts) {
	s.Players[player].Resources = s.Players[player].Resources.Sub(cost)
	s.Bank = s.Bank.Add(cost)
}

func formatCounts(c ResourceCounts, singular bool) string {
	var parts []string
	for _, r := range ResourceOrder {
		n := c.Get(r)
		if n == 0 {
			continue
		}
		word := string(r)
		if !singular || n > 1 {
			switch r {
			case Brick:
				word = "bricks"
			case Lumber:
				word = "lumber"
			case Wool:
				word = "wool"
			case Grain:
				word = "grain"
			case Ore:
				word = "ore"
			}
		}
		parts = append(parts, fmt.Sprintf("%d %s", n, word))
	}
	if len(parts) == 0 {
		return "nothing"
	}
	return strings.Join(parts, ", ")
}

func (s *State) hexName(hexID int) string {
	h := s.Board.Hexes[hexID]
	if h.Number == 0 {
		return "the desert"
	}
	return fmt.Sprintf("%s %d", h.Terrain, h.Number)
}

func (s *State) placeSetupSettlement(actor int, cmd Command, events *[]Event) error {
	if s.Phase != PhaseSetupSettlement {
		return invalid("you cannot place a settlement right now")
	}
	if err := s.requireCurrent(actor); err != nil {
		return err
	}
	v, err := requireInt(cmd.Vertex, "vertex")
	if err != nil {
		return err
	}
	if v < 0 || v >= len(s.Board.Vertices) {
		return invalid("that intersection does not exist")
	}
	if s.Players[actor].SettlementsLeft <= 0 {
		return invalid("you have no settlements left")
	}
	if !s.canPlaceSettlement(v) {
		return invalid("settlements must be two intersections apart and on an empty intersection")
	}
	s.Settlements[v] = s.Players[actor].ID
	s.Players[actor].SettlementsLeft--
	s.SetupSettlement = v
	s.Phase = PhaseSetupRoad
	*events = append(*events, Event{Type: "build_settlement", Actor: actor, Vertex: intPtr(v)})
	s.addLog(s.Players[actor].Name+" placed a settlement.", "build")
	// The second settlement in the snake draft grants starting resources.
	if s.SetupIndex >= len(s.Players) {
		got := s.grantSetupResources(actor, v)
		if !got.Empty() {
			s.addLog(fmt.Sprintf("%s received %s from their second settlement.", s.Players[actor].Name, formatCounts(got, true)), "roll")
		}
	}
	return nil
}

func (s *State) placeSetupRoad(actor int, cmd Command, events *[]Event) error {
	if s.Phase != PhaseSetupRoad {
		return invalid("you cannot place a road right now")
	}
	if err := s.requireCurrent(actor); err != nil {
		return err
	}
	e, err := requireInt(cmd.Edge, "edge")
	if err != nil {
		return err
	}
	if e < 0 || e >= len(s.Board.Edges) {
		return invalid("that path does not exist")
	}
	if s.Players[actor].RoadsLeft <= 0 {
		return invalid("you have no roads left")
	}
	adjacent := false
	if s.SetupSettlement >= 0 {
		for _, eid := range s.Board.Vertices[s.SetupSettlement].Edges {
			if eid == e {
				adjacent = true
				break
			}
		}
	}
	if !adjacent {
		return invalid("the road must touch the settlement you just placed")
	}
	if s.Roads[e] != "" {
		return invalid("that path already has a road")
	}
	s.Roads[e] = s.Players[actor].ID
	s.Players[actor].RoadsLeft--
	*events = append(*events, Event{Type: "build_road", Actor: actor, Edge: intPtr(e)})
	s.addLog(s.Players[actor].Name+" placed a road.", "build")

	s.SetupIndex++
	if s.SetupIndex >= len(s.SetupOrder) {
		s.SetupSettlement = -1
		s.Current = s.StartPlayer
		s.Turn = 1
		s.Phase = PhaseRoll
		s.DevPlayedThisTurn = false
		s.addLog(fmt.Sprintf("Setup is complete. %s begins the first turn.", s.Players[s.StartPlayer].Name), "system")
		return nil
	}
	s.SetupSettlement = -1
	s.Current = s.SetupOrder[s.SetupIndex]
	s.Phase = PhaseSetupSettlement
	return nil
}

func (s *State) roll(actor int, r *rng.SplitMix, events *[]Event) error {
	if s.Phase != PhaseRoll {
		return invalid("you cannot roll the dice right now")
	}
	if err := s.requireCurrent(actor); err != nil {
		return err
	}
	d1, d2 := r.IntN(6)+1, r.IntN(6)+1
	sum := d1 + d2
	s.Dice = []int{d1, d2}
	*events = append(*events, Event{Type: "roll", Actor: actor, Dice: []int{d1, d2}})

	if sum == 7 {
		any := false
		s.PendingDiscards = make([]int, len(s.Players))
		for i := range s.Players {
			owed := discardRequirement(s.resourceTotal(i))
			s.PendingDiscards[i] = owed
			if owed > 0 {
				any = true
			}
		}
		s.ResumePhase = PhaseAction
		s.addLog(fmt.Sprintf("%s rolled 7 — the robber stirs.", s.Players[actor].Name), "roll")
		if any {
			s.Phase = PhaseDiscard
		} else {
			s.Phase = PhaseMoveRobber
		}
		return nil
	}

	gains := s.produce(sum)
	if len(gains) > 0 {
		*events = append(*events, Event{Type: "produce", Actor: actor, Dice: []int{d1, d2}, Amount: sum, Gains: gains})
		var parts []string
		for _, g := range gains {
			parts = append(parts, fmt.Sprintf("%s got %s", s.Players[g.Player].Name, formatCounts(g.Resources, true)))
		}
		s.addLog(fmt.Sprintf("%s rolled %d. %s.", s.Players[actor].Name, sum, strings.Join(parts, "; ")), "roll")
	} else {
		s.addLog(fmt.Sprintf("%s rolled %d — no production.", s.Players[actor].Name, sum), "roll")
	}
	s.Phase = PhaseAction
	return nil
}

func (s *State) discard(actor int, cmd Command, events *[]Event) error {
	if s.Phase != PhaseDiscard {
		return invalid("no one needs to discard right now")
	}
	owed := s.PendingDiscards[actor]
	if owed <= 0 {
		return invalid("you do not need to discard")
	}
	if cmd.Resources == nil {
		return invalid("choose the cards to discard")
	}
	picked := *cmd.Resources
	if picked.AnyNegative() {
		return invalid("you cannot discard a negative number of cards")
	}
	if picked.Total() != owed {
		return invalid("you must discard exactly %d cards", owed)
	}
	hand := s.Players[actor].Resources
	if !hand.Covers(picked) {
		return invalid("you do not have those cards")
	}
	s.Players[actor].Resources = hand.Sub(picked)
	s.Bank = s.Bank.Add(picked)
	s.PendingDiscards[actor] = 0
	*events = append(*events, Event{Type: "discard", Actor: actor, Amount: owed})
	s.addLog(fmt.Sprintf("%s discarded %d cards (%s).", s.Players[actor].Name, owed, formatCounts(picked, true)), "roll")

	remaining := false
	for _, n := range s.PendingDiscards {
		if n > 0 {
			remaining = true
			break
		}
	}
	if !remaining {
		s.Phase = PhaseMoveRobber
		s.addLog(fmt.Sprintf("%s must move the robber.", s.Players[s.Current].Name), "system")
	}
	return nil
}

func (s *State) moveRobber(actor int, cmd Command, events *[]Event) error {
	if s.Phase != PhaseMoveRobber {
		return invalid("the robber cannot move right now")
	}
	if err := s.requireCurrent(actor); err != nil {
		return err
	}
	h, err := requireInt(cmd.Hex, "hex")
	if err != nil {
		return err
	}
	if h < 0 || h >= len(s.Board.Hexes) {
		return invalid("that hex does not exist")
	}
	if h == s.RobberHex {
		return invalid("the robber must move to a different hex")
	}
	s.RobberHex = h
	*events = append(*events, Event{Type: "robber", Actor: actor, Hex: intPtr(h)})
	s.addLog(fmt.Sprintf("%s moved the robber to %s.", s.Players[actor].Name, s.hexName(h)), "robber")

	targets := s.stealTargetsFor(actor, h)
	if len(targets) > 0 {
		s.StealTargets = targets
		s.Phase = PhaseSteal
		return nil
	}
	s.resumeAfterInterrupt()
	return nil
}

func (s *State) steal(actor int, cmd Command, r *rng.SplitMix, events *[]Event) error {
	if s.Phase != PhaseSteal {
		return invalid("there is no one to steal from right now")
	}
	if err := s.requireCurrent(actor); err != nil {
		return err
	}
	target, err := requireInt(cmd.Target, "target")
	if err != nil {
		return err
	}
	allowed := false
	for _, t := range s.StealTargets {
		if t == target {
			allowed = true
			break
		}
	}
	if !allowed {
		return invalid("you can only steal from a player next to the robber with cards in hand")
	}
	total := s.resourceTotal(target)
	if total == 0 {
		return invalid("that player has no resource cards")
	}
	pick := r.IntN(total)
	var stolen Resource
	for _, res := range ResourceOrder {
		n := s.Players[target].Resources.Get(res)
		if pick < n {
			stolen = res
			break
		}
		pick -= n
	}
	if stolen == "" {
		return invalid("that player has no resource cards")
	}
	s.Players[target].Resources = s.Players[target].Resources.With(stolen, -1)
	s.Players[actor].Resources = s.Players[actor].Resources.With(stolen, 1)
	// The stolen resource is intentionally omitted from the public event.
	*events = append(*events, Event{Type: "steal", Actor: actor, Target: intPtr(target), Amount: 1})
	s.addLog(fmt.Sprintf("%s stole a card from %s.", s.Players[actor].Name, s.Players[target].Name), "robber")
	s.resumeAfterInterrupt()
	return nil
}

// resumeAfterInterrupt returns to the phase that was paused for a robber move
// or a development-card resolution.
func (s *State) resumeAfterInterrupt() {
	phase := s.ResumePhase
	if phase == "" {
		phase = PhaseAction
	}
	s.Phase = phase
	s.ResumePhase = ""
	s.StealTargets = nil
	s.RoadsRemaining = 0
	s.PicksRemaining = 0
}

func (s *State) buildRoad(actor int, cmd Command, events *[]Event) error {
	if s.Phase != PhaseAction && s.Phase != PhaseRoadBuilding {
		return invalid("you cannot build a road right now")
	}
	if err := s.requireCurrent(actor); err != nil {
		return err
	}
	e, err := requireInt(cmd.Edge, "edge")
	if err != nil {
		return err
	}
	if e < 0 || e >= len(s.Board.Edges) {
		return invalid("that path does not exist")
	}
	if s.Players[actor].RoadsLeft <= 0 {
		return invalid("you have no roads left in your supply")
	}
	if !s.roadConnects(actor, e) {
		return invalid("a new road must connect to your road network and cannot pass an opponent's building")
	}
	free := s.Phase == PhaseRoadBuilding
	if !free && !s.Players[actor].Resources.Covers(CostRoad) {
		return invalid("a road costs 1 brick and 1 lumber")
	}
	if !free {
		s.spend(actor, CostRoad)
	}
	s.Roads[e] = s.Players[actor].ID
	s.Players[actor].RoadsLeft--
	*events = append(*events, Event{Type: "build_road", Actor: actor, Edge: intPtr(e), Amount: costAmount(free, 2)})
	s.addLog(s.Players[actor].Name+" built a road.", "build")
	s.updateLongestRoad()
	if s.finishIfWon(actor, events) {
		return nil
	}
	if free {
		s.RoadsRemaining--
		if s.RoadsRemaining <= 0 || s.Players[actor].RoadsLeft <= 0 || len(s.buildableRoads(actor)) == 0 {
			s.resumeAfterInterrupt()
		}
		return nil
	}
	s.pruneOffers()
	return nil
}

func costAmount(free bool, cost int) int {
	if free {
		return 0
	}
	return cost
}

func (s *State) buildSettlement(actor int, cmd Command, events *[]Event) error {
	if err := s.requirePhase(PhaseAction); err != nil {
		return err
	}
	if err := s.requireCurrent(actor); err != nil {
		return err
	}
	v, err := requireInt(cmd.Vertex, "vertex")
	if err != nil {
		return err
	}
	if v < 0 || v >= len(s.Board.Vertices) {
		return invalid("that intersection does not exist")
	}
	if s.Players[actor].SettlementsLeft <= 0 {
		return invalid("you have no settlements left in your supply")
	}
	if !s.Players[actor].Resources.Covers(CostSettlement) {
		return invalid("a settlement costs 1 brick, 1 lumber, 1 wool and 1 grain")
	}
	if !s.canBuildSettlementAt(actor, v) {
		return invalid("a new settlement must connect to your road network and respect the distance rule")
	}
	s.spend(actor, CostSettlement)
	s.Settlements[v] = s.Players[actor].ID
	s.Players[actor].SettlementsLeft--
	*events = append(*events, Event{Type: "build_settlement", Actor: actor, Vertex: intPtr(v)})
	s.addLog(s.Players[actor].Name+" built a settlement.", "build")
	s.pruneOffers()
	s.updateLongestRoad()
	s.finishIfWon(actor, events)
	return nil
}

func (s *State) buildCity(actor int, cmd Command, events *[]Event) error {
	if err := s.requirePhase(PhaseAction); err != nil {
		return err
	}
	if err := s.requireCurrent(actor); err != nil {
		return err
	}
	v, err := requireInt(cmd.Vertex, "vertex")
	if err != nil {
		return err
	}
	if v < 0 || v >= len(s.Board.Vertices) {
		return invalid("that intersection does not exist")
	}
	if s.Settlements[v] != s.Players[actor].ID {
		return invalid("you can only upgrade your own settlement")
	}
	if s.Players[actor].CitiesLeft <= 0 {
		return invalid("you have no cities left in your supply")
	}
	if !s.Players[actor].Resources.Covers(CostCity) {
		return invalid("a city costs 2 grain and 3 ore")
	}
	s.spend(actor, CostCity)
	s.Settlements[v] = ""
	s.Cities[v] = s.Players[actor].ID
	s.Players[actor].CitiesLeft--
	s.Players[actor].SettlementsLeft++
	*events = append(*events, Event{Type: "build_city", Actor: actor, Vertex: intPtr(v)})
	s.addLog(s.Players[actor].Name+" upgraded a settlement to a city.", "build")
	s.pruneOffers()
	s.finishIfWon(actor, events)
	return nil
}

func (s *State) buyDev(actor int, events *[]Event) error {
	if err := s.requirePhase(PhaseAction); err != nil {
		return err
	}
	if err := s.requireCurrent(actor); err != nil {
		return err
	}
	if len(s.DevDeck) == 0 {
		return invalid("there are no development cards left")
	}
	if !s.Players[actor].Resources.Covers(CostDevCard) {
		return invalid("a development card costs 1 wool, 1 grain and 1 ore")
	}
	s.spend(actor, CostDevCard)
	top := s.DevDeck[len(s.DevDeck)-1]
	s.DevDeck = s.DevDeck[:len(s.DevDeck)-1]
	card := DevCard{ID: s.NextDevID, Kind: top, BoughtTurn: s.Turn}
	s.NextDevID++
	s.Players[actor].DevCards = append(s.Players[actor].DevCards, card)
	// The card's kind is private; the event and log deliberately omit it.
	*events = append(*events, Event{Type: "buy_dev", Actor: actor})
	s.addLog(s.Players[actor].Name+" bought a development card.", "build")
	s.pruneOffers()
	s.finishIfWon(actor, events)
	return nil
}

func (s *State) playDev(actor int, cmd Command, events *[]Event) error {
	if err := s.requireCurrent(actor); err != nil {
		return err
	}
	if s.Phase != PhaseRoll && s.Phase != PhaseAction {
		return invalid("you cannot play a development card right now")
	}
	if s.DevPlayedThisTurn {
		return invalid("you may only play one development card per turn")
	}
	id, err := requireInt(cmd.DevCardID, "devCardId")
	if err != nil {
		return err
	}
	cards := s.Players[actor].DevCards
	idx := -1
	for i, c := range cards {
		if c.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return invalid("you do not have that development card")
	}
	if !s.cardPlayable(actor, idx) {
		return invalid("that development card cannot be played right now")
	}
	card := cards[idx]
	resume := s.Phase
	// Remove the card from hand.
	s.Players[actor].DevCards = append(cards[:idx], cards[idx+1:]...)
	s.DevPlayedThisTurn = true

	switch card.Kind {
	case DevKnight:
		s.Players[actor].PlayedKnights++
		*events = append(*events, Event{Type: "play_dev", Actor: actor, Card: DevKnight})
		s.addLog(fmt.Sprintf("%s played a Knight.", s.Players[actor].Name), "dev")
		s.updateLargestArmy()
		if s.finishIfWon(actor, events) {
			return nil
		}
		s.ResumePhase = resume
		s.Phase = PhaseMoveRobber
		return nil
	case DevRoadBuilding:
		*events = append(*events, Event{Type: "play_dev", Actor: actor, Card: DevRoadBuilding})
		s.addLog(fmt.Sprintf("%s played Road Building and may place two free roads.", s.Players[actor].Name), "dev")
		s.ResumePhase = resume
		s.RoadsRemaining = 2
		s.Phase = PhaseRoadBuilding
		return nil
	case DevYearOfPlenty:
		*events = append(*events, Event{Type: "play_dev", Actor: actor, Card: DevYearOfPlenty})
		s.addLog(fmt.Sprintf("%s played Year of Plenty and may take two resources from the bank.", s.Players[actor].Name), "dev")
		s.ResumePhase = resume
		s.PicksRemaining = 2
		s.Phase = PhaseYearOfPlenty
		return nil
	case DevMonopoly:
		res, err := requireResource(cmd.Resource, "resource")
		if err != nil {
			return err
		}
		collected := 0
		for i := range s.Players {
			if i == actor {
				continue
			}
			n := s.Players[i].Resources.Get(res)
			if n == 0 {
				continue
			}
			s.Players[i].Resources = s.Players[i].Resources.With(res, -n)
			s.Players[actor].Resources = s.Players[actor].Resources.With(res, n)
			collected += n
		}
		*events = append(*events, Event{Type: "play_dev", Actor: actor, Card: DevMonopoly, Resource: resourcePtr(res), Amount: collected})
		s.addLog(fmt.Sprintf("%s played Monopoly on %s and collected %d cards.", s.Players[actor].Name, res, collected), "dev")
		return nil
	default:
		return invalid("that development card cannot be played")
	}
}

func (s *State) chooseResource(actor int, cmd Command, events *[]Event) error {
	if err := s.requirePhase(PhaseYearOfPlenty); err != nil {
		return err
	}
	if err := s.requireCurrent(actor); err != nil {
		return err
	}
	if s.PicksRemaining <= 0 {
		return invalid("you have no Year of Plenty picks left")
	}
	res, err := requireResource(cmd.Resource, "resource")
	if err != nil {
		return err
	}
	if s.Bank.Get(res) <= 0 {
		return invalid("the bank has no %s left", res)
	}
	s.Bank = s.Bank.With(res, -1)
	s.Players[actor].Resources = s.Players[actor].Resources.With(res, 1)
	s.PicksRemaining--
	*events = append(*events, Event{Type: "choose_resource", Actor: actor, Resource: resourcePtr(res), Amount: 1})
	s.addLog(fmt.Sprintf("%s took 1 %s from the bank.", s.Players[actor].Name, res), "dev")
	if s.PicksRemaining <= 0 || s.Bank.Total() == 0 {
		s.resumeAfterInterrupt()
	}
	return nil
}

func (s *State) endTurn(actor int, events *[]Event) error {
	if err := s.requirePhase(PhaseAction); err != nil {
		return err
	}
	if err := s.requireCurrent(actor); err != nil {
		return err
	}
	s.TradeOffers = nil
	nextPlayer := (s.Current + 1) % len(s.Players)
	*events = append(*events, Event{Type: "turn_end", Actor: actor, Target: intPtr(nextPlayer)})
	s.addLog(fmt.Sprintf("%s ended their turn.", s.Players[actor].Name), "system")
	s.Current = nextPlayer
	s.Turn++
	s.Phase = PhaseRoll
	s.DevPlayedThisTurn = false
	s.ResumePhase = ""
	s.RoadsRemaining = 0
	s.PicksRemaining = 0
	return nil
}

func (s *State) bankTrade(actor int, cmd Command, events *[]Event) error {
	if err := s.requirePhase(PhaseAction); err != nil {
		return err
	}
	if err := s.requireCurrent(actor); err != nil {
		return err
	}
	give, err := requireResource(cmd.Give, "give")
	if err != nil {
		return err
	}
	receive, err := requireResource(cmd.Receive, "receive")
	if err != nil {
		return err
	}
	if give == receive {
		return invalid("choose two different resources")
	}
	rate := s.ratesFor(actor)[give]
	if rate == 0 {
		rate = 4
	}
	if s.Players[actor].Resources.Get(give) < rate {
		return invalid("you need %d %s for that trade", rate, give)
	}
	if s.Bank.Get(receive) < 1 {
		return invalid("the bank has no %s left", receive)
	}
	s.Players[actor].Resources = s.Players[actor].Resources.With(give, -rate).With(receive, 1)
	s.Bank = s.Bank.With(give, rate).With(receive, -1)
	*events = append(*events, Event{Type: "trade_bank", Actor: actor, Resource: resourcePtr(receive), Amount: rate})
	s.addLog(fmt.Sprintf("%s traded %d %s for 1 %s at %d:1.", s.Players[actor].Name, rate, give, receive, rate), "trade")
	s.pruneOffers()
	return nil
}

func (s *State) createOffer(actor int, cmd Command, events *[]Event) error {
	if err := s.requirePhase(PhaseAction); err != nil {
		return err
	}
	if err := s.requireCurrent(actor); err != nil {
		return err
	}
	if cmd.Offer == nil {
		return invalid("the trade offer is empty")
	}
	give, want := cmd.Offer.Give, cmd.Offer.Want
	if give.AnyNegative() || want.AnyNegative() {
		return invalid("trade amounts cannot be negative")
	}
	if give.Empty() || want.Empty() {
		return invalid("offer at least one card for at least one card")
	}
	if !s.Players[actor].Resources.Covers(give) {
		return invalid("you do not have the cards you are offering")
	}
	target := -1
	if cmd.Offer.Target != nil {
		target = *cmd.Offer.Target
		if target < 0 || target >= len(s.Players) || target == actor {
			return invalid("choose another player or everyone")
		}
	}
	offer := TradeOffer{ID: s.NextOfferID, From: actor, Target: target, Give: give, Want: want}
	s.NextOfferID++
	s.TradeOffers = append(s.TradeOffers, offer)
	*events = append(*events, Event{Type: "trade_offer", Actor: actor, Target: maybeTarget(target), Amount: offer.ID})
	if target == -1 {
		s.addLog(fmt.Sprintf("%s offers %s to everyone for %s.", s.Players[actor].Name, formatCounts(give, true), formatCounts(want, true)), "trade")
	} else {
		s.addLog(fmt.Sprintf("%s offers %s to %s for %s.", s.Players[actor].Name, formatCounts(give, true), s.Players[target].Name, formatCounts(want, true)), "trade")
	}
	return nil
}

func maybeTarget(target int) *int {
	if target < 0 {
		return nil
	}
	return intPtr(target)
}

func (s *State) cancelOffer(actor int, cmd Command, events *[]Event) error {
	if s.Phase != PhaseAction {
		return invalid("trade offers can only be withdrawn during their owner's action phase")
	}
	id, err := requireInt(cmd.OfferID, "offerId")
	if err != nil {
		return err
	}
	idx := -1
	for i, o := range s.TradeOffers {
		if o.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return invalid("that offer no longer exists")
	}
	if s.TradeOffers[idx].From != actor {
		return invalid("you can only withdraw your own offers")
	}
	s.TradeOffers = append(s.TradeOffers[:idx], s.TradeOffers[idx+1:]...)
	*events = append(*events, Event{Type: "trade_cancel", Actor: actor, Amount: id})
	s.addLog(fmt.Sprintf("%s withdrew a trade offer.", s.Players[actor].Name), "trade")
	return nil
}

func (s *State) acceptOffer(actor int, cmd Command, events *[]Event) error {
	if err := s.requirePhase(PhaseAction); err != nil {
		return err
	}
	id, err := requireInt(cmd.OfferID, "offerId")
	if err != nil {
		return err
	}
	idx := -1
	for i, o := range s.TradeOffers {
		if o.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return invalid("that offer no longer exists")
	}
	offer := s.TradeOffers[idx]
	if offer.From == actor {
		return invalid("you cannot accept your own offer")
	}
	if offer.Target != -1 && offer.Target != actor {
		return invalid("that offer was made to someone else")
	}
	if !s.Players[actor].Resources.Covers(offer.Want) {
		return invalid("you do not have the cards requested in that offer")
	}
	if !s.Players[offer.From].Resources.Covers(offer.Give) {
		return invalid("the offering player no longer has those cards")
	}
	s.Players[offer.From].Resources = s.Players[offer.From].Resources.Sub(offer.Give).Add(offer.Want)
	s.Players[actor].Resources = s.Players[actor].Resources.Sub(offer.Want).Add(offer.Give)
	s.TradeOffers = append(s.TradeOffers[:idx], s.TradeOffers[idx+1:]...)
	*events = append(*events, Event{Type: "trade_accept", Actor: actor, Target: intPtr(offer.From), Amount: offer.ID})
	s.addLog(fmt.Sprintf("%s accepted %s's offer: %s for %s.", s.Players[actor].Name, s.Players[offer.From].Name, formatCounts(offer.Give, true), formatCounts(offer.Want, true)), "trade")
	s.pruneOffers()
	return nil
}
