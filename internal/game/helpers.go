package game

import (
	"encoding/json"

	"github.com/kalebsmith/unsettled-settlers/internal/board"
	"github.com/kalebsmith/unsettled-settlers/internal/rng"
)

func newRNG(state uint64) *rng.SplitMix { return rng.FromState(state) }

func marshalJSON(v any) ([]byte, error) { return json.Marshal(v) }

func unmarshalJSON(data []byte, v any) error { return json.Unmarshal(data, v) }

func intPtr(v int) *int { return &v }

func resourcePtr(r Resource) *Resource { return &r }

func terrainResource(t board.Terrain) (Resource, bool) {
	switch t {
	case board.TerrainForest:
		return Lumber, true
	case board.TerrainPasture:
		return Wool, true
	case board.TerrainFields:
		return Grain, true
	case board.TerrainHills:
		return Brick, true
	case board.TerrainMountains:
		return Ore, true
	default:
		return "", false
	}
}
