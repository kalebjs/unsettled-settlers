package game

import (
	"slices"

	"github.com/kalebsmith/unsettled-settlers/internal/board"
)

// ViewOptions supplies room-level facts that the game view includes for
// convenience: who is looking, who hosts, and who is currently connected.
type ViewOptions struct {
	ViewerID string
	HostID   string
	Online   map[string]bool
	Version  int64
}

// DevCardView is a development card as shown to a particular viewer.
type DevCardView struct {
	ID       int         `json:"id"`
	Kind     DevCardKind `json:"kind"`
	Playable bool        `json:"playable"`
}

// PlayerView is a player's public information plus, when appropriate, their
// own private hand and development cards.
type PlayerView struct {
	ID                  string          `json:"id"`
	Name                string          `json:"name"`
	Color               PlayerColor     `json:"color"`
	VictoryPoints       int             `json:"victoryPoints"`
	PublicVictoryPoints int             `json:"publicVictoryPoints"`
	ResourceCount       int             `json:"resourceCount"`
	Resources           *ResourceCounts `json:"resources,omitempty"`
	DevCardCount        int             `json:"devCardCount"`
	DevCards            []DevCardView   `json:"devCards"` // [] for self with none; null for opponents
	PlayedKnights       int             `json:"playedKnights"`
	RoadsLeft           int             `json:"roadsLeft"`
	SettlementsLeft     int             `json:"settlementsLeft"`
	CitiesLeft          int             `json:"citiesLeft"`
	LongestRoad         bool            `json:"longestRoad"`
	LargestArmy         bool            `json:"largestArmy"`
	Connected           bool            `json:"connected"`
	IsHost              bool            `json:"isHost"`
	IsYou               bool            `json:"isYou"`
}

// TradeOfferView is a domestic offer annotated with what the viewer may do.
type TradeOfferView struct {
	ID           int            `json:"id"`
	From         int            `json:"from"`
	Target       int            `json:"target"`
	Give         ResourceCounts `json:"give"`
	Want         ResourceCounts `json:"want"`
	FromName     string         `json:"fromName"`
	YouCanAccept bool           `json:"youCanAccept"`
	YouCanCancel bool           `json:"youCanCancel"`
}

// LegalView tells the viewer exactly which board targets and actions are
// legal right now. The client highlights these instead of re-implementing
// rules.
type LegalView struct {
	SettlementVertices []int          `json:"settlementVertices"`
	CityVertices       []int          `json:"cityVertices"`
	RoadEdges          []int          `json:"roadEdges"`
	RobberHexes        []int          `json:"robberHexes"`
	StealTargets       []int          `json:"stealTargets"`
	PlayableDevCards   []DevCardView  `json:"playableDevCards"`
	Rates              map[string]int `json:"rates"`
	CanRoll            bool           `json:"canRoll"`
	CanEndTurn         bool           `json:"canEndTurn"`
	CanBuyDev          bool           `json:"canBuyDev"`
	OweDiscard         int            `json:"oweDiscard"`
	PicksRemaining     int            `json:"picksRemaining"`
}

// View is one player's complete picture of the game. Hidden information
// (other hands, development cards and hidden victory points) is removed.
type View struct {
	Version         int64            `json:"version"`
	Phase           Phase            `json:"phase"`
	Turn            int              `json:"turn"`
	Current         int              `json:"current"`
	StartPlayer     int              `json:"startPlayer"`
	SetupIndex      int              `json:"setupIndex"`
	SetupTotal      int              `json:"setupTotal"`
	YourIndex       int              `json:"yourIndex"`
	IsYourTurn      bool             `json:"isYourTurn"`
	Dice            []int            `json:"dice,omitempty"`
	RobberHex       int              `json:"robberHex"`
	Board           *board.Board     `json:"board"`
	Players         []PlayerView     `json:"players"`
	Bank            ResourceCounts   `json:"bank"`
	DevDeckCount    int              `json:"devDeckCount"`
	Roads           []string         `json:"roads"`
	Settlements     []string         `json:"settlements"`
	Cities          []string         `json:"cities"`
	LongestRoad     int              `json:"longestRoad"`
	LargestArmy     int              `json:"largestArmy"`
	PendingDiscards []int            `json:"pendingDiscards"`
	PicksRemaining  int              `json:"picksRemaining"`
	RoadsRemaining  int              `json:"roadsRemaining"`
	TradeOffers     []TradeOfferView `json:"tradeOffers"`
	Winner          int              `json:"winner"`
	Log             []LogEntry       `json:"log"`
	Legal           LegalView        `json:"legal"`
	Code            string           `json:"code,omitempty"`
}

// View builds the player-filtered view of the game.
func (s *State) View(opts ViewOptions) *View {
	viewer := s.playerIndex(opts.ViewerID)
	gameOver := s.Phase == PhaseGameOver
	v := &View{
		Version:         opts.Version,
		Phase:           s.Phase,
		Turn:            s.Turn,
		Current:         s.Current,
		StartPlayer:     s.StartPlayer,
		SetupIndex:      s.SetupIndex,
		SetupTotal:      len(s.SetupOrder),
		YourIndex:       viewer,
		IsYourTurn:      viewer >= 0 && s.Current == viewer,
		Dice:            slices.Clone(s.Dice),
		RobberHex:       s.RobberHex,
		Board:           s.Board,
		Bank:            s.Bank,
		DevDeckCount:    len(s.DevDeck),
		Roads:           slices.Clone(s.Roads),
		Settlements:     slices.Clone(s.Settlements),
		Cities:          slices.Clone(s.Cities),
		LongestRoad:     s.LongestRoad,
		LargestArmy:     s.LargestArmy,
		PendingDiscards: slices.Clone(s.PendingDiscards),
		PicksRemaining:  s.PicksRemaining,
		RoadsRemaining:  s.RoadsRemaining,
		Winner:          s.Winner,
		Log:             slices.Clone(s.Log),
	}
	if v.Dice == nil {
		v.Dice = []int{}
	}
	if v.PendingDiscards == nil {
		v.PendingDiscards = make([]int, len(s.Players))
	}
	v.Legal = s.legalFor(viewer)

	// Players.
	for i := range s.Players {
		p := &s.Players[i]
		pv := PlayerView{
			ID:                  p.ID,
			Name:                p.Name,
			Color:               p.Color,
			PublicVictoryPoints: s.publicVP(i),
			VictoryPoints:       s.publicVP(i),
			ResourceCount:       s.resourceTotal(i),
			DevCardCount:        len(p.DevCards),
			PlayedKnights:       p.PlayedKnights,
			RoadsLeft:           p.RoadsLeft,
			SettlementsLeft:     p.SettlementsLeft,
			CitiesLeft:          p.CitiesLeft,
			LongestRoad:         s.LongestRoad == i,
			LargestArmy:         s.LargestArmy == i,
			Connected:           opts.Online[p.ID],
			IsHost:              opts.HostID == p.ID,
			IsYou:               i == viewer,
		}
		if i == viewer || gameOver {
			res := p.Resources
			pv.Resources = &res
		}
		if gameOver || i == viewer {
			cards := make([]DevCardView, 0, len(p.DevCards))
			for ci, card := range p.DevCards {
				playable := false
				if i == viewer && !gameOver {
					playable = s.cardPlayable(i, ci)
				}
				cards = append(cards, DevCardView{ID: card.ID, Kind: card.Kind, Playable: playable})
			}
			pv.DevCards = cards
			if i == viewer || gameOver {
				pv.VictoryPoints = s.trueVP(i)
			}
		}
		v.Players = append(v.Players, pv)
	}

	// Trade offers annotated for this viewer.
	offers := make([]TradeOfferView, 0, len(s.TradeOffers))
	for _, offer := range s.TradeOffers {
		canAccept := viewer >= 0 && viewer != offer.From && s.Phase == PhaseAction &&
			(offer.Target == -1 || offer.Target == viewer) &&
			s.Players[offer.From].Resources.Covers(offer.Give) &&
			s.Players[viewer].Resources.Covers(offer.Want)
		offers = append(offers, TradeOfferView{
			ID: offer.ID, From: offer.From, Target: offer.Target,
			Give: offer.Give, Want: offer.Want,
			FromName:     s.Players[offer.From].Name,
			YouCanAccept: canAccept,
			YouCanCancel: viewer >= 0 && viewer == offer.From,
		})
	}
	v.TradeOffers = offers
	return v
}

// cardPlayable reports whether the indexed development card in a player's
// hand can legally be played right now.
func (s *State) cardPlayable(player, cardIdx int) bool {
	if player != s.Current || s.DevPlayedThisTurn {
		return false
	}
	if s.Phase != PhaseRoll && s.Phase != PhaseAction {
		return false
	}
	if cardIdx < 0 || cardIdx >= len(s.Players[player].DevCards) {
		return false
	}
	card := s.Players[player].DevCards[cardIdx]
	if card.Kind == DevVictoryPoint {
		return false
	}
	if card.BoughtTurn >= s.Turn {
		return false
	}
	switch card.Kind {
	case DevKnight, DevMonopoly:
		return true
	case DevRoadBuilding:
		return s.Players[player].RoadsLeft > 0 && len(s.buildableRoads(player)) > 0
	case DevYearOfPlenty:
		return s.Bank.Total() > 0
	default:
		return false
	}
}

func (s *State) legalFor(viewer int) LegalView {
	legal := LegalView{
		SettlementVertices: []int{},
		CityVertices:       []int{},
		RoadEdges:          []int{},
		RobberHexes:        []int{},
		StealTargets:       []int{},
		PlayableDevCards:   []DevCardView{},
		Rates:              map[string]int{},
	}
	if viewer < 0 {
		return legal
	}
	active := viewer == s.Current
	switch s.Phase {
	case PhaseSetupSettlement:
		if active {
			for _, v := range s.buildableSettlements() {
				if s.Players[viewer].SettlementsLeft > 0 {
					legal.SettlementVertices = append(legal.SettlementVertices, v)
				}
			}
		}
	case PhaseSetupRoad:
		if active && s.SetupSettlement >= 0 {
			for _, eid := range s.Board.Vertices[s.SetupSettlement].Edges {
				if s.Roads[eid] == "" && s.Players[viewer].RoadsLeft > 0 {
					legal.RoadEdges = append(legal.RoadEdges, eid)
				}
			}
		}
	case PhaseDiscard:
		legal.OweDiscard = s.PendingDiscards[viewer]
	case PhaseMoveRobber:
		if active {
			for _, h := range s.Board.Hexes {
				if h.ID != s.RobberHex {
					legal.RobberHexes = append(legal.RobberHexes, h.ID)
				}
			}
		}
	case PhaseSteal:
		if active {
			legal.StealTargets = slices.Clone(s.StealTargets)
		}
	case PhaseRoll, PhaseAction:
		if active {
			for ci, card := range s.Players[viewer].DevCards {
				if s.cardPlayable(viewer, ci) {
					legal.PlayableDevCards = append(legal.PlayableDevCards, DevCardView{ID: card.ID, Kind: card.Kind, Playable: true})
				}
			}
		}
		if s.Phase == PhaseRoll && active {
			legal.CanRoll = true
		}
		if s.Phase == PhaseAction && active {
			legal.CanEndTurn = true
			for res, rate := range s.ratesFor(viewer) {
				legal.Rates[string(res)] = rate
			}
			if len(s.DevDeck) > 0 && s.Players[viewer].Resources.Covers(CostDevCard) {
				legal.CanBuyDev = true
			}
			if s.Players[viewer].Resources.Covers(CostRoad) && s.Players[viewer].RoadsLeft > 0 {
				legal.RoadEdges = s.buildableRoads(viewer)
			}
			if s.Players[viewer].Resources.Covers(CostSettlement) && s.Players[viewer].SettlementsLeft > 0 {
				legal.SettlementVertices = s.buildableSettlementsFor(viewer)
			}
			if s.Players[viewer].Resources.Covers(CostCity) && s.Players[viewer].CitiesLeft > 0 {
				legal.CityVertices = s.buildableCities(viewer)
			}
		}
	case PhaseRoadBuilding:
		if active && s.Players[viewer].RoadsLeft > 0 {
			legal.RoadEdges = s.buildableRoads(viewer)
		}
	case PhaseYearOfPlenty:
		if active {
			legal.PicksRemaining = s.PicksRemaining
		}
	}
	// The client treats legal target lists as arrays, never null. Several rule
	// helpers return nil slices when nothing is buildable, so normalize here.
	if legal.SettlementVertices == nil {
		legal.SettlementVertices = []int{}
	}
	if legal.CityVertices == nil {
		legal.CityVertices = []int{}
	}
	if legal.RoadEdges == nil {
		legal.RoadEdges = []int{}
	}
	if legal.RobberHexes == nil {
		legal.RobberHexes = []int{}
	}
	if legal.StealTargets == nil {
		legal.StealTargets = []int{}
	}
	if legal.PlayableDevCards == nil {
		legal.PlayableDevCards = []DevCardView{}
	}
	if legal.Rates == nil {
		legal.Rates = map[string]int{}
	}
	return legal
}
