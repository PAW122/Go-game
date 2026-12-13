package server

import "game/internal/protocol"

type dungeonCrates struct {
	hp     []int
	byTile map[protocol.Tile]int
}

func newDungeonCrates(tiles []protocol.Tile) dungeonCrates {
	crates := dungeonCrates{
		hp:     make([]int, len(tiles)),
		byTile: make(map[protocol.Tile]int, len(tiles)),
	}
	for index, tile := range tiles {
		crates.hp[index] = protocol.CrateMaxHP
		crates.byTile[tile] = index
	}
	return crates
}

func (r *onlineRoom) crateAt(tile protocol.Tile) int {
	if r.combat == nil {
		return -1
	}
	crates := &r.combat.crates
	if index, found := crates.byTile[tile]; found && crates.hp[index] > 0 {
		return index
	}
	return -1
}

func (r *onlineRoom) damageCrate(index, damage int) bool {
	if r.combat == nil || index < 0 || index >= len(r.combat.crates.hp) || damage <= 0 {
		return false
	}
	hp := &r.combat.crates.hp[index]
	if *hp == 0 {
		return false
	}
	*hp = max(0, *hp-damage)
	return true
}

func (r *onlineRoom) dungeonWalkable(tile protocol.Tile) bool {
	return r.dungeonWalkableWithoutCrates(tile) && r.crateAt(tile) < 0
}

func (r *onlineRoom) dungeonWalkableWithoutCrates(tile protocol.Tile) bool {
	return r.dungeon != nil && r.dungeon.Walkable(tile) && !r.dungeonDoorClosed(tile)
}

func (r *onlineRoom) dungeonPositionWalkable(x, y float32) bool {
	if r.dungeon == nil || !dungeonPositionWalkable(r.dungeon, x, y) {
		return false
	}
	tile := protocol.Tile{Column: int(x / protocol.TileSize), Row: int(y / protocol.TileSize)}
	return r.crateAt(tile) < 0 && !r.dungeonDoorClosed(tile)
}
