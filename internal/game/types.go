// Package game implements the authoritative rules for a 3–4 player base game.
// Rules code is pure: every command clones the state, validates, applies and
// returns events. The room layer persists and broadcasts the result.
package game

import (
	"fmt"
	"slices"
	"strings"

	"github.com/kalebsmith/unsettled-settlers/internal/board"
)

// Resource identifies one of the five tradeable resources.
type Resource string

// Resources. The Resource-prefixed names are the enum group for TS union
// generation; short aliases below are used throughout the Go code.
const (
	ResourceBrick  Resource = "brick"
	ResourceLumber Resource = "lumber"
	ResourceWool   Resource = "wool"
	ResourceGrain  Resource = "grain"
	ResourceOre    Resource = "ore"
)

// Resource aliases.
const (
	Brick  = ResourceBrick
	Lumber = ResourceLumber
	Wool   = ResourceWool
	Grain  = ResourceGrain
	Ore    = ResourceOre
)

// ResourceOrder is the canonical display order used by clients.
var ResourceOrder = [5]Resource{Brick, Lumber, Wool, Grain, Ore}

// ParseResource validates a resource string.
func ParseResource(s string) (Resource, bool) {
	r := Resource(s)
	if !slices.Contains(ResourceOrder[:], r) {
		return "", false
	}
	return r, true
}

// ResourceCounts is a bundle of resource cards. It doubles as a cost, a hand
// and the bank.
type ResourceCounts struct {
	Brick  int `json:"brick"`
	Lumber int `json:"lumber"`
	Wool   int `json:"wool"`
	Grain  int `json:"grain"`
	Ore    int `json:"ore"`
}

// Total returns the number of cards in the bundle.
func (c ResourceCounts) Total() int {
	return c.Brick + c.Lumber + c.Wool + c.Grain + c.Ore
}

// Get returns the count of one resource.
func (c ResourceCounts) Get(r Resource) int {
	switch r {
	case Brick:
		return c.Brick
	case Lumber:
		return c.Lumber
	case Wool:
		return c.Wool
	case Grain:
		return c.Grain
	case Ore:
		return c.Ore
	default:
		return 0
	}
}

// With returns the bundle with delta added to resource r.
func (c ResourceCounts) With(r Resource, delta int) ResourceCounts {
	switch r {
	case Brick:
		c.Brick += delta
	case Lumber:
		c.Lumber += delta
	case Wool:
		c.Wool += delta
	case Grain:
		c.Grain += delta
	case Ore:
		c.Ore += delta
	}
	return c
}

// Add returns the component-wise sum.
func (c ResourceCounts) Add(o ResourceCounts) ResourceCounts {
	return ResourceCounts{
		Brick: c.Brick + o.Brick, Lumber: c.Lumber + o.Lumber,
		Wool: c.Wool + o.Wool, Grain: c.Grain + o.Grain, Ore: c.Ore + o.Ore,
	}
}

// Sub returns the component-wise difference.
func (c ResourceCounts) Sub(o ResourceCounts) ResourceCounts {
	return ResourceCounts{
		Brick: c.Brick - o.Brick, Lumber: c.Lumber - o.Lumber,
		Wool: c.Wool - o.Wool, Grain: c.Grain - o.Grain, Ore: c.Ore - o.Ore,
	}
}

// Covers reports whether c has at least every card in o.
func (c ResourceCounts) Covers(o ResourceCounts) bool {
	return c.Brick >= o.Brick && c.Lumber >= o.Lumber && c.Wool >= o.Wool &&
		c.Grain >= o.Grain && c.Ore >= o.Ore
}

// AnyNegative reports whether any count is below zero.
func (c ResourceCounts) AnyNegative() bool {
	return c.Brick < 0 || c.Lumber < 0 || c.Wool < 0 || c.Grain < 0 || c.Ore < 0
}

// Empty reports whether the bundle is zero.
func (c ResourceCounts) Empty() bool { return c.Total() == 0 }

// Costs for the five build actions.
var (
	CostRoad       = ResourceCounts{Brick: 1, Lumber: 1}
	CostSettlement = ResourceCounts{Brick: 1, Lumber: 1, Wool: 1, Grain: 1}
	CostCity       = ResourceCounts{Grain: 2, Ore: 3}
	CostDevCard    = ResourceCounts{Wool: 1, Grain: 1, Ore: 1}
)

// BankPerResource is the supply of each resource at game start.
const BankPerResource = 19

// PlayerColor is one of the four seat colors.
type PlayerColor string

// Seat colors. PlayerColor-prefixed names form the TS union; Color* are aliases.
const (
	PlayerColorCrimson PlayerColor = "crimson"
	PlayerColorCobalt  PlayerColor = "cobalt"
	PlayerColorAmber   PlayerColor = "amber"
	PlayerColorIvory   PlayerColor = "ivory"
)

// Seat color aliases.
const (
	ColorCrimson = PlayerColorCrimson
	ColorCobalt  = PlayerColorCobalt
	ColorAmber   = PlayerColorAmber
	ColorIvory   = PlayerColorIvory
)

// ColorOrder is the order colors are auto-assigned in.
var ColorOrder = [4]PlayerColor{ColorCrimson, ColorCobalt, ColorAmber, ColorIvory}

// ValidColor reports whether c is a known seat color.
func ValidColor(c PlayerColor) bool {
	return slices.Contains(ColorOrder[:], c)
}

// PlayerSpec is the lobby information needed to seat a player.
type PlayerSpec struct {
	ID    string      `json:"id"`
	Name  string      `json:"name"`
	Color PlayerColor `json:"color"`
}

// DevCardKind identifies a development card type.
type DevCardKind string

// Development card types. DevCardKind-prefixed names form the TS union.
const (
	DevCardKindKnight       DevCardKind = "knight"
	DevCardKindRoadBuilding DevCardKind = "road_building"
	DevCardKindYearOfPlenty DevCardKind = "year_of_plenty"
	DevCardKindMonopoly     DevCardKind = "monopoly"
	DevCardKindVictoryPoint DevCardKind = "victory_point"
)

// Development card aliases.
const (
	DevKnight       = DevCardKindKnight
	DevRoadBuilding = DevCardKindRoadBuilding
	DevYearOfPlenty = DevCardKindYearOfPlenty
	DevMonopoly     = DevCardKindMonopoly
	DevVictoryPoint = DevCardKindVictoryPoint
)

// DevCard is one physical development card in a player's hand.
type DevCard struct {
	ID         int         `json:"id"`
	Kind       DevCardKind `json:"kind"`
	BoughtTurn int         `json:"boughtTurn"`
}

// Phase is the current rules sub-state.
type Phase string

// Game phases.
const (
	PhaseSetupSettlement Phase = "setup_settlement"
	PhaseSetupRoad       Phase = "setup_road"
	PhaseDiscard         Phase = "discard"
	PhaseMoveRobber      Phase = "move_robber"
	PhaseSteal           Phase = "steal"
	PhaseRoll            Phase = "roll"
	PhaseAction          Phase = "action"
	PhaseRoadBuilding    Phase = "road_building"
	PhaseYearOfPlenty    Phase = "year_of_plenty"
	PhaseGameOver        Phase = "game_over"
)

// PlayerState is a player's full, authoritative state, including hidden cards.
type PlayerState struct {
	ID              string         `json:"id"`
	Name            string         `json:"name"`
	Color           PlayerColor    `json:"color"`
	Resources       ResourceCounts `json:"resources"`
	DevCards        []DevCard      `json:"devCards"`
	PlayedKnights   int            `json:"playedKnights"`
	RoadsLeft       int            `json:"roadsLeft"`
	SettlementsLeft int            `json:"settlementsLeft"`
	CitiesLeft      int            `json:"citiesLeft"`
}

// TradeOffer is a public domestic trade proposal from the active player.
type TradeOffer struct {
	ID     int            `json:"id"`
	From   int            `json:"from"`
	Target int            `json:"target"` // -1 means any opponent
	Give   ResourceCounts `json:"give"`
	Want   ResourceCounts `json:"want"`
}

// LogEntry is one line in the game's public action log.
type LogEntry struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
	Kind string `json:"kind"`
}

// ProductionGain records what one player received from a roll.
type ProductionGain struct {
	Player    int            `json:"player"`
	Resources ResourceCounts `json:"resources"`
}

// Event tells clients what just happened so they can animate it. Log entries
// carry the human-readable story; events carry the visual beats.
type Event struct {
	Type     string           `json:"type"`
	Actor    int              `json:"actor"`
	Dice     []int            `json:"dice,omitempty"`
	Vertex   *int             `json:"vertex,omitempty"`
	Edge     *int             `json:"edge,omitempty"`
	Hex      *int             `json:"hex,omitempty"`
	Resource *Resource        `json:"resource,omitempty"`
	Target   *int             `json:"target,omitempty"`
	Amount   int              `json:"amount,omitempty"`
	Card     DevCardKind      `json:"card,omitempty"`
	Gains    []ProductionGain `json:"gains,omitempty"`
}

// State is the complete, JSON-serializable game state.
type State struct {
	Board     *board.Board   `json:"board"`
	Players   []PlayerState  `json:"players"`
	Bank      ResourceCounts `json:"bank"`
	DevDeck   []DevCardKind  `json:"devDeck"`
	RobberHex int            `json:"robberHex"`

	Current           int   `json:"current"`
	StartPlayer       int   `json:"startPlayer"`
	SetupOrder        []int `json:"setupOrder"`
	SetupIndex        int   `json:"setupIndex"`
	SetupSettlement   int   `json:"setupSettlement"` // -1 when none
	Turn              int   `json:"turn"`
	Phase             Phase `json:"phase"`
	Dice              []int `json:"dice,omitempty"`
	DevPlayedThisTurn bool  `json:"devPlayedThisTurn"`
	ResumePhase       Phase `json:"resumePhase,omitempty"`
	RoadsRemaining    int   `json:"roadsRemaining"`
	PicksRemaining    int   `json:"picksRemaining"`

	Roads       []string `json:"roads"`       // len edges; owner ID or ""
	Settlements []string `json:"settlements"` // len vertices; owner ID or ""
	Cities      []string `json:"cities"`      // len vertices; owner ID or ""

	LongestRoad     int          `json:"longestRoad"`     // player index or -1
	LargestArmy     int          `json:"largestArmy"`     // player index or -1
	PendingDiscards []int        `json:"pendingDiscards"` // indexed by player, cards still owed
	StealTargets    []int        `json:"stealTargets,omitempty"`
	TradeOffers     []TradeOffer `json:"tradeOffers"`
	NextOfferID     int          `json:"nextOfferId"`
	NextDevID       int          `json:"nextDevId"`

	RNGState  uint64     `json:"rngState"`
	Winner    int        `json:"winner"` // -1 until game over
	Log       []LogEntry `json:"log"`
	NextLogID int        `json:"nextLogId"`
}

// New starts a game from the given seated players and a deterministic seed.
func New(players []PlayerSpec, seed uint64) (*State, error) {
	if len(players) < 3 || len(players) > 4 {
		return nil, fmt.Errorf("a game needs 3 or 4 players, got %d", len(players))
	}
	seenColors := map[PlayerColor]bool{}
	seenNames := map[string]bool{}
	for _, p := range players {
		if strings.TrimSpace(p.ID) == "" || strings.TrimSpace(p.Name) == "" {
			return nil, fmt.Errorf("every player needs an id and name")
		}
		if !ValidColor(p.Color) {
			return nil, fmt.Errorf("player %q has unknown color %q", p.Name, p.Color)
		}
		if seenColors[p.Color] {
			return nil, fmt.Errorf("color %q is used twice", p.Color)
		}
		seenColors[p.Color] = true
		name := strings.ToLower(strings.TrimSpace(p.Name))
		if seenNames[name] {
			return nil, fmt.Errorf("player name %q is used twice", p.Name)
		}
		seenNames[name] = true
	}

	n := len(players)
	brd := board.Generate(seed)
	// In-game randomness uses its own stream derived from the same seed.
	stateSeed := seed ^ 0x9e37_79b9_7f4a_7c15

	s := &State{
		Board:           brd,
		Bank:            ResourceCounts{Brick: BankPerResource, Lumber: BankPerResource, Wool: BankPerResource, Grain: BankPerResource, Ore: BankPerResource},
		RobberHex:       brd.Desert,
		Current:         0,
		StartPlayer:     0,
		SetupSettlement: -1,
		Phase:           PhaseSetupSettlement,
		LongestRoad:     -1,
		LargestArmy:     -1,
		Winner:          -1,
		NextOfferID:     1,
		NextDevID:       1,
		NextLogID:       1,
	}
	for _, p := range players {
		s.Players = append(s.Players, PlayerState{
			ID: p.ID, Name: p.Name, Color: p.Color,
			DevCards:        []DevCard{},
			RoadsLeft:       15,
			SettlementsLeft: 5,
			CitiesLeft:      4,
		})
	}
	s.Roads = make([]string, len(brd.Edges))
	s.Settlements = make([]string, len(brd.Vertices))
	s.Cities = make([]string, len(brd.Vertices))

	// Setup order: clockwise placement, then reverse order for round two.
	rng := newRNG(stateSeed)
	order := make([]int, 0, 2*n)
	for i := range n {
		order = append(order, i)
	}
	for i := n - 1; i >= 0; i-- {
		order = append(order, i)
	}
	s.StartPlayer = rng.IntN(n)
	s.SetupOrder = make([]int, len(order))
	for i, v := range order {
		s.SetupOrder[i] = (v + s.StartPlayer) % n
	}
	s.Current = s.SetupOrder[0]

	// Development deck: 14 knights, 2 of each progress card, 5 VP cards.
	deck := make([]DevCardKind, 0, 25)
	for range 14 {
		deck = append(deck, DevKnight)
	}
	for range 2 {
		deck = append(deck, DevRoadBuilding, DevYearOfPlenty, DevMonopoly)
	}
	for range 5 {
		deck = append(deck, DevVictoryPoint)
	}
	rng.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
	s.DevDeck = deck
	s.RNGState = rng.State()

	s.addLog(fmt.Sprintf("%s won the roll for first placement. The robber starts on the desert.", s.Players[s.StartPlayer].Name), "system")
	return s, nil
}

// Clone returns a deep copy via JSON. State contains only JSON-native data, so
// this is both simple and safe for the reducer's copy-on-write behaviour.
func (s *State) Clone() *State {
	data, err := marshalJSON(s)
	if err != nil {
		panic(fmt.Sprintf("game: clone state: %v", err))
	}
	var out State
	if err := unmarshalJSON(data, &out); err != nil {
		panic(fmt.Sprintf("game: clone state: %v", err))
	}
	return &out
}

func (s *State) addLog(text, kind string) {
	s.Log = append(s.Log, LogEntry{ID: s.NextLogID, Text: text, Kind: kind})
	s.NextLogID++
	if len(s.Log) > 100 {
		s.Log = s.Log[len(s.Log)-100:]
	}
}
