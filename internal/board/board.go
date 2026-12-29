// Package board defines the fixed 19-hex island topology and generates
// variable, balanced boards in the spirit of the classic game's variable set-up.
package board

import (
	"fmt"
	"math"
	"sort"

	"github.com/kalebsmith/unsettled-settlers/internal/rng"
)

// Terrain is the landscape type of a hex.
type Terrain string

// Terrain types on the island.
const (
	TerrainForest    Terrain = "forest"
	TerrainPasture   Terrain = "pasture"
	TerrainFields    Terrain = "fields"
	TerrainHills     Terrain = "hills"
	TerrainMountains Terrain = "mountains"
	TerrainDesert    Terrain = "desert"
)

// HarborType identifies a harbor's trade rate. Generic harbors are "3:1";
// resource harbors are "2:1-brick", "2:1-lumber", "2:1-wool", "2:1-grain" and
// "2:1-ore".
type HarborType string

// Harbor types. The HarborType-prefixed constants form an enum for TypeScript
// generation (tygo detects constant groups by type-name prefix); the short
// aliases keep call sites readable.
const (
	HarborTypeThreeToOne HarborType = "3:1"
	HarborTypeBrick      HarborType = "2:1-brick"
	HarborTypeLumber     HarborType = "2:1-lumber"
	HarborTypeWool       HarborType = "2:1-wool"
	HarborTypeGrain      HarborType = "2:1-grain"
	HarborTypeOre        HarborType = "2:1-ore"
)

// Harbor aliases.
const (
	HarborThreeToOne = HarborTypeThreeToOne
	HarborBrick      = HarborTypeBrick
	HarborLumber     = HarborTypeLumber
	HarborWool       = HarborTypeWool
	HarborGrain      = HarborTypeGrain
	HarborOre        = HarborTypeOre
)

// Hex is one terrain tile. Vertices and Edges are listed in clockwise order
// around the tile; Edges[i] joins Vertices[i] and Vertices[(i+1)%6].
type Hex struct {
	ID        int     `json:"id"`
	Q         int     `json:"q"`
	R         int     `json:"r"`
	X         float64 `json:"x"`
	Z         float64 `json:"z"`
	Terrain   Terrain `json:"terrain"`
	Number    int     `json:"number"`
	Vertices  [6]int  `json:"vertices"`
	Edges     [6]int  `json:"edges"`
	Neighbors []int   `json:"neighbors"`
}

// Vertex is an intersection where roads meet and settlements are built.
type Vertex struct {
	ID    int     `json:"id"`
	X     float64 `json:"x"`
	Z     float64 `json:"z"`
	Hexes []int   `json:"hexes"`
	Edges []int   `json:"edges"`
}

// Edge is a path between two vertices. Coastal edges have one adjacent hex
// and may carry a harbor.
type Edge struct {
	ID      int        `json:"id"`
	A       int        `json:"a"`
	B       int        `json:"b"`
	Hexes   []int      `json:"hexes"`
	Coastal bool       `json:"coastal"`
	Harbor  HarborType `json:"harbor,omitempty"`
}

// Board is the complete, JSON-serializable island layout.
type Board struct {
	Hexes    []Hex    `json:"hexes"`
	Vertices []Vertex `json:"vertices"`
	Edges    []Edge   `json:"edges"`
	Desert   int      `json:"desert"`
	Seed     uint64   `json:"seed"`
}

// Board geometry constants. HexRadius is the distance from a hex center to a
// corner, so neighboring hex centers are sqrt(3) apart.
const (
	HexRadius      = 1.0
	numHexes       = 19
	numVertices    = 54
	numEdges       = 72
	numHarbors     = 9
	numNumberTiles = 18
)

var cornerAngles = [6]float64{30, 90, 150, 210, 270, 330}

var harborTypes = []HarborType{
	HarborThreeToOne, HarborThreeToOne, HarborThreeToOne, HarborThreeToOne,
	HarborBrick, HarborLumber, HarborWool, HarborGrain, HarborOre,
}

// The classic balanced number arrangement, placed counter-clockwise in a
// spiral from a chosen corner while skipping the desert.
var numberSpiral = [18]int{5, 2, 6, 3, 8, 10, 9, 12, 11, 4, 8, 10, 9, 4, 5, 6, 3, 11}

// harborSlots are evenly distributed positions around the 24 coastal edges
// that remain after reserving the front cove for the dice tray. Successive
// slots are separated by 2-3 edges, so dock gateways never collide and the
// dice never sit underneath a harbor sign.
var harborSlots = [numHarbors]int{0, 3, 6, 8, 11, 14, 16, 19, 22}

// The dice tray floats just off the front shore (+Z). Board generation keeps
// this arc free of harbors so dock signs and dice never overlap on screen.
const (
	diceCoveAngle = math.Pi / 2
	diceCoveHalf  = 35 * math.Pi / 180
)

type axial struct {
	q, r int
}

type vertexKey struct {
	x, z int64
}

// New builds a topologically complete board with no terrain assigned. It is
// only useful as an intermediate; Generate produces playable boards.
func newTopology() *Board {
	b := &Board{}

	// 1. Hex centers, deterministically ordered by visual row then column.
	for r := -2; r <= 2; r++ {
		for q := -2; q <= 2; q++ {
			if max(abs(q), abs(r), abs(q+r)) > 2 {
				continue
			}
			b.Hexes = append(b.Hexes, Hex{
				ID: len(b.Hexes),
				Q:  q,
				R:  r,
				X:  math.Sqrt(3) * HexRadius * (float64(q) + float64(r)/2),
				Z:  1.5 * HexRadius * float64(r),
			})
		}
	}
	hexAt := make(map[axial]int, len(b.Hexes))
	for _, h := range b.Hexes {
		hexAt[axial{h.Q, h.R}] = h.ID
	}

	// 2. Deduplicated corner vertices with stable IDs.
	type rawVertex struct {
		x, z float64
		key  vertexKey
	}
	vertexID := make(map[vertexKey]int)
	var rawVertices []rawVertex
	for hexIdx := range b.Hexes {
		h := &b.Hexes[hexIdx]
		for k, deg := range cornerAngles {
			rad := deg * math.Pi / 180
			x := h.X + HexRadius*math.Cos(rad)
			z := h.Z + HexRadius*math.Sin(rad)
			key := vertexKey{x: int64(math.Round(x * 1e6)), z: int64(math.Round(z * 1e6))}
			if _, ok := vertexID[key]; !ok {
				vertexID[key] = len(rawVertices)
				rawVertices = append(rawVertices, rawVertex{x: x, z: z, key: key})
			}
			h.Vertices[k] = vertexID[key]
		}
	}
	// Sort vertices by position and remap IDs for a stable, render-friendly order.
	sort.Slice(rawVertices, func(i, j int) bool {
		if rawVertices[i].key.z != rawVertices[j].key.z {
			return rawVertices[i].key.z < rawVertices[j].key.z
		}
		return rawVertices[i].key.x < rawVertices[j].key.x
	})
	reorder := make([]int, len(rawVertices))
	for newID, rv := range rawVertices {
		reorder[vertexID[rv.key]] = newID
	}
	b.Vertices = make([]Vertex, len(rawVertices))
	for newID, rv := range rawVertices {
		b.Vertices[newID] = Vertex{ID: newID, X: rv.x, Z: rv.z}
	}
	for hexIdx := range b.Hexes {
		for k := range b.Hexes[hexIdx].Vertices {
			b.Hexes[hexIdx].Vertices[k] = reorder[b.Hexes[hexIdx].Vertices[k]]
		}
	}

	// 3. Edges, deduplicated by endpoint pair, sorted by (A, B).
	type edgeKey struct{ a, b int }
	edgeID := make(map[edgeKey]int)
	var edgeOrder []edgeKey
	for hexIdx := range b.Hexes {
		h := &b.Hexes[hexIdx]
		for k := range 6 {
			a, c := h.Vertices[k], h.Vertices[(k+1)%6]
			if a > c {
				a, c = c, a
			}
			ek := edgeKey{a, c}
			if _, ok := edgeID[ek]; !ok {
				edgeID[ek] = -1
				edgeOrder = append(edgeOrder, ek)
			}
		}
	}
	sort.Slice(edgeOrder, func(i, j int) bool {
		if edgeOrder[i].a != edgeOrder[j].a {
			return edgeOrder[i].a < edgeOrder[j].a
		}
		return edgeOrder[i].b < edgeOrder[j].b
	})
	b.Edges = make([]Edge, len(edgeOrder))
	for id, ek := range edgeOrder {
		edgeID[ek] = id
		b.Edges[id] = Edge{ID: id, A: ek.a, B: ek.b}
	}
	for hexIdx := range b.Hexes {
		h := &b.Hexes[hexIdx]
		for k := range 6 {
			a, c := h.Vertices[k], h.Vertices[(k+1)%6]
			if a > c {
				a, c = c, a
			}
			eid := edgeID[edgeKey{a, c}]
			h.Edges[k] = eid
		}
	}

	// 4. Adjacency: vertices learn their hexes and edges; edges learn their hexes.
	for hexIdx := range b.Hexes {
		h := &b.Hexes[hexIdx]
		for _, vid := range h.Vertices {
			b.Vertices[vid].Hexes = appendUnique(b.Vertices[vid].Hexes, hexIdx)
		}
		for _, eid := range h.Edges {
			b.Edges[eid].Hexes = appendUnique(b.Edges[eid].Hexes, hexIdx)
		}
	}
	for eid := range b.Edges {
		e := &b.Edges[eid]
		e.Coastal = len(e.Hexes) == 1
		b.Vertices[e.A].Edges = appendUnique(b.Vertices[e.A].Edges, eid)
		b.Vertices[e.B].Edges = appendUnique(b.Vertices[e.B].Edges, eid)
	}
	// 5. Neighbor hexes across shared edges.
	for hexIdx := range b.Hexes {
		h := &b.Hexes[hexIdx]
		for _, eid := range h.Edges {
			for _, other := range b.Edges[eid].Hexes {
				if other != hexIdx {
					h.Neighbors = appendUnique(h.Neighbors, other)
				}
			}
		}
	}

	_ = hexAt
	return b
}

// Generate builds a complete playable board from seed: shuffled terrain, a
// rotated balanced number spiral and shuffled harbors on evenly spaced coast
// edges. The result is deterministic for a given seed.
func Generate(seed uint64) *Board {
	b := newTopology()
	b.Seed = seed
	r := rng.New(seed ^ 0x5eee_d5eed_5eed)

	// Terrain: 4 forest, 4 pasture, 4 fields, 3 hills, 3 mountains, 1 desert.
	terrains := []Terrain{
		TerrainForest, TerrainForest, TerrainForest, TerrainForest,
		TerrainPasture, TerrainPasture, TerrainPasture, TerrainPasture,
		TerrainFields, TerrainFields, TerrainFields, TerrainFields,
		TerrainHills, TerrainHills, TerrainHills,
		TerrainMountains, TerrainMountains, TerrainMountains,
		TerrainDesert,
	}
	r.Shuffle(len(terrains), func(i, j int) { terrains[i], terrains[j] = terrains[j], terrains[i] })
	for i := range b.Hexes {
		b.Hexes[i].Terrain = terrains[i]
		if terrains[i] == TerrainDesert {
			b.Desert = i
		}
	}

	// Number tokens: counter-clockwise spiral starting at a rotated corner.
	cornerOffset := r.IntN(6)
	startAngle := -60.0 + float64(cornerOffset)*60.0
	cursor := 0
	placeNumber := func(hexID int) {
		if b.Hexes[hexID].Terrain == TerrainDesert {
			return
		}
		b.Hexes[hexID].Number = numberSpiral[cursor]
		cursor++
	}
	for _, ring := range []int{2, 1} {
		var ids []int
		for i := range b.Hexes {
			h := &b.Hexes[i]
			if max(abs(h.Q), abs(h.R), abs(h.Q+h.R)) != ring {
				continue
			}
			ids = append(ids, i)
		}
		sort.SliceStable(ids, func(i, j int) bool {
			return angleFrom(b.Hexes[ids[i]], startAngle) < angleFrom(b.Hexes[ids[j]], startAngle)
		})
		for _, id := range ids {
			placeNumber(id)
		}
	}
	// Center hex gets the last number token unless it is the desert.
	center := -1
	for i := range b.Hexes {
		if b.Hexes[i].Q == 0 && b.Hexes[i].R == 0 {
			center = i
		}
	}
	placeNumber(center)
	repairNumberConflicts(b)

	// Harbors: choose evenly spaced coastal edges, rotated around the coast.
	var coastal []int
	for i := range b.Edges {
		if b.Edges[i].Coastal {
			coastal = append(coastal, i)
		}
	}
	sort.SliceStable(coastal, func(i, j int) bool {
		return edgeAngle(b, coastal[i]) < edgeAngle(b, coastal[j])
	})
	// Keep the front cove clear for the dice tray.
	var harborCoast []int
	for _, eid := range coastal {
		delta := math.Abs(math.Remainder(edgeAngle(b, eid)-diceCoveAngle, 2*math.Pi))
		if delta < diceCoveHalf {
			continue
		}
		harborCoast = append(harborCoast, eid)
	}
	coastOffset := r.IntN(len(harborCoast))
	chosen := make([]int, 0, numHarbors)
	for _, slot := range harborSlots {
		chosen = append(chosen, harborCoast[(slot+coastOffset)%len(harborCoast)])
	}
	types := append([]HarborType(nil), harborTypes...)
	r.Shuffle(len(types), func(i, j int) { types[i], types[j] = types[j], types[i] })
	for i, eid := range chosen {
		b.Edges[eid].Harbor = types[i]
	}

	return b
}

// angleFrom returns the clockwise-ish angular distance in degrees from
// startAngle to the hex center, normalized to [0, 360).
func angleFrom(h Hex, startAngle float64) float64 {
	angle := math.Atan2(h.Z, h.X) * 180 / math.Pi
	delta := math.Mod(angle-startAngle+360, 360)
	return delta
}

func edgeAngle(b *Board, edgeID int) float64 {
	e := b.Edges[edgeID]
	mx := (b.Vertices[e.A].X + b.Vertices[e.B].X) / 2
	mz := (b.Vertices[e.A].Z + b.Vertices[e.B].Z) / 2
	return math.Atan2(mz, mx)
}

// repairNumberConflicts enforces the two fairness rules from the variable
// set-up: 6 and 8 never touch, and no two adjacent hexes share a number.
// The balanced spiral normally already satisfies both; this is a safety net
// for unusual desert placements.
func repairNumberConflicts(b *Board) {
	for range 100 {
		if swapConflict(b) {
			continue
		}
		return
	}
}

func swapConflict(b *Board) bool {
	for i := range b.Hexes {
		h := &b.Hexes[i]
		if h.Number == 0 {
			continue
		}
		for _, j := range h.Neighbors {
			o := &b.Hexes[j]
			if o.Number == 0 || j < i {
				continue
			}
			conflict := (h.Number == 6 && o.Number == 8) || (h.Number == 8 && o.Number == 6) || h.Number == o.Number
			if !conflict {
				continue
			}
			// Try swapping o's token with any non-adjacent, valid hex.
			for k := range b.Hexes {
				if k == i || k == j || b.Hexes[k].Number == 0 {
					continue
				}
				o.Number, b.Hexes[k].Number = b.Hexes[k].Number, o.Number
				if !hexNumberValid(b, j) || !hexNumberValid(b, k) {
					o.Number, b.Hexes[k].Number = b.Hexes[k].Number, o.Number
					continue
				}
				return true
			}
		}
	}
	return false
}

func hexNumberValid(b *Board, hexID int) bool {
	h := &b.Hexes[hexID]
	for _, j := range h.Neighbors {
		o := &b.Hexes[j]
		if o.Number == 0 {
			continue
		}
		if h.Number == o.Number || (h.Number == 6 && o.Number == 8) || (h.Number == 8 && o.Number == 6) {
			return false
		}
	}
	return true
}

// Validate checks structural invariants. It is used by tests and generation
// sanity checks.
func (b *Board) Validate() error {
	if len(b.Hexes) != numHexes {
		return fmt.Errorf("board has %d hexes, want %d", len(b.Hexes), numHexes)
	}
	if len(b.Vertices) != numVertices {
		return fmt.Errorf("board has %d vertices, want %d", len(b.Vertices), numVertices)
	}
	if len(b.Edges) != numEdges {
		return fmt.Errorf("board has %d edges, want %d", len(b.Edges), numEdges)
	}
	terrains := map[Terrain]int{}
	numbers := map[int]int{}
	harbors := map[HarborType]int{}
	desertSeen := 0
	for _, h := range b.Hexes {
		terrains[h.Terrain]++
		if h.Terrain == TerrainDesert {
			desertSeen++
			if h.Number != 0 {
				return fmt.Errorf("desert hex %d has number %d", h.ID, h.Number)
			}
		} else {
			if h.Number < 2 || h.Number > 12 || h.Number == 7 {
				return fmt.Errorf("hex %d has invalid number %d", h.ID, h.Number)
			}
			numbers[h.Number]++
		}
	}
	wantTerrains := map[Terrain]int{
		TerrainForest: 4, TerrainPasture: 4, TerrainFields: 4,
		TerrainHills: 3, TerrainMountains: 3, TerrainDesert: 1,
	}
	for terrain, want := range wantTerrains {
		if terrains[terrain] != want {
			return fmt.Errorf("terrain %s count = %d, want %d", terrain, terrains[terrain], want)
		}
	}
	if desertSeen != 1 {
		return fmt.Errorf("desert count = %d, want 1", desertSeen)
	}
	wantNumbers := map[int]int{2: 1, 3: 2, 4: 2, 5: 2, 6: 2, 8: 2, 9: 2, 10: 2, 11: 2, 12: 1}
	for n, want := range wantNumbers {
		if numbers[n] != want {
			return fmt.Errorf("number %d count = %d, want %d", n, numbers[n], want)
		}
	}
	// Every vertex is on 2 or 3 hexes, every edge on 1 or 2.
	for _, v := range b.Vertices {
		if len(v.Hexes) < 1 || len(v.Hexes) > 3 {
			return fmt.Errorf("vertex %d touches %d hexes", v.ID, len(v.Hexes))
		}
	}
	for _, e := range b.Edges {
		if len(e.Hexes) < 1 || len(e.Hexes) > 2 {
			return fmt.Errorf("edge %d touches %d hexes", e.ID, len(e.Hexes))
		}
		if e.Coastal != (len(e.Hexes) == 1) {
			return fmt.Errorf("edge %d coastal flag inconsistent", e.ID)
		}
		if e.Harbor != "" {
			if !e.Coastal {
				return fmt.Errorf("edge %d has harbor but is not coastal", e.ID)
			}
			harbors[e.Harbor]++
		}
	}
	for harborType, want := range map[HarborType]int{
		HarborThreeToOne: 4, HarborBrick: 1, HarborLumber: 1,
		HarborWool: 1, HarborGrain: 1, HarborOre: 1,
	} {
		if harbors[harborType] != want {
			return fmt.Errorf("harbor %s count = %d, want %d", harborType, harbors[harborType], want)
		}
	}
	// Fairness: no 6 next to 8, no equal adjacent numbers.
	for i := range b.Hexes {
		h := &b.Hexes[i]
		for _, j := range h.Neighbors {
			if j <= i {
				continue
			}
			o := &b.Hexes[j]
			if h.Number == 0 || o.Number == 0 {
				continue
			}
			if h.Number == o.Number {
				return fmt.Errorf("adjacent hexes %d and %d both show %d", i, j, h.Number)
			}
			if (h.Number == 6 && o.Number == 8) || (h.Number == 8 && o.Number == 6) {
				return fmt.Errorf("6 and 8 are adjacent on hexes %d and %d", i, j)
			}
		}
	}
	return nil
}

func appendUnique(s []int, v int) []int {
	for _, x := range s {
		if x == v {
			return s
		}
	}
	return append(s, v)
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
