package server

import (
	"math"
	"slices"
	"time"

	"game/internal/protocol"
)

const (
	enemySightRange    = 16 * protocol.TileSize
	enemyRouteMaxSteps = 40
	enemyPatrolSpeed   = 31
)

type dungeonEnemy struct {
	position    combatPoint
	spawn       protocol.Tile
	home        int
	lastSeen    combatPoint
	hasLastSeen bool
	chestOpener string
	moving      bool
	patrol      enemyPatrol
	path        [protocol.MaxEnemyPath]protocol.Tile
	pathLen     int
	aim         dungeonRangedAim
	melee       dungeonEnemyMelee
	nextShot    time.Time
}

type dungeonRangedAim struct {
	target dungeonEnemyTarget
	from   combatPoint
	fireAt time.Time
}

type enemyPatrol struct {
	tile    protocol.Tile
	wait    time.Duration
	cursor  int
	walking bool
}

type dungeonEnemyTarget struct {
	id       string
	position combatPoint
}

type enemyRouteKey struct {
	home int
	goal protocol.Tile
}

func newDungeonEnemy(floor *protocol.DungeonFloor, spawn protocol.Tile, index int) dungeonEnemy {
	enemy := dungeonEnemy{
		position: combatTileCenter(spawn), spawn: spawn, home: -1,
		patrol: enemyPatrol{cursor: 5 * index, wait: time.Duration(6+index%14) * dungeonCombatInterval},
	}
	for i, room := range floor.Rooms {
		if room.Contains(spawn) {
			enemy.home = i
			break
		}
	}
	return enemy
}

func (r *onlineRoom) enemyPosition(index int) combatPoint {
	if index < len(r.combat.enemies) {
		return r.combat.enemies[index].position
	}
	return combatTileCenter(r.dungeon.Enemies[index].Tile)
}

func (r *onlineRoom) advanceDungeonEnemies(elapsed time.Duration) bool {
	if len(r.combat.enemies) == 0 {
		return false
	}
	targets := r.dungeonEnemyTargets()
	// Enemies investigating the same tile can reuse its distance field for this step.
	routes := make(map[enemyRouteKey][]uint8)
	changed := false
	for i := range r.combat.enemies {
		enemy := &r.combat.enemies[i]
		wasMoving, previousPath, previousPathLen := enemy.moving, enemy.path, enemy.pathLen
		enemy.moving = false
		enemy.pathLen = 0
		if r.combat.enemyHP[i] > 0 && enemy.melee.startedAt.IsZero() {
			enemy.moving = r.moveDungeonEnemy(enemy, r.dungeon.Enemies[i].Kind, targets, routes, elapsed)
		}
		changed = changed || enemy.moving || wasMoving != enemy.moving ||
			!slices.Equal(previousPath[:previousPathLen], enemy.path[:enemy.pathLen])
	}
	return changed
}

func (r *onlineRoom) moveDungeonEnemy(enemy *dungeonEnemy, kind string, targets []dungeonEnemyTarget,
	routes map[enemyRouteKey][]uint8, elapsed time.Duration,
) bool {
	var healerThreats []combatPoint
	var player dungeonEnemyTarget
	var visible bool
	if kind == protocol.EnemyHealer {
		healerThreats = r.healerThreatsInRoom(enemy.home, targets)
		visible = len(healerThreats) > 0
	} else {
		player, visible = r.nearestVisibleEnemyTarget(enemy.position, targets, enemySightRange, enemy.home)
	}
	speed, contactDistance := 56.0, 20.0
	if kind == protocol.EnemyMimic {
		speed, contactDistance = 99, 18
		for i, target := range targets {
			if target.id == enemy.chestOpener {
				if opener, seen := r.nearestVisibleEnemyTarget(enemy.position, targets[i:i+1], enemySightRange, enemy.home); seen {
					player, visible = opener, true
				}
				break
			}
		}
	} else if kind == protocol.EnemySkeleton {
		speed, contactDistance = 66, 26
	} else if ranged, found := protocol.EnemyRangedWeapon(kind); found {
		speed, contactDistance = 60, float64(ranged.Range)-protocol.TileSize/2
	} else if protocol.IsDungeonMage(kind) {
		speed, contactDistance = 52, protocol.DungeonMageRange-protocol.TileSize/2
	}
	stopDistance := 0.0
	investigating := !visible && enemy.hasLastSeen
	destination := enemy.lastSeen
	if visible {
		enemy.lastSeen, enemy.hasLastSeen = player.position, true
		enemy.patrol.walking = false
		if !enemy.aim.fireAt.IsZero() {
			return false
		}
		destination = player.position
		stopDistance = contactDistance
		if kind == protocol.EnemyHealer {
			destination = r.dungeonHealerDestination(enemy, healerThreats)
			enemy.lastSeen = destination
			stopDistance = 0
		} else if _, ranged := protocol.EnemyRangedWeapon(kind); ranged {
			if _, clear := r.enemyShotOrigin(enemy.position, player.position); !clear {
				stopDistance = 0
			}
		}
	} else if !investigating {
		if enemy.home < 0 || len(targets) == 0 || !r.choosePatrolTile(enemy, elapsed) {
			return false
		}
		destination = combatTileCenter(enemy.patrol.tile)
		speed = enemyPatrolSpeed
	}
	goal, found := r.enemyGoal(enemy.home, destination)
	if !found {
		enemy.finishInvestigation(visible)
		return false
	}

	waypoint, found := r.enemyWaypoint(enemy, goal, routes)
	if !found {
		enemy.finishInvestigation(visible)
		return false
	}
	dx, dy := waypoint.x-enemy.position.x, waypoint.y-enemy.position.y
	distance := math.Hypot(dx, dy)
	if stopDistance > 0 {
		stopDistance = max(0, stopDistance-(math.Hypot(destination.x-enemy.position.x, destination.y-enemy.position.y)-distance))
	}
	depth := min(max(1, r.dungeon.Level)-1, 10)
	speed *= 1 + 0.03*float64(depth)
	travel := min(speed*elapsed.Seconds(), distance-stopDistance)
	if travel <= 0 {
		enemy.pathLen = 0
		if !visible && enemy.position == goal {
			enemy.finishInvestigation(false)
		}
		return false
	}
	next := waypoint
	if travel < distance {
		ratio := travel / distance
		next = combatPoint{enemy.position.x + dx*ratio, enemy.position.y + dy*ratio}
	}
	if !r.enemyAllowsTile(enemy.home, enemyTile(next)) {
		return false
	}
	enemy.position = next
	if !visible && next == goal {
		enemy.finishInvestigation(false)
	}
	return true
}

func (enemy *dungeonEnemy) finishInvestigation(visible bool) {
	if !visible {
		enemy.hasLastSeen = false
		enemy.patrol.walking = false
		enemy.patrol.wait = 550 * time.Millisecond
	}
}

var enemyPatrolOffsets = [...]protocol.Tile{
	{Column: 4}, {Column: 3, Row: 3}, {Row: 4}, {Column: -3, Row: 3},
	{Column: -4}, {Column: -3, Row: -3}, {Row: -4}, {Column: 3, Row: -3},
	{Column: 2}, {Row: 2}, {Column: -2}, {Row: -2},
}

func (r *onlineRoom) choosePatrolTile(enemy *dungeonEnemy, elapsed time.Duration) bool {
	if enemy.patrol.walking {
		return true
	}
	if enemy.patrol.wait > 0 {
		enemy.patrol.wait -= elapsed
		return false
	}
	for range enemyPatrolOffsets {
		offset := enemyPatrolOffsets[enemy.patrol.cursor%len(enemyPatrolOffsets)]
		enemy.patrol.cursor++
		target := protocol.Tile{Column: enemy.spawn.Column + offset.Column, Row: enemy.spawn.Row + offset.Row}
		if target != enemyTile(enemy.position) && r.enemyAllowsTile(enemy.home, target) {
			enemy.patrol.tile, enemy.patrol.walking = target, true
			return true
		}
	}
	enemy.patrol.wait = time.Second
	return false
}

func (r *onlineRoom) dungeonEnemyTargets() []dungeonEnemyTarget {
	var targets []dungeonEnemyTarget
	for _, player := range r.members {
		if target, active := activeDungeonEnemyTarget(player); active {
			targets = append(targets, target)
		}
	}
	return targets
}

func activeDungeonEnemyTarget(player *onlinePlayer) (dungeonEnemyTarget, bool) {
	if player == nil || player.session == nil || player.session.stopped || player.combat.vitals.HP == 0 || player.position.ID == "" {
		return dungeonEnemyTarget{}, false
	}
	return dungeonEnemyTarget{
		id:       player.id,
		position: combatPoint{float64(player.position.X), float64(player.position.Y)},
	}, true
}

func (r *onlineRoom) nearestVisibleEnemyTarget(from combatPoint, targets []dungeonEnemyTarget, sightRange float64, home int) (dungeonEnemyTarget, bool) {
	var nearest dungeonEnemyTarget
	closest := sightRange * sightRange
	for _, target := range targets {
		if !r.dungeonTargetInRoom(home, target.position) {
			continue
		}
		dx, dy := target.position.x-from.x, target.position.y-from.y
		distanceSquared := dx*dx + dy*dy
		if distanceSquared > closest || (distanceSquared == closest && nearest.id != "" && target.id >= nearest.id) {
			continue
		}
		if r.dungeonLineClear(from, dx, dy, math.Sqrt(distanceSquared)) {
			nearest, closest = target, distanceSquared
		}
	}
	return nearest, nearest.id != ""
}

func (h *onlineHub) advanceDungeonRangedEnemies(room *onlineRoom, now time.Time) bool {
	var targets []dungeonEnemyTarget
	foundTargets := false
	changed := false
	for index := range room.combat.enemies {
		kind := room.dungeon.Enemies[index].Kind
		spec, ranged := protocol.EnemyRangedWeapon(kind)
		if !ranged {
			continue
		}
		enemy := &room.combat.enemies[index]
		if !enemy.aim.fireAt.IsZero() {
			if h.advanceRangedAim(room, enemy, kind, spec, room.combat.enemyHP[index], now) {
				changed = true
			}
			continue
		}
		if room.combat.enemyHP[index] == 0 || enemy.moving || now.Before(enemy.nextShot) {
			continue
		}
		if !foundTargets {
			targets = room.dungeonEnemyTargets()
			foundTargets = true
		}
		target, visible := room.nearestVisibleEnemyTarget(enemy.position, targets, float64(spec.Range), enemy.home)
		if visible {
			if origin, clear := room.rangedShotOrigin(enemy.position, target.position, spec); clear {
				enemy.aim = dungeonRangedAim{target: target, from: origin, fireAt: now.Add(spec.Windup)}
				changed = true
			}
		}
	}
	return changed
}

func (h *onlineHub) advanceRangedAim(room *onlineRoom, enemy *dungeonEnemy, kind string,
	spec protocol.EnemyRangedStats, hp int, now time.Time,
) bool {
	before := enemy.aim
	current, active := activeDungeonEnemyTarget(room.members[before.target.id])
	if hp == 0 || !active || !room.dungeonTargetInRoom(enemy.home, current.position) {
		enemy.aim = dungeonRangedAim{}
		return true
	}
	if _, clear := room.rangedShotOrigin(enemy.position, current.position, spec); !clear {
		enemy.aim = dungeonRangedAim{}
		return true
	}
	// The sniper follows the target during charge and gives one last moment to dodge.
	if kind == protocol.EnemySniper && before.fireAt.Sub(now) > 250*time.Millisecond {
		enemy.aim.target = current
	}
	origin, clear := room.rangedShotOrigin(enemy.position, enemy.aim.target.position, spec)
	if !clear {
		enemy.aim = dungeonRangedAim{}
		return true
	}
	enemy.aim.from = origin
	if now.Before(before.fireAt) {
		return before != enemy.aim
	}
	target := enemy.aim.target.position
	enemy.aim = dungeonRangedAim{}
	enemy.nextShot = now.Add(spec.Cooldown)
	h.launchRangedEnemyProjectiles(room, kind, origin, target, now)
	return true
}

func (r *onlineRoom) rangedShotOrigin(from, target combatPoint, spec protocol.EnemyRangedStats) (combatPoint, bool) {
	origin, clear := r.enemyShotOrigin(from, target)
	return origin, clear && math.Hypot(target.x-origin.x, target.y-origin.y) <= float64(spec.Range)
}

func enemyTile(position combatPoint) protocol.Tile {
	return protocol.Tile{Column: int(float32(position.x) / protocol.TileSize), Row: int(float32(position.y) / protocol.TileSize)}
}

var enemyRouteDirections = [...]protocol.Tile{{Column: 1}, {Column: -1}, {Row: 1}, {Row: -1}}

func enemyRoomInterior(room protocol.DungeonRoom) protocol.DungeonRoom {
	if room.Width > 2 {
		room.Column++
		room.Width -= 2
	}
	if room.Height > 2 {
		room.Row++
		room.Height -= 2
	}
	return room
}

func (r *onlineRoom) dungeonTargetInRoom(home int, position combatPoint) bool {
	return home < 0 || enemyRoomInterior(r.dungeon.Rooms[home]).Contains(enemyTile(position))
}

func (r *onlineRoom) enemyAllowsTile(home int, tile protocol.Tile) bool {
	return (home < 0 || enemyRoomInterior(r.dungeon.Rooms[home]).Contains(tile)) &&
		r.dungeonWalkable(tile) && r.dungeonObstacleAt(tile) != protocol.ObstacleWater
}

func (r *onlineRoom) enemyGoal(home int, target combatPoint) (combatPoint, bool) {
	tile := enemyTile(target)
	if r.enemyAllowsTile(home, tile) {
		return target, true
	}
	if home < 0 {
		return combatPoint{}, false
	}
	interior := enemyRoomInterior(r.dungeon.Rooms[home])
	column := max(interior.Column, min(tile.Column, interior.Column+interior.Width-1))
	row := max(interior.Row, min(tile.Row, interior.Row+interior.Height-1))
	closest := math.Inf(1)
	var goal combatPoint
	for y := row - 2; y <= row+2; y++ {
		for x := column - 2; x <= column+2; x++ {
			candidate := protocol.Tile{Column: x, Row: y}
			if !r.enemyAllowsTile(home, candidate) {
				continue
			}
			center := combatTileCenter(candidate)
			distance := math.Hypot(target.x-center.x, target.y-center.y)
			if distance < closest {
				closest, goal = distance, center
			}
		}
	}
	return goal, !math.IsInf(closest, 1)
}

func (r *onlineRoom) enemyWaypoint(enemy *dungeonEnemy, destination combatPoint, routes map[enemyRouteKey][]uint8) (combatPoint, bool) {
	start, goal := enemyTile(enemy.position), enemyTile(destination)
	if !r.enemyAllowsTile(enemy.home, start) || !r.enemyAllowsTile(enemy.home, goal) {
		return combatPoint{}, false
	}
	dx, dy := destination.x-enemy.position.x, destination.y-enemy.position.y
	distance := math.Hypot(dx, dy)
	if distance == 0 {
		return destination, true
	}
	traced, _ := traceDungeonRay(func(tile protocol.Tile) bool { return r.enemyAllowsTile(enemy.home, tile) },
		enemy.position, combatPoint{dx / distance, dy / distance}, distance)
	if traced == distance {
		enemy.path[0], enemy.pathLen = goal, 1
		return destination, true
	}
	key := enemyRouteKey{home: enemy.home, goal: goal}
	distances, found := routes[key]
	if !found {
		distances = r.enemyRouteDistances(enemy.home, goal)
		routes[key] = distances
	}
	current := start
	for enemy.pathLen < len(enemy.path) && current != goal {
		next, ok := r.enemyNextRouteTile(current, distances, enemy.home)
		if !ok {
			break
		}
		enemy.path[enemy.pathLen] = next
		enemy.pathLen++
		current = next
	}
	if enemy.pathLen == 0 {
		return combatPoint{}, false
	}
	return combatTileCenter(enemy.path[0]), true
}

func (r *onlineRoom) enemyNextRouteTile(start protocol.Tile, distances []uint8, home int) (protocol.Tile, bool) {
	current := distances[start.Row*r.dungeon.Width+start.Column]
	if current == 0 {
		return protocol.Tile{}, false
	}
	for _, direction := range enemyRouteDirections {
		tile := protocol.Tile{Column: start.Column + direction.Column, Row: start.Row + direction.Row}
		if !r.enemyAllowsTile(home, tile) {
			continue
		}
		if distance := distances[tile.Row*r.dungeon.Width+tile.Column]; distance != 0 && distance < current {
			return tile, true
		}
	}
	return protocol.Tile{}, false
}

func (r *onlineRoom) enemyRouteDistances(home int, goal protocol.Tile) []uint8 {
	width := r.dungeon.Width
	distances := make([]uint8, len(r.dungeon.Tiles))
	distances[goal.Row*width+goal.Column] = 1
	queue := []protocol.Tile{goal}
	for cursor := 0; cursor < len(queue); cursor++ {
		tile := queue[cursor]
		distance := distances[tile.Row*width+tile.Column]
		if distance > enemyRouteMaxSteps {
			break
		}
		for _, direction := range enemyRouteDirections {
			next := protocol.Tile{Column: tile.Column + direction.Column, Row: tile.Row + direction.Row}
			if !r.enemyAllowsTile(home, next) {
				continue
			}
			index := next.Row*width + next.Column
			if distances[index] == 0 {
				distances[index] = distance + 1
				queue = append(queue, next)
			}
		}
	}
	return distances
}
