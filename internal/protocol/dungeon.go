package protocol

import "strconv"

const TileSize = 16

const (
	MaxDungeonSide    = 96
	MaxDungeonEnemies = 128
	MaxDungeonCrates  = 224
	MaxDungeonDoors   = 1024
	MaxEnemyPath      = 12
	maxDungeonRooms   = 32
)

const (
	EnemySlime      = "slime"
	EnemySkeleton   = "skeleton"
	EnemyArcher     = "archer"
	EnemyShotgunner = "shotgunner"
	EnemySniper     = "sniper"
	EnemyGunner     = "gunner"
	EnemyHealer     = "healer"
	EnemyMeteorMage = "meteor_mage"
	EnemyMimic      = "mimic"
)

type DungeonLayout string

const (
	DungeonLayoutClassic DungeonLayout = "classic"
	DungeonLayoutCastle  DungeonLayout = "castle"
)

type Tile struct {
	Column int `json:"column"`
	Row    int `json:"row"`
}

// DungeonRoom describes the bounds of a room. Tiles determines which points
// inside those bounds are walkable.
type DungeonRoom struct {
	Column int `json:"column"`
	Row    int `json:"row"`
	Width  int `json:"width"`
	Height int `json:"height"`
	Waves  int `json:"waves,omitempty"`
}

func (room DungeonRoom) Contains(tile Tile) bool {
	return tile.Column >= room.Column && tile.Column < room.Column+room.Width &&
		tile.Row >= room.Row && tile.Row < room.Row+room.Height
}

type EnemySpawn struct {
	Tile Tile   `json:"tile"`
	Kind string `json:"kind"`
	Wave int    `json:"wave,omitempty"`
}

// DungeonDoor closes a walkable tile along a combat room's perimeter.
type DungeonDoor struct {
	Tile       Tile `json:"tile"`
	Room       int  `json:"room"`
	Horizontal bool `json:"horizontal,omitempty"`
}

// DungeonFloor is the server-generated map shared by everyone in a run.
// Tiles is a row-major grid of '.' (floor) and '#' (wall).
type DungeonFloor struct {
	Seed      int64             `json:"seed"`
	Level     int               `json:"level"`
	Layout    DungeonLayout     `json:"layout,omitempty"`
	Width     int               `json:"width"`
	Height    int               `json:"height"`
	Tiles     string            `json:"tiles"`
	Spawn     Tile              `json:"spawn"`
	Exit      Tile              `json:"exit"`
	Rooms     []DungeonRoom     `json:"rooms,omitempty"`
	Enemies   []EnemySpawn      `json:"enemies,omitempty"`
	Crates    []Tile            `json:"crates,omitempty"`
	Doors     []DungeonDoor     `json:"doors,omitempty"`
	Features  []DungeonFeature  `json:"features,omitempty"`
	Obstacles []DungeonObstacle `json:"obstacles,omitempty"`
}

func DungeonWorld(level int) string {
	return WorldDungeon + "-" + strconv.Itoa(level)
}

func (floor *DungeonFloor) Valid() bool {
	if floor == nil || floor.Level < 1 || floor.Width < 3 || floor.Width > MaxDungeonSide ||
		floor.Height < 3 || floor.Height > MaxDungeonSide || len(floor.Tiles) != floor.Width*floor.Height ||
		floor.Spawn == floor.Exit || !floor.Walkable(floor.Spawn) || !floor.Walkable(floor.Exit) ||
		len(floor.Rooms) > maxDungeonRooms || len(floor.Enemies) > MaxDungeonEnemies ||
		len(floor.Crates) > MaxDungeonCrates || len(floor.Doors) > MaxDungeonDoors {
		return false
	}
	// Older servers omit Layout and use the classic floor.
	switch floor.Layout {
	case "", DungeonLayoutClassic, DungeonLayoutCastle:
	default:
		return false
	}
	for index, room := range floor.Rooms {
		if room.Width < 1 || room.Height < 1 || room.Column < 0 || room.Row < 0 ||
			room.Column > floor.Width-room.Width || room.Row > floor.Height-room.Height ||
			(room.Waves != 0 && room.Waves != 2 && room.Waves != 3) {
			return false
		}
		for _, other := range floor.Rooms[:index] {
			if room.Column < other.Column+other.Width && other.Column < room.Column+room.Width &&
				room.Row < other.Row+other.Height && other.Row < room.Row+room.Height {
				return false
			}
		}
	}
	occupied := make(map[Tile]struct{}, len(floor.Enemies)+len(floor.Crates)+2)
	occupied[floor.Spawn], occupied[floor.Exit] = struct{}{}, struct{}{}
	for _, enemy := range floor.Enemies {
		if !floor.Walkable(enemy.Tile) || EnemyMaxHP(enemy.Kind) == 0 {
			return false
		}
		if _, duplicate := occupied[enemy.Tile]; duplicate {
			return false
		}
		occupied[enemy.Tile] = struct{}{}
	}
	for _, tile := range floor.Crates {
		if _, duplicate := occupied[tile]; duplicate || !floor.Walkable(tile) {
			return false
		}
		occupied[tile] = struct{}{}
	}
	for _, door := range floor.Doors {
		if _, duplicate := occupied[door.Tile]; duplicate || !floor.Walkable(door.Tile) ||
			door.Room < 0 || door.Room >= len(floor.Rooms) || !doorOnPerimeter(floor.Rooms[door.Room], door.Tile) {
			return false
		}
		occupied[door.Tile] = struct{}{}
	}
	for i := range len(floor.Tiles) {
		if floor.Tiles[i] != '.' && floor.Tiles[i] != '#' {
			return false
		}
	}
	return floor.validObstacles(occupied) && floor.validFeatures(occupied) && floor.validDungeonWaves()
}

func doorOnPerimeter(room DungeonRoom, tile Tile) bool {
	return room.Contains(tile) && (tile.Column == room.Column || tile.Column == room.Column+room.Width-1 ||
		tile.Row == room.Row || tile.Row == room.Row+room.Height-1)
}

func (floor *DungeonFloor) Walkable(tile Tile) bool {
	return tile.Column >= 0 && tile.Column < floor.Width &&
		tile.Row >= 0 && tile.Row < floor.Height &&
		floor.Tiles[tile.Row*floor.Width+tile.Column] == '.'
}

func (floor *DungeonFloor) ContainsPosition(x, y float32) bool {
	return x >= 0 && y >= 0 && x < float32(floor.Width*TileSize) && y < float32(floor.Height*TileSize)
}
