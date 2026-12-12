package server

import (
	"math"
	"time"

	"game/internal/protocol"
)

const dungeonProjectileInterval = 25 * time.Millisecond

type dungeonProjectile struct {
	id              uint64
	item            protocol.ItemKind
	from, direction combatPoint
	started         time.Time
	speed, reach    float64
	damage          int
	blockedByWall   bool
	traveled        float64
	hostile         bool
}

func (p dungeonProjectile) pointAt(distance float64) combatPoint {
	return combatPoint{p.from.x + p.direction.x*distance, p.from.y + p.direction.y*distance}
}

func (h *onlineHub) launchDungeonProjectile(player *onlinePlayer, item protocol.ItemKind, weapon protocol.WeaponStats,
	from, direction combatPoint, now time.Time,
) {
	h.launchCombatProjectile(player.room, player.id, dungeonProjectile{
		item: item, from: from, direction: direction, started: now,
		speed: float64(weapon.ProjectileSpeed), reach: float64(weapon.Range), damage: weapon.Damage,
	})
}

// Use a single ray for visibility, the telegraph, and the actual projectile.
func (r *onlineRoom) enemyShotOrigin(position, target combatPoint) (combatPoint, bool) {
	grip := combatPoint{x: position.x, y: position.y + protocol.ArcherGripY}
	for _, origin := range [...]combatPoint{grip, position} {
		dx, dy := target.x-origin.x, target.y-origin.y
		distance := math.Hypot(dx, dy)
		if distance >= 0.01 && r.dungeonPositionWalkable(float32(origin.x), float32(origin.y)) &&
			r.dungeonLineClear(origin, dx, dy, distance) {
			return origin, true
		}
	}
	return combatPoint{}, false
}

func (h *onlineHub) launchRangedEnemyProjectiles(room *onlineRoom, kind string, from, target combatPoint, now time.Time) {
	weapon, found := protocol.EnemyRangedWeapon(kind)
	dx, dy := target.x-from.x, target.y-from.y
	distance := math.Hypot(dx, dy)
	if !found || distance < 0.01 {
		return
	}
	damage := room.dungeon.EnemyPower(weapon.Damage)
	direct := combatPoint{dx / distance, dy / distance}
	for pellet := 0; pellet < weapon.Pellets; pellet++ {
		direction := direct
		if weapon.Pellets > 1 {
			spread := weapon.Spread * (2*float64(pellet)/float64(weapon.Pellets-1) - 1)
			sine, cosine := math.Sincos(spread)
			direction = combatPoint{x: direct.x*cosine - direct.y*sine, y: direct.x*sine + direct.y*cosine}
		}
		// Side pellets can be blocked even when the center ray is clear.
		muzzleClearance := min(3, distance)
		if reach, _ := traceDungeonRay(room.dungeonWalkable, from, direction, muzzleClearance); reach < muzzleClearance {
			continue
		}
		h.launchCombatProjectile(room, "", dungeonProjectile{
			item: weapon.Item, from: from, direction: direction, started: now,
			speed: float64(weapon.ProjectileSpeed), reach: float64(weapon.Range), damage: damage, hostile: true,
		})
	}
}

func (h *onlineHub) launchCombatProjectile(room *onlineRoom, shooterID string, projectile dungeonProjectile) {
	room.projectileSequence++
	projectile.id = room.projectileSequence
	maxRange := projectile.reach
	reach := dungeonWallDistance(room.dungeon, projectile.from, projectile.direction, maxRange)
	projectile.reach, projectile.blockedByWall = reach, reach < maxRange
	end := projectile.pointAt(reach)
	h.broadcastRoom(room, protocol.Message{
		Action: protocol.ActionDungeonProjectile, ID: shooterID, Room: room.id, World: room.world,
		ServerTime: projectile.started.UnixMilli(),
		Projectile: &protocol.DungeonProjectile{
			ID: projectile.id, Item: projectile.item, Hostile: projectile.hostile,
			FromX: float32(projectile.from.x), FromY: float32(projectile.from.y),
			ToX: float32(end.x), ToY: float32(end.y),
			FlightMillis: max(1, int64(math.Ceil(reach/projectile.speed*1000))),
		},
	}, nil)
	if reach <= 0 {
		h.broadcastDungeonImpact(room, projectile, projectileContact{enemy: -1}, projectile.started)
		return
	}

	room.combat.projectiles = append(room.combat.projectiles, projectile)
	h.scheduleDungeonProjectiles(room)
}

func (r *onlineRoom) nearestProjectileEnemy(p dungeonProjectile) (int, float64) {
	hit, nearest := -1, p.reach
	for index, enemy := range r.dungeon.Enemies {
		if r.combat.enemyHP[index] == 0 {
			continue
		}
		target := r.enemyPosition(index)
		distance := projectileEnemyDistance(p, enemy.Kind, target)
		if distance < nearest {
			hit, nearest = index, distance
		}
	}
	return hit, nearest
}

type projectileContact struct {
	enemy, crate int
	player       *onlinePlayer
	blocked      bool
	distance     float64
}

func (r *onlineRoom) nearestProjectilePlayer(p dungeonProjectile) (*onlinePlayer, float64) {
	var hit *onlinePlayer
	nearest := p.reach
	for _, player := range r.members {
		if player.session == nil || player.session.stopped || player.position.ID == "" || player.combat.vitals.HP == 0 {
			continue
		}
		x, y := float64(player.position.X), float64(player.position.Y)
		// Follow the visible body around the player's position in every facing.
		distance := projectileBoxDistance(p, combatRect{x - 10, y - 14, x + 10, y + 14}, p.reach)
		if distance < nearest || (distance == nearest && hit != nil && player.id < hit.id) {
			hit, nearest = player, distance
		}
	}
	return hit, nearest
}

func (r *onlineRoom) findProjectileContact(p dungeonProjectile, traveled float64) projectileContact {
	// Only check the segment traveled this tick, using the current positions.
	segment := dungeonProjectile{
		from: p.pointAt(p.traveled), direction: p.direction, reach: traveled - p.traveled,
	}
	obstacleAt, tile := traceDungeonRay(r.dungeonWalkable, segment.from, segment.direction, segment.reach)
	contact := projectileContact{enemy: -1, crate: -1}
	if obstacleAt < segment.reach {
		contact.blocked = true
		contact.crate = r.crateAt(tile)
		segment.reach = obstacleAt
	}
	if p.hostile {
		contact.player, contact.distance = r.nearestProjectilePlayer(segment)
	} else {
		contact.enemy, contact.distance = r.nearestProjectileEnemy(segment)
	}
	if contact.player != nil || contact.enemy >= 0 {
		contact.crate = -1
	}
	contact.distance += p.traveled
	return contact
}

func (h *onlineHub) scheduleDungeonProjectiles(room *onlineRoom) {
	combat := room.combat
	if combat == nil || combat.projectileTimer != nil || len(combat.projectiles) == 0 || !room.dungeonPausedAt.IsZero() {
		return
	}
	var timer *time.Timer
	timer = time.AfterFunc(dungeonProjectileInterval, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if room.combat != combat || combat.projectileTimer != timer {
			return
		}
		combat.projectileTimer = nil
		h.advanceDungeonProjectiles(room, room.dungeonTime(time.Now()))
		h.scheduleDungeonProjectiles(room)
	})
	combat.projectileTimer = timer
}

func (h *onlineHub) advanceDungeonProjectiles(room *onlineRoom, now time.Time) {
	combat := room.combat
	remaining := combat.projectiles[:0]
	combatChanged := false
	var damagedPlayers map[*onlinePlayer]struct{}
	for _, projectile := range combat.projectiles {
		traveled := min(projectile.reach, projectile.speed*now.Sub(projectile.started).Seconds())
		if traveled <= projectile.traveled {
			remaining = append(remaining, projectile)
			continue
		}
		contact := room.findProjectileContact(projectile, traveled)
		switch {
		case contact.player != nil:
			contact.player.combat.damage(projectile.damage, now)
			h.broadcastDungeonImpact(room, projectile, contact, now)
			if damagedPlayers == nil {
				damagedPlayers = make(map[*onlinePlayer]struct{})
			}
			damagedPlayers[contact.player] = struct{}{}
			h.stopDefeatedDungeonPlayer(contact.player, now)
		case contact.enemy >= 0:
			combatChanged = room.damageEnemy(contact.enemy, projectile.damage) || combatChanged
			h.broadcastDungeonImpact(room, projectile, contact, now)
		case contact.crate >= 0:
			h.broadcastDungeonImpact(room, projectile, contact, now)
			if !projectile.hostile && room.damageCrate(contact.crate, projectile.damage) {
				combatChanged = true
			}
		case contact.blocked:
			h.broadcastDungeonImpact(room, projectile, contact, now)
		case traveled < projectile.reach:
			projectile.traveled = traveled
			remaining = append(remaining, projectile)
		case projectile.blockedByWall:
			h.broadcastDungeonImpact(room, projectile, contact, now)
		}
	}
	clear(combat.projectiles[len(remaining):])
	combat.projectiles = remaining
	doorsChanged := (combatChanged || len(damagedPlayers) > 0) && room.refreshDungeonDoors()
	if combatChanged || doorsChanged {
		h.broadcastDungeonCombat(room, now)
	} else if len(damagedPlayers) > 0 {
		shared := combat.snapshot()
		for player := range damagedPlayers {
			player.sendCombat(shared, now)
		}
	}
}

func (h *onlineHub) broadcastDungeonImpact(room *onlineRoom, p dungeonProjectile, contact projectileContact, now time.Time) {
	point := p.pointAt(contact.distance)
	h.broadcastRoom(room, protocol.Message{
		Action: protocol.ActionDungeonImpact, Room: room.id, World: room.world, ServerTime: now.UnixMilli(),
		Impact: &protocol.DungeonImpact{
			ID: p.id, Item: p.item, X: float32(point.x), Y: float32(point.y), Hostile: p.hostile,
			Enemy: contact.enemy >= 0, Player: contact.player != nil,
		},
	}, nil)
}
