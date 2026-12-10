package protocol

import "time"

const MaxDungeonCoins = 4 * MaxDungeonEnemies

type DungeonCoin struct {
	ID    uint32  `json:"id"`
	X     float32 `json:"x"`
	Y     float32 `json:"y"`
	Value int     `json:"value"`
}

const (
	DungeonMageRange          = 10 * TileSize
	DungeonHealRadius         = 5 * TileSize
	DungeonMeteorRadius       = 2 * TileSize
	DungeonHealEffectMillis   = 450
	DungeonMeteorEffectMillis = 350
	DungeonMeteorWindup       = 1100 * time.Millisecond
	maxDungeonSpells          = 2 * MaxDungeonEnemies
)

type DungeonSpellKind string

const (
	SpellHeal   DungeonSpellKind = "heal"
	SpellMeteor DungeonSpellKind = "meteor"
)

type DungeonSpell struct {
	Kind DungeonSpellKind `json:"kind"`
	X    float32          `json:"x"`
	Y    float32          `json:"y"`
	At   int64            `json:"at"` // Unix milliseconds at which the spell takes effect.
}

func IsDungeonMage(kind string) bool {
	return kind == EnemyHealer || kind == EnemyMeteorMage
}

func (combat *DungeonCombat) validDropsAndSpells(floor *DungeonFloor) bool {
	if combat.Coins < 0 || len(combat.CoinDrops) > MaxDungeonCoins || len(combat.Spells) > maxDungeonSpells {
		return false
	}
	if len(combat.CoinDrops) == 0 && len(combat.Spells) == 0 {
		return true
	}
	if floor.Width < 1 || floor.Height < 1 || floor.Width > MaxDungeonSide ||
		floor.Height > MaxDungeonSide || len(floor.Tiles) != floor.Width*floor.Height {
		return false
	}
	var seen [MaxDungeonCoins + 1]bool
	for _, coin := range combat.CoinDrops {
		if coin.ID == 0 || coin.ID > MaxDungeonCoins || seen[coin.ID] || coin.Value <= 0 ||
			!dungeonWalkablePoint(floor, coin.X, coin.Y) {
			return false
		}
		seen[coin.ID] = true
	}
	for _, spell := range combat.Spells {
		if (spell.Kind != SpellHeal && spell.Kind != SpellMeteor) || spell.At <= 0 ||
			!dungeonWalkablePoint(floor, spell.X, spell.Y) {
			return false
		}
	}
	return true
}

func dungeonWalkablePoint(floor *DungeonFloor, x, y float32) bool {
	return dungeonPointValid(floor, x, y) && floor.Walkable(Tile{Column: int(x / TileSize), Row: int(y / TileSize)})
}
