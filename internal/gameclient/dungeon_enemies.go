package gameclient

import (
	"slices"
	"time"

	"game/internal/protocol"
)

func (o *Online) updateDungeonCombat(combat *protocol.DungeonCombat, now time.Time, reset bool) {
	previous := o.state.Combat
	o.state.Combat = combat
	o.updateDungeonCoinBlends(previous, combat, now, reset)
	positions := combat.EnemyPositions
	if reset || previous == nil || len(positions) == 0 || len(positions) != len(previous.EnemyPositions) {
		o.enemyBlends = nil
		return
	}
	if len(o.enemyBlends) != len(positions) {
		o.enemyBlends = make([]positionBlend, len(positions))
	}
	const maxStep = 2 * protocol.TileSize
	for index, position := range positions {
		old := previous.EnemyPositions[index]
		if position.X == old.X && position.Y == old.Y {
			continue
		}
		blend := &o.enemyBlends[index]
		x, y := blend.coordinatesAt(old.X, old.Y, now)
		dx, dy := position.X-x, position.Y-y
		if dx*dx+dy*dy > maxStep*maxStep {
			*blend = positionBlend{}
			continue
		}
		*blend = positionBlend{fromX: x, fromY: y, updated: now, duration: maxBlend}
	}
}

func (o *Online) updateDungeonCoinBlends(previous, current *protocol.DungeonCombat, now time.Time, reset bool) {
	if reset || previous == nil || len(previous.CoinDrops) == 0 || len(current.CoinDrops) == 0 {
		o.coinBlends = nil
		return
	}
	var oldByID [protocol.MaxDungeonCoins + 1]protocol.DungeonCoin
	for _, coin := range previous.CoinDrops {
		oldByID[coin.ID] = coin
	}
	var blends map[uint32]positionBlend
	for _, coin := range current.CoinDrops {
		old := oldByID[coin.ID]
		if old.ID == 0 {
			continue
		}
		blend := o.coinBlends[coin.ID]
		if coin.X != old.X || coin.Y != old.Y {
			x, y := blend.coordinatesAt(old.X, old.Y, now)
			blend = positionBlend{fromX: x, fromY: y, updated: now, duration: maxBlend}
		}
		if now.Sub(blend.updated) < blend.duration {
			if blends == nil {
				blends = make(map[uint32]positionBlend)
			}
			blends[coin.ID] = blend
		}
	}
	o.coinBlends = blends
}

func (o *Online) displayDungeonEnemies(positions []protocol.DungeonEnemyState, now time.Time) []protocol.DungeonEnemyState {
	display := slices.Clone(positions)
	for index, blend := range o.enemyBlends {
		enemy := &display[index]
		enemy.X, enemy.Y = blend.coordinatesAt(enemy.X, enemy.Y, now)
	}
	return display
}
