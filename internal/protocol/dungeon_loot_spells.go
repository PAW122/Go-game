package protocol

import "time"

const (
	DungeonChestCoins           = 8
	MaxDungeonCoins             = 4*MaxDungeonEnemies + DungeonChestCoins
	MaxDungeonItemDrops         = 32
	DungeonPickupRange          = 24
	DungeonItemDropFlightMillis = 280
)

type DungeonCoin struct {
	ID    uint32  `json:"id"`
	X     float32 `json:"x"`
	Y     float32 `json:"y"`
	Value int     `json:"value"`
}

type DungeonItemDrop struct {
	ID       uint64   `json:"id"`
	Item     ItemKind `json:"item"`
	Quantity int      `json:"quantity"`
	X        float32  `json:"x"`
	Y        float32  `json:"y"`
	ChestAt  int64    `json:"chest_at,omitempty"` // Unix milliseconds at which the chest opened.
}

const (
	DungeonMageRange          = 10 * TileSize
	DungeonHealRadius         = 5 * TileSize
	DungeonMeteorRadius       = 2 * TileSize
	DungeonHealEffectMillis   = 700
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
	Kind    DungeonSpellKind `json:"kind"`
	X       float32          `json:"x"`
	Y       float32          `json:"y"`
	At      int64            `json:"at"`                // Unix milliseconds at which the spell takes effect.
	Targets []int            `json:"targets,omitempty"` // Enemy indices whose HP this cast restored.
}

func IsDungeonMage(kind string) bool {
	return kind == EnemyHealer || kind == EnemyMeteorMage
}

func (combat *DungeonCombat) validDropsAndSpells(floor *DungeonFloor) bool {
	if combat.Coins < 0 || len(combat.CoinDrops) > MaxDungeonCoins ||
		len(combat.ItemDrops) > MaxDungeonItemDrops || len(combat.Spells) > maxDungeonSpells {
		return false
	}
	if len(combat.CoinDrops) == 0 && len(combat.ItemDrops) == 0 && len(combat.Spells) == 0 {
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
	seenItems := make(map[uint64]bool, len(combat.ItemDrops))
	for _, drop := range combat.ItemDrops {
		if drop.ID == 0 || seenItems[drop.ID] || drop.Quantity < 1 ||
			!dungeonWalkablePoint(floor, drop.X, drop.Y) || drop.ChestAt < 0 ||
			(drop.ChestAt > 0 && !combat.ChestOpened) {
			return false
		}
		if _, weapon := Weapon(drop.Item); drop.Item != ItemHealingPotion && (!weapon || drop.Quantity != 1) {
			return false
		}
		seenItems[drop.ID] = true
	}
	for _, spell := range combat.Spells {
		if (spell.Kind != SpellHeal && spell.Kind != SpellMeteor) || spell.At <= 0 ||
			!dungeonWalkablePoint(floor, spell.X, spell.Y) {
			return false
		}
		if len(spell.Targets) == 0 {
			continue
		}
		if spell.Kind != SpellHeal || len(spell.Targets) > len(floor.Enemies) {
			return false
		}
		var healed [MaxDungeonEnemies]bool
		for _, target := range spell.Targets {
			if target < 0 || target >= len(floor.Enemies) || target >= len(healed) || healed[target] {
				return false
			}
			healed[target] = true
		}
	}
	return true
}

func dungeonWalkablePoint(floor *DungeonFloor, x, y float32) bool {
	return dungeonPointValid(floor, x, y) && floor.Walkable(Tile{Column: int(x / TileSize), Row: int(y / TileSize)})
}
