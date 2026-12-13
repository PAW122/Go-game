package server

import (
	"math"
	"time"

	"game/internal/protocol"
)

func indexDungeonObstacles(obstacles []protocol.DungeonObstacle) map[protocol.Tile]protocol.DungeonObstacleKind {
	indexed := make(map[protocol.Tile]protocol.DungeonObstacleKind, len(obstacles))
	for _, obstacle := range obstacles {
		indexed[obstacle.Tile] = obstacle.Kind
	}
	return indexed
}

func (r *onlineRoom) dungeonObstacleAt(tile protocol.Tile) protocol.DungeonObstacleKind {
	if r.combat == nil {
		return ""
	}
	return r.combat.obstacles[tile]
}

func (r *onlineRoom) dungeonGroundPositionWalkable(x, y float32) bool {
	return r.dungeonPositionWalkable(x, y) && r.dungeonObstacleAt(dungeonPlayerTile(x, y)) != protocol.ObstacleWater
}

func (r *onlineRoom) dungeonMovementObstacle(previous protocol.PlayerState, x, y float32, kind protocol.DungeonObstacleKind) (protocol.Tile, bool) {
	if r.combat == nil || len(r.combat.obstacles) == 0 {
		return protocol.Tile{}, false
	}
	end := dungeonPlayerTile(x, y)
	from := combatPoint{float64(previous.X), float64(previous.Y)}
	dx, dy := float64(x)-from.x, float64(y)-from.y
	if distance := math.Hypot(dx, dy); previous.ID != "" && distance > 0 {
		start := dungeonPlayerTile(previous.X, previous.Y)
		passable := func(tile protocol.Tile) bool {
			// A player already standing on water can step back onto dry land.
			return r.dungeonObstacleAt(tile) != kind || (kind == protocol.ObstacleWater && tile == start)
		}
		reach, blocked := traceDungeonRay(passable, from, combatPoint{dx / distance, dy / distance}, distance)
		if reach < distance {
			return blocked, true
		}
	}
	return end, r.dungeonObstacleAt(end) == kind
}

func (r *onlineRoom) damagePlayerOnSpikes(player *onlinePlayer, previous protocol.PlayerState, now time.Time) bool {
	if player.combat.vitals.HP == 0 || player.position.ID == "" || now.Before(player.combat.nextDamage) ||
		protocol.DungeonSpikePhase(r.dungeon.Seed, now.UnixMilli()) != protocol.SpikesRaised {
		return false
	}
	tile, struck := r.dungeonMovementObstacle(previous, player.position.X, player.position.Y, protocol.ObstacleSpikes)
	if !struck {
		return false
	}
	player.takeDungeonDamage(protocol.DungeonSpikeDamage, combatTileCenter(tile), now)
	return true
}
