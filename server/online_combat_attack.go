package server

import (
	"math"
	"time"

	"game/internal/protocol"
)

type combatPoint struct {
	x, y float64
}

func combatTileCenter(tile protocol.Tile) combatPoint {
	return combatPoint{
		x: float64(tile.Column*protocol.TileSize + protocol.TileSize/2),
		y: float64(tile.Row*protocol.TileSize + protocol.TileSize/2),
	}
}

func (h *onlineHub) useDungeonItem(player *onlinePlayer, message protocol.Message) {
	if !player.canUseDungeonItem(message) || !player.combat.ownsItem(message.Item) {
		return
	}
	room := player.room
	now := room.dungeonTime(time.Now())
	drawAt := player.combat.bowDrawAt
	player.combat.bowDrawAt = time.Time{}
	if message.Item == protocol.ItemHealingPotion {
		if player.combat.drinkPotion() {
			player.sendCombat(room.combat.snapshot(), now)
		}
		return
	}
	weapon, found := protocol.Weapon(message.Item)
	if !found || player.position.ID == "" || now.Before(player.combat.nextUse) {
		return
	}
	from := combatPoint{float64(player.position.X), float64(player.position.Y)}
	if weapon.ProjectileSpeed > 0 {
		gripY := from.y + protocol.DungeonWeaponGripY
		if room.dungeonPositionWalkable(float32(from.x), float32(gripY)) {
			from.y = gripY
		}
	}
	dx, dy := float64(message.X)-from.x, float64(message.Y)-from.y
	length := math.Hypot(dx, dy)
	if length < 0.01 || math.IsNaN(length) || math.IsInf(length, 0) {
		return
	}
	direction := combatPoint{dx / length, dy / length}
	player.combat.nextUse = now.Add(weapon.Cooldown)
	if weapon.ProjectileSpeed > 0 {
		if message.Item == protocol.ItemBow {
			drawTime := time.Duration(0)
			if !drawAt.IsZero() {
				drawTime = now.Sub(drawAt)
			}
			weapon.Damage = protocol.BowDamage(drawTime)
		}
		h.launchDungeonProjectile(player, message.Item, weapon, from, direction, now)
		return
	}
	reach, _ := traceDungeonRay(room.dungeonWalkable, from, direction, float64(weapon.Range))
	sweep, hit := room.dungeonMelee(from, direction, weapon)
	h.broadcastRoom(room, protocol.Message{
		Action: protocol.ActionDungeonAttack, ID: player.id, Room: room.id, World: room.world,
		ServerTime: now.UnixMilli(),
		Attack: &protocol.DungeonAttack{
			Item: message.Item, FromX: float32(from.x), FromY: float32(from.y),
			ToX: float32(from.x + direction.x*reach), ToY: float32(from.y + direction.y*reach), Sweep: sweep,
		},
	}, nil)
	if hit {
		room.refreshDungeonDoors()
		h.broadcastDungeonCombat(room, now)
	}
}

func (p *onlinePlayer) canUseDungeonItem(message protocol.Message) bool {
	room := p.room
	return room != nil && room.combat != nil && message.Room == room.id && message.World == room.world &&
		p.combat.vitals.HP > 0 && room.dungeonPausedAt.IsZero()
}

func (p *onlinePlayer) setDungeonBowDraw(message protocol.Message, now time.Time) {
	if !p.canUseDungeonItem(message) {
		return
	}
	if message.Action == protocol.ActionDungeonBowCancel {
		p.combat.bowDrawAt = time.Time{}
	} else if p.combat.ownsItem(protocol.ItemBow) {
		p.combat.bowDrawAt = now
	}
}

func (r *onlineRoom) dungeonContactDamage(position combatPoint) int {
	damage := 0
	for index, enemy := range r.dungeon.Enemies {
		_, ranged := protocol.EnemyRangedWeapon(enemy.Kind)
		if r.combat.enemyHP[index] == 0 || ranged || protocol.IsDungeonMage(enemy.Kind) {
			continue
		}
		if index < len(r.combat.enemies) && !r.dungeonTargetInRoom(r.combat.enemies[index].home, position) {
			continue
		}
		reach, attack := 22.0, 8
		switch enemy.Kind {
		case protocol.EnemySkeleton:
			reach, attack = 28, 12
		case protocol.EnemyMimic:
			reach, attack = 23, 16
		}
		if attack <= damage {
			continue
		}
		target := r.enemyPosition(index)
		dx, dy := target.x-position.x, target.y-position.y
		distance := math.Hypot(dx, dy)
		if distance <= reach && r.dungeonLineClear(position, dx, dy, distance) {
			damage = attack
		}
	}
	return r.dungeon.EnemyPower(damage)
}

func (r *onlineRoom) dungeonLineClear(from combatPoint, dx, dy, distance float64) bool {
	if distance == 0 {
		return true
	}
	reach, _ := traceDungeonRay(r.dungeonWalkable, from, combatPoint{dx / distance, dy / distance}, distance)
	return reach == distance
}

func dungeonWallDistance(floor *protocol.DungeonFloor, from, direction combatPoint, reach float64) float64 {
	distance, _ := traceDungeonRay(floor.Walkable, from, direction, reach)
	return distance
}

// traceDungeonRay stops at the first blocked tile. An exact corner checks both faces.
func traceDungeonRay(walkable func(protocol.Tile) bool, from, direction combatPoint, reach float64) (float64, protocol.Tile) {
	column := int(from.x / protocol.TileSize)
	row := int(from.y / protocol.TileSize)
	start := protocol.Tile{Column: column, Row: row}
	if !walkable(start) {
		return 0, start
	}
	stepX, edgeX, deltaX := nextDungeonBoundary(from.x, direction.x, column)
	stepY, edgeY, deltaY := nextDungeonBoundary(from.y, direction.y, row)
	for min(edgeX, edgeY) < reach {
		crossing := min(edgeX, edgeY)
		switch {
		case edgeX < edgeY:
			column += stepX
			edgeX += deltaX
		case edgeY < edgeX:
			row += stepY
			edgeY += deltaY
		default:
			for _, neighbor := range [...]protocol.Tile{{Column: column + stepX, Row: row}, {Column: column, Row: row + stepY}} {
				if !walkable(neighbor) {
					return crossing, neighbor
				}
			}
			column += stepX
			row += stepY
			edgeX += deltaX
			edgeY += deltaY
		}
		tile := protocol.Tile{Column: column, Row: row}
		if !walkable(tile) {
			return crossing, tile
		}
	}
	return reach, protocol.Tile{}
}

func nextDungeonBoundary(origin, direction float64, index int) (step int, distance, delta float64) {
	if direction > 0 {
		return 1, (float64((index+1)*protocol.TileSize) - origin) / direction, protocol.TileSize / direction
	}
	if direction < 0 {
		return -1, (origin - float64(index*protocol.TileSize)) / -direction, protocol.TileSize / -direction
	}
	return 0, math.Inf(1), math.Inf(1)
}
