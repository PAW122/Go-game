package server

import (
	"math"
	"time"

	"game/internal/protocol"
)

const (
	dungeonCoinMagnetRadius = 4 * protocol.TileSize
	dungeonCoinPickupRadius = 7
)

func (r *onlineRoom) damageEnemy(index, damage int, attacker *onlinePlayer) bool {
	hp := r.combat.enemyHP[index]
	if hp == 0 || damage <= 0 {
		return false
	}
	remaining := max(0, hp-damage)
	if remaining == 0 {
		r.dropDungeonCoins(index, r.enemyPosition(index))
		if attacker != nil && attacker.room == r {
			attacker.discoveries.AddEnemy(r.dungeon.Enemies[index].Kind)
		}
	}
	r.combat.enemyHP[index] = remaining
	return true
}

func (r *onlineRoom) dropDungeonCoins(index int, position combatPoint) {
	if !r.dungeonGroundPositionWalkable(float32(position.x), float32(position.y)) {
		position = combatTileCenter(r.dungeon.Enemies[index].Tile)
	}
	offsets := [...]combatPoint{{x: -6}, {x: 6}, {y: -6}, {y: 6}}
	for i := 0; i < 2+index%3; i++ {
		offset := offsets[(i+index)%len(offsets)]
		x, y := float32(position.x+offset.x), float32(position.y+offset.y)
		if !r.dungeonGroundPositionWalkable(x, y) {
			x, y = float32(position.x), float32(position.y)
		}
		r.combat.coins = append(r.combat.coins, protocol.DungeonCoin{
			ID: uint32(index*len(offsets) + i + 1), X: x, Y: y, Value: 1,
		})
	}
}

func (r *onlineRoom) advanceDungeonCoins(elapsed time.Duration) bool {
	if len(r.combat.coins) == 0 {
		return false
	}
	targets := r.dungeonEnemyTargets()
	if len(targets) == 0 {
		return false
	}
	changed := false
	remaining := r.combat.coins[:0]
	for _, coin := range r.combat.coins {
		from := combatPoint{float64(coin.X), float64(coin.Y)}
		target, visible := r.nearestVisibleEnemyTarget(from, targets, dungeonCoinMagnetRadius, -1)
		if visible {
			dx, dy := target.position.x-from.x, target.position.y-from.y
			distance := math.Hypot(dx, dy)
			// Close coins travel faster so the last part of the pickup snaps to the player.
			speed := 54 + 122*(1-distance/dungeonCoinMagnetRadius)
			travel := speed * elapsed.Seconds()
			if distance-travel <= dungeonCoinPickupRadius {
				r.members[target.id].combat.coins += coin.Value
				changed = true
				continue
			}
			x := float32(from.x + dx*travel/distance)
			y := float32(from.y + dy*travel/distance)
			if (x != coin.X || y != coin.Y) && r.dungeonPositionWalkable(x, y) {
				coin.X, coin.Y = x, y
				changed = true
			}
		}
		remaining = append(remaining, coin)
	}
	r.combat.coins = remaining
	return changed
}
