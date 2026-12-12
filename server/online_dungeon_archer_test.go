package server

import (
	"math"
	"strings"
	"testing"
	"time"

	"game/internal/protocol"
)

func TestDungeonEnemySpotsVisiblePlayerAtSixteenTiles(t *testing.T) {
	room, player := dungeonRangedAITestRoom(protocol.EnemySkeleton, nil)
	enemy := &room.combat.enemies[0]
	start := enemy.position
	setAITestPlayerTile(player, protocol.Tile{Column: 20, Row: 3})
	if room.advanceDungeonEnemies(dungeonCombatInterval) || enemy.position != start {
		t.Fatal("the enemy detected a player beyond its sight range")
	}

	visible := protocol.Tile{Column: 19, Row: 3}
	setAITestPlayerTile(player, visible)
	if !room.advanceDungeonEnemies(dungeonCombatInterval) || enemy.position.x <= start.x ||
		enemy.lastSeen != combatTileCenter(visible) {
		t.Fatalf("the enemy did not detect the visible player sixteen tiles away: %+v", enemy)
	}
}

func TestDungeonArcherHoldsPositionAndLocksAimThroughWindup(t *testing.T) {
	room, player := dungeonRangedAITestRoom(protocol.EnemyArcher, nil)
	room.dungeon.Level = 3
	hub := &onlineHub{}
	hub.mu.Lock()
	defer hub.mu.Unlock()
	defer room.setDungeonCombat(nil)

	now := time.Now()
	enemy := &room.combat.enemies[0]
	start := enemy.position
	seen := protocol.Tile{Column: 13, Row: 3}
	setAITestPlayerTile(player, seen)
	aim := combatTileCenter(seen)
	if room.advanceDungeonEnemies(dungeonCombatInterval) || enemy.position != start {
		t.Fatal("an archer should stop at a shooting distance")
	}
	if !hub.advanceDungeonRangedEnemies(room, now) || len(player.session.outgoing) != 0 {
		t.Fatal("the archer should start winding up and wait before shooting")
	}
	want := protocol.DungeonEnemyState{
		X: float32(start.x), Y: float32(start.y), Aiming: true,
		AimX: float32(aim.x), AimY: float32(aim.y), AimUntil: now.Add(protocol.ArcherWindup).UnixMilli(),
		AimFromX: float32(start.x), AimFromY: float32(start.y + protocol.ArcherGripY),
	}
	if snapshot := room.combat.snapshot(); snapshot.EnemyPositions[0] != want {
		t.Fatalf("expected aim telegraph %+v, got %+v", want, snapshot.EnemyPositions[0])
	}

	setAITestPlayerTile(player, protocol.Tile{Column: 13, Row: 4})
	if room.advanceDungeonEnemies(dungeonCombatInterval) || enemy.position != start {
		t.Fatal("the archer moved while winding up")
	}
	if hub.advanceDungeonRangedEnemies(room, now.Add(protocol.ArcherWindup-time.Millisecond)) || len(player.session.outgoing) != 0 {
		t.Fatal("the archer released before the windup finished")
	}
	firedAt := now.Add(protocol.ArcherWindup)
	if !hub.advanceDungeonRangedEnemies(room, firedAt) {
		t.Fatal("the archer did not release its shot")
	}
	shot := readProjectileMessage(t, player)
	if shot.Action != protocol.ActionDungeonProjectile || !shot.Projectile.Valid(room.dungeon) || !shot.Projectile.Hostile {
		t.Fatalf("the archer did not launch a valid hostile arrow: %+v", shot)
	}
	if damage := room.combat.projectiles[0].damage; damage != 12 {
		t.Fatalf("arrow deals %d damage on floor 3, want 12", damage)
	}
	flight := shot.Projectile
	dirX, dirY := float64(flight.ToX-flight.FromX), float64(flight.ToY-flight.FromY)
	aimX, aimY := aim.x-float64(flight.FromX), aim.y-float64(flight.FromY)
	if math.Abs(aimX*dirY-aimY*dirX)/math.Hypot(dirX, dirY) > 0.01 {
		t.Fatalf("the flight missed the position locked in at the start of aim: %+v", flight)
	}
	if state := room.combat.snapshot().EnemyPositions[0]; state.Aiming || state.AimUntil != 0 {
		t.Fatalf("the archer's aim was still visible after firing: %+v", state)
	}
	spec, _ := protocol.EnemyRangedWeapon(protocol.EnemyArcher)
	if hub.advanceDungeonRangedEnemies(room, firedAt.Add(spec.Cooldown-time.Millisecond)) {
		t.Fatal("the archer started aiming during its cooldown")
	}
	if !hub.advanceDungeonRangedEnemies(room, firedAt.Add(spec.Cooldown)) {
		t.Fatal("the archer did not start aiming after its cooldown")
	}
}

func TestDungeonArcherCancelsItsWindupWhenPlayerTakesCover(t *testing.T) {
	crate := protocol.Tile{Column: 8, Row: 2}
	room, player := dungeonRangedAITestRoom(protocol.EnemyArcher, []protocol.Tile{crate})
	hub := &onlineHub{}
	now := time.Now()
	setAITestPlayerTile(player, protocol.Tile{Column: 10, Row: 3})
	if !hub.advanceDungeonRangedEnemies(room, now) {
		t.Fatal("the archer failed to start winding up")
	}
	setAITestPlayerTile(player, protocol.Tile{Column: 10, Row: 1})
	if !hub.advanceDungeonRangedEnemies(room, now.Add(protocol.ArcherWindup)) ||
		room.combat.snapshot().EnemyPositions[0].Aiming || len(room.combat.projectiles) != 0 || len(player.session.outgoing) != 0 {
		t.Fatal("the archer fired at a player who took cover")
	}
}

func TestDungeonArcherUsesUnobstructedOriginAtWallCorner(t *testing.T) {
	room, player := dungeonRangedAITestRoom(protocol.EnemyArcher, nil)
	hub := &onlineHub{}
	hub.mu.Lock()
	defer hub.mu.Unlock()
	defer room.setDungeonCombat(nil)

	floor := room.dungeon
	wall := 2*floor.Width + 4
	floor.Tiles = floor.Tiles[:wall] + "#" + floor.Tiles[wall+1:]
	archer := &room.combat.enemies[0]
	archer.position = combatPoint{x: 63.5, y: 50}
	setAITestPlayerTile(player, protocol.Tile{Column: 8, Row: 3})

	now := time.Now()
	if !hub.advanceDungeonRangedEnemies(room, now) || archer.aim.from != archer.position {
		t.Fatal("the archer did not move its shot origin clear of the wall corner")
	}
	if !hub.advanceDungeonRangedEnemies(room, now.Add(protocol.ArcherWindup)) {
		t.Fatal("the archer did not release its shot")
	}
	shot := readProjectileMessage(t, player).Projectile
	if !shot.Valid(floor) || shot.FromY != float32(archer.position.y) || shot.FlightMillis <= 200 {
		t.Fatalf("the arrow was launched into the adjacent wall: %+v", shot)
	}
}

func TestDungeonSniperTracksUntilLockAndFiresAtTheChargedPoint(t *testing.T) {
	room, player := dungeonRangedAITestRoom(protocol.EnemySniper, nil)
	hub := &onlineHub{}
	hub.mu.Lock()
	defer hub.mu.Unlock()
	defer room.setDungeonCombat(nil)

	now := time.Now()
	spec, _ := protocol.EnemyRangedWeapon(protocol.EnemySniper)
	setAITestPlayerTile(player, protocol.Tile{Column: 13, Row: 3})
	if !hub.advanceDungeonRangedEnemies(room, now) {
		t.Fatal("sniper did not begin its charge")
	}
	enemy := &room.combat.enemies[0]
	if enemy.aim.fireAt != now.Add(spec.Windup) {
		t.Fatal("sniper did not announce the firing deadline")
	}

	lockedTile := protocol.Tile{Column: 13, Row: 4}
	setAITestPlayerTile(player, lockedTile)
	locked := combatTileCenter(lockedTile)
	if !hub.advanceDungeonRangedEnemies(room, now.Add(500*time.Millisecond)) || enemy.aim.target.position != locked {
		t.Fatal("the laser did not follow the player during charging")
	}
	setAITestPlayerTile(player, protocol.Tile{Column: 13, Row: 5})
	if hub.advanceDungeonRangedEnemies(room, now.Add(spec.Windup-100*time.Millisecond)) ||
		enemy.aim.target.position != locked || len(player.session.outgoing) != 0 {
		t.Fatal("the sniper moved its aim after locking or fired early")
	}
	if !hub.advanceDungeonRangedEnemies(room, now.Add(spec.Windup)) {
		t.Fatal("the sniper did not fire after charging")
	}
	shot := readProjectileMessage(t, player).Projectile
	if !shot.Valid(room.dungeon) || shot.Item != protocol.ItemRifle || !shot.Hostile {
		t.Fatalf("invalid sniper projectile: %+v", shot)
	}
	dx, dy := float64(shot.ToX-shot.FromX), float64(shot.ToY-shot.FromY)
	aimX, aimY := locked.x-float64(shot.FromX), locked.y-float64(shot.FromY)
	if math.Abs(aimX*dy-aimY*dx)/math.Hypot(dx, dy) > 0.01 {
		t.Fatal("the sniper bullet departed from its laser")
	}
}

func TestOnlineDungeonRangedEnemiesSynchronizeAimFlightAndHit(t *testing.T) {
	for _, test := range []struct {
		kind         string
		targetColumn int
	}{
		{protocol.EnemyArcher, 13},
		{protocol.EnemyGunner, 8},
	} {
		t.Run(test.kind, func(t *testing.T) {
			testOnlineDungeonRangedEnemy(t, test.kind, test.targetColumn)
		})
	}
}

func testOnlineDungeonRangedEnemy(t *testing.T, kind string, targetColumn int) {
	t.Helper()
	address, hub := onlineTestServer(t, reconnectGrace)
	host, identity := onlineConnect(t, address, "Ada", "")
	guest, peer := onlineConnect(t, address, "Jan", "")
	lobby := onlineJoinRoom(t, host, identity.ID, guest, peer.ID)

	testRoom, _ := dungeonRangedAITestRoom(kind, nil)
	testRoom.dungeon.Rooms = []protocol.DungeonRoom{{Column: 1, Row: 1, Width: 16, Height: 6}}
	hub.mu.Lock()
	hub.switchRoomWorld(hub.players[identity.ID].room, protocol.DungeonWorld(1), testRoom.dungeon)
	hub.mu.Unlock()
	first := readDungeonFloor(t, host, 1)
	readDungeonFloor(t, guest, 1)

	target := combatTileCenter(protocol.Tile{Column: targetColumn, Row: 3})
	sendOnline(t, host, onlinePosition(lobby.Room, first.World, float32(target.x), float32(target.y), false))
	aiming := func(message protocol.Message) bool {
		return message.Action == protocol.ActionDungeonCombat && message.Combat != nil &&
			len(message.Combat.EnemyPositions) == 1 && message.Combat.EnemyPositions[0].Aiming
	}
	hostAim := readOnlineUntil(t, host, aiming)
	guestAim := readOnlineUntil(t, guest, aiming)
	aim := hostAim.Combat.EnemyPositions[0]
	if aim != guestAim.Combat.EnemyPositions[0] || aim.AimX != float32(target.x) || aim.AimY != float32(target.y) {
		t.Fatal("the players did not see the same windup")
	}

	hostShot := readOnlineAction(t, host, protocol.ActionDungeonProjectile)
	guestShot := readOnlineAction(t, guest, protocol.ActionDungeonProjectile)
	weapon, _ := protocol.EnemyRangedWeapon(kind)
	if !hostShot.Projectile.Valid(testRoom.dungeon) || !guestShot.Projectile.Valid(testRoom.dungeon) ||
		*hostShot.Projectile != *guestShot.Projectile || !hostShot.Projectile.Hostile ||
		hostShot.Projectile.Item != weapon.Item || hostShot.ServerTime < aim.AimUntil || hostShot.ServerTime != guestShot.ServerTime {
		t.Fatal("the players did not see the same projectile after the windup")
	}
	if kind == protocol.EnemyGunner && hostShot.Projectile.FlightMillis < 1000 {
		t.Fatalf("expected a slow pistol projectile, flight took %d ms", hostShot.Projectile.FlightMillis)
	}

	hostImpact := readOnlineAction(t, host, protocol.ActionDungeonImpact)
	guestImpact := readOnlineAction(t, guest, protocol.ActionDungeonImpact)
	if !hostImpact.Impact.Valid(testRoom.dungeon) || !guestImpact.Impact.Valid(testRoom.dungeon) ||
		*hostImpact.Impact != *guestImpact.Impact || !hostImpact.Impact.Player || hostImpact.Impact.ID != hostShot.Projectile.ID ||
		hostImpact.ServerTime <= hostShot.ServerTime {
		t.Fatal("the players did not see the same projectile hit after travel")
	}
	if kind == protocol.EnemyGunner && hostImpact.ServerTime-hostShot.ServerTime < 550 {
		t.Fatal("the pistol bullet did not take long enough to reach the player five tiles away")
	}
	damage := readOnlineAction(t, host, protocol.ActionDungeonCombat).Combat.Vitals
	if damage.Armor != protocol.MaxArmor-weapon.Damage || damage.HP != protocol.MaxHP {
		t.Fatalf("the hostile projectile did not reduce player armor: %+v", damage)
	}
}

func dungeonRangedAITestRoom(kind string, crates []protocol.Tile) (*onlineRoom, *onlinePlayer) {
	room, player := dungeonAITestRoom(crates)
	const width = 24
	floor := room.dungeon
	floor.Width = width
	wall := strings.Repeat("#", width)
	open := "#" + strings.Repeat(".", width-2) + "#"
	floor.Tiles = wall + strings.Repeat(open, floor.Height-2) + wall
	floor.Enemies[0].Kind = kind
	room.setDungeonCombat(floor)
	player.session.outgoing = make(chan protocol.Message, 8)
	return room, player
}
