package protocol

import "strconv"

const TileSize = 16

const (
	EnemySlime    = "slime"
	EnemySkeleton = "skeleton"
)

type Tile struct {
	Column int `json:"column"`
	Row    int `json:"row"`
}

type EnemySpawn struct {
	Tile Tile   `json:"tile"`
	Kind string `json:"kind"`
}

// DungeonFloor is the server-generated map shared by everyone in a run.
// Tiles is a row-major grid of '.' (floor) and '#' (wall).
type DungeonFloor struct {
	Seed    int64        `json:"seed"`
	Level   int          `json:"level"`
	Width   int          `json:"width"`
	Height  int          `json:"height"`
	Tiles   string       `json:"tiles"`
	Spawn   Tile         `json:"spawn"`
	Exit    Tile         `json:"exit"`
	Enemies []EnemySpawn `json:"enemies,omitempty"`
}

func DungeonWorld(level int) string {
	return WorldDungeon + "-" + strconv.Itoa(level)
}

func (floor *DungeonFloor) Valid() bool {
	if floor == nil || floor.Level < 1 || floor.Width < 3 || floor.Width > 80 ||
		floor.Height < 3 || floor.Height > 80 || len(floor.Tiles) != floor.Width*floor.Height ||
		floor.Spawn == floor.Exit || !floor.Walkable(floor.Spawn) || !floor.Walkable(floor.Exit) ||
		len(floor.Enemies) > 64 {
		return false
	}
	occupied := make(map[Tile]struct{}, len(floor.Enemies))
	for _, enemy := range floor.Enemies {
		if !floor.Walkable(enemy.Tile) || enemy.Tile == floor.Spawn || enemy.Tile == floor.Exit ||
			(enemy.Kind != EnemySlime && enemy.Kind != EnemySkeleton) {
			return false
		}
		if _, duplicate := occupied[enemy.Tile]; duplicate {
			return false
		}
		occupied[enemy.Tile] = struct{}{}
	}
	for i := range len(floor.Tiles) {
		if floor.Tiles[i] != '.' && floor.Tiles[i] != '#' {
			return false
		}
	}
	return true
}

func (floor *DungeonFloor) Walkable(tile Tile) bool {
	return tile.Column >= 0 && tile.Column < floor.Width &&
		tile.Row >= 0 && tile.Row < floor.Height &&
		floor.Tiles[tile.Row*floor.Width+tile.Column] == '.'
}
