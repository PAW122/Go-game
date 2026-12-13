package server

import (
	"math"

	"game/internal/protocol"
)

var healerMeleeClearance = func() float64 {
	var reach float32
	for _, item := range [...]protocol.ItemKind{protocol.ItemAxe, protocol.ItemSword, protocol.ItemSpear} {
		if weapon, found := protocol.Weapon(item); found && weapon.Melee {
			reach = max(reach, weapon.Range)
		}
	}
	// Clearance is measured to the sprite bounds, with room for movement between ticks.
	return float64(reach) + protocol.TileSize/4
}()

type healerRetreatSpot struct {
	clearance        float64
	steps            uint8
	safe, spikes     bool
	guarded, deadEnd bool
}

func (r *onlineRoom) healerThreatsInRoom(home int, targets []dungeonEnemyTarget) []combatPoint {
	var threats []combatPoint
	for _, target := range targets {
		tile := enemyTile(target.position)
		if _, doorway := r.combat.doors.byTile[tile]; !doorway && (home < 0 || r.dungeon.Rooms[home].Contains(tile)) {
			threats = append(threats, target.position)
		}
	}
	return threats
}

func (r *onlineRoom) dungeonHealerDestination(healer *dungeonEnemy, threats []combatPoint) combatPoint {
	var guards []combatPoint
	for index, ally := range r.combat.enemies {
		if r.combat.enemyHP[index] > 0 && ally.home == healer.home && r.dungeon.Enemies[index].Kind != protocol.EnemyHealer {
			guards = append(guards, ally.position)
		}
	}

	goal := healer.position
	best := r.scoreHealerSpot(healer.home, goal, threats, guards, 0)
	if best.safe && !best.spikes && !best.deadEnd && (best.guarded || len(guards) == 0) {
		return goal
	}
	// Only consider positions the existing room pathfinder can reach.
	for index, distance := range r.enemyRouteDistances(healer.home, enemyTile(healer.position)) {
		if distance == 0 {
			continue
		}
		tile := protocol.Tile{Column: index % r.dungeon.Width, Row: index / r.dungeon.Width}
		position := combatTileCenter(tile)
		candidate := r.scoreHealerSpot(healer.home, position, threats, guards, distance)
		if candidate.preferredTo(best) {
			goal, best = position, candidate
		}
	}
	return goal
}

func (r *onlineRoom) scoreHealerSpot(home int, position combatPoint, threats, guards []combatPoint, steps uint8) healerRetreatSpot {
	sprite, _ := enemySpriteHitbox(protocol.EnemyHealer, position)
	clearance := math.Inf(1)
	var nearest combatPoint
	for _, threat := range threats {
		dx := max(sprite.left-threat.x, threat.x-sprite.right, 0)
		dy := max(sprite.top-threat.y, threat.y-sprite.bottom, 0)
		distance := dx*dx + dy*dy
		if distance < clearance || (distance == clearance && (threat.x < nearest.x || (threat.x == nearest.x && threat.y < nearest.y))) {
			clearance, nearest = distance, threat
		}
	}
	clearance = math.Sqrt(clearance)
	tile := enemyTile(position)
	var horizontal, vertical int
	for _, offset := range enemyRouteDirections {
		if r.enemyAllowsTile(home, protocol.Tile{Column: tile.Column + offset.Column, Row: tile.Row + offset.Row}) {
			if offset.Column != 0 {
				horizontal++
			} else {
				vertical++
			}
		}
	}
	return healerRetreatSpot{
		clearance: clearance, steps: steps, safe: clearance >= healerMeleeClearance,
		spikes:  r.dungeonObstacleAt(tile) == protocol.ObstacleSpikes,
		deadEnd: horizontal+vertical < 2 || (horizontal == 1 && vertical == 1),
		guarded: healerBehindGuard(position, nearest, guards),
	}
}

func healerBehindGuard(position, threat combatPoint, guards []combatPoint) bool {
	dx, dy := threat.x-position.x, threat.y-position.y
	distance := math.Hypot(dx, dy)
	if distance == 0 {
		return false
	}
	dx, dy = dx/distance, dy/distance
	for _, guard := range guards {
		gx, gy := guard.x-position.x, guard.y-position.y
		ahead := gx*dx + gy*dy
		if ahead >= protocol.TileSize && ahead < distance && math.Abs(gx*dy-gy*dx) <= 2*protocol.TileSize &&
			gx*gx+gy*gy <= protocol.DungeonHealRadius*protocol.DungeonHealRadius {
			return true
		}
	}
	return false
}

func (spot healerRetreatSpot) preferredTo(other healerRetreatSpot) bool {
	switch {
	case spot.safe != other.safe:
		return spot.safe
	case !spot.safe && spot.escapeClearance() != other.escapeClearance():
		return spot.escapeClearance() > other.escapeClearance()
	case spot.spikes != other.spikes:
		return !spot.spikes
	case spot.guarded != other.guarded:
		return spot.guarded
	case spot.deadEnd != other.deadEnd:
		return !spot.deadEnd
	default:
		return spot.steps < other.steps
	}
}

func (spot healerRetreatSpot) escapeClearance() float64 {
	if spot.deadEnd {
		return spot.clearance - protocol.TileSize/2
	}
	return spot.clearance
}
