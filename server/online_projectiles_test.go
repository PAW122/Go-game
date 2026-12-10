package server

import (
	"strings"
	"testing"
	"time"

	"game/internal/protocol"
)

func TestDungeonProjectileHitsAfterTravelAndSkipsDeadTargets(t *testing.T) {
	room, player, floor := projectileTestRoom([]protocol.EnemySpawn{
		{Tile: protocol.Tile{Column: 5, Row: 2}, Kind: protocol.EnemySlime},
		{Tile: protocol.Tile{Column: 9, Row: 2}, Kind: protocol.EnemySkeleton},
	})
	hub := &onlineHub{}
	hub.mu.Lock()
	defer hub.mu.Unlock()
	defer room.setDungeonCombat(nil)

	now := time.Now()
	weapon, _ := protocol.Weapon(protocol.ItemPistol)
	from := combatTileCenter(protocol.Tile{Column: 2, Row: 2})
	hub.launchDungeonProjectile(player, protocol.ItemPistol, weapon, from, combatPoint{x: 1}, now)
	launch := readProjectileMessage(t, player)
	if !launch.Projectile.Valid(floor) || launch.Projectile.FlightMillis <= 300 {
		t.Fatalf("invalid launch event or wall distance: %+v", launch.Projectile)
	}

	hub.advanceDungeonProjectiles(room, now.Add(80*time.Millisecond))
	if room.combat.enemyHP[0] != protocol.EnemyMaxHP(protocol.EnemySlime) ||
		len(room.combat.projectiles) != 1 || len(player.session.outgoing) != 0 {
		t.Fatal("projectile hit before reaching its first target")
	}

	room.combat.enemyHP[0] = 0
	hub.advanceDungeonProjectiles(room, now.Add(160*time.Millisecond))
	if len(room.combat.projectiles) != 1 || len(player.session.outgoing) != 0 {
		t.Fatal("a defeated enemy stopped the following projectile")
	}
	hub.advanceDungeonProjectiles(room, now.Add(300*time.Millisecond))
	impact := readProjectileMessage(t, player)
	update := readProjectileMessage(t, player)
	if !impact.Impact.Valid(floor) || impact.Impact.ID != launch.Projectile.ID || !impact.Impact.Enemy ||
		impact.Impact.X != float32(combatTileCenter(floor.Enemies[1].Tile).x-8) ||
		update.Combat.EnemyHP[1] != protocol.EnemyMaxHP(protocol.EnemySkeleton)-weapon.Damage ||
		len(room.combat.projectiles) != 0 {
		t.Fatalf("second target was not hit at its position: %+v, %+v", impact.Impact, update.Combat)
	}
}

func TestDungeonProjectileOriginStaysOutsideWall(t *testing.T) {
	room, player, floor := projectileTestRoom(nil)
	hub := &onlineHub{}
	hub.mu.Lock()
	defer hub.mu.Unlock()
	defer room.setDungeonCombat(nil)

	player.position.Y = float32((floor.Height-1)*protocol.TileSize - 2)
	hub.useDungeonItem(player, protocol.Message{
		Action: protocol.ActionDungeonUse, Room: room.id, World: room.world,
		Item: protocol.ItemPistol, X: player.position.X + 32, Y: player.position.Y,
	})
	launch := readProjectileMessage(t, player)
	if !launch.Projectile.Valid(floor) || launch.Projectile.FromY != player.position.Y ||
		launch.Projectile.ToY != player.position.Y {
		t.Fatalf("the shifted origin should stay out of the wall: %+v", launch.Projectile)
	}
}

func TestDungeonProjectileUsesEnemyPositionAtImpact(t *testing.T) {
	room, player, floor := projectileTestRoom([]protocol.EnemySpawn{
		{Tile: protocol.Tile{Column: 7, Row: 3}, Kind: protocol.EnemySlime},
	})
	hub := &onlineHub{}
	hub.mu.Lock()
	defer hub.mu.Unlock()
	defer room.setDungeonCombat(nil)

	now := time.Now()
	weapon, _ := protocol.Weapon(protocol.ItemPistol)
	from := combatTileCenter(protocol.Tile{Column: 2, Row: 1})
	hub.launchDungeonProjectile(player, protocol.ItemPistol, weapon, from, combatPoint{x: 1}, now)
	launch := readProjectileMessage(t, player)
	hub.advanceDungeonProjectiles(room, now.Add(100*time.Millisecond))
	room.combat.enemies[0].position.y = from.y
	hub.advanceDungeonProjectiles(room, now.Add(210*time.Millisecond))
	impact := readProjectileMessage(t, player)
	if !impact.Impact.Valid(floor) || !impact.Impact.Enemy || impact.Impact.ID != launch.Projectile.ID ||
		room.combat.enemyHP[0] != protocol.EnemyMaxHP(protocol.EnemySlime)-weapon.Damage {
		t.Fatalf("enemy that moved onto the projectile path was not hit: %+v", impact.Impact)
	}
}

func TestDungeonProjectileAtWallEdgeEmitsNoPersistentFlight(t *testing.T) {
	room, player, floor := projectileTestRoom(nil)
	wall := 2*floor.Width + 3
	floor.Tiles = floor.Tiles[:wall] + "#" + floor.Tiles[wall+1:]
	from := combatPoint{x: 64, y: 40}
	weapon, _ := protocol.Weapon(protocol.ItemRifle)
	hub := &onlineHub{}
	hub.launchDungeonProjectile(player, protocol.ItemRifle, weapon, from, combatPoint{x: -1}, time.Now())
	launch := readProjectileMessage(t, player)
	impact := readProjectileMessage(t, player)
	if !launch.Projectile.Valid(floor) || launch.Projectile.FlightMillis != 1 ||
		!impact.Impact.Valid(floor) || impact.Impact.ID != launch.Projectile.ID || impact.Impact.Enemy ||
		impact.Impact.X != float32(from.x) || impact.Impact.Y != float32(from.y) ||
		len(room.combat.projectiles) != 0 || room.combat.projectileTimer != nil {
		t.Fatalf("shot directly into a wall edge left an invalid flight: %+v, %+v", launch.Projectile, impact.Impact)
	}
}

func TestArcherProjectileRespectsTravelDodgeAndCover(t *testing.T) {
	for _, test := range []struct {
		name        string
		dodge       bool
		crate, wall bool
	}{
		{name: "hit after flight"},
		{name: "dodged", dodge: true},
		{name: "stopped by crate", crate: true},
		{name: "stopped by wall", wall: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			archer := protocol.Tile{Column: 7, Row: 2}
			room, player, floor := projectileTestRoom([]protocol.EnemySpawn{
				{Tile: archer, Kind: protocol.EnemyArcher},
				{Tile: protocol.Tile{Column: 5, Row: 2}, Kind: protocol.EnemySkeleton},
			})
			cover := protocol.Tile{Column: 4, Row: 2}
			if test.crate {
				floor.Crates = []protocol.Tile{cover}
				room.setDungeonCombat(floor)
			}
			if test.wall {
				index := cover.Row*floor.Width + cover.Column
				floor.Tiles = floor.Tiles[:index] + "#" + floor.Tiles[index+1:]
			}
			hub := &onlineHub{}
			hub.mu.Lock()
			defer hub.mu.Unlock()
			defer room.setDungeonCombat(nil)

			now := time.Now()
			target := combatPoint{float64(player.position.X), float64(player.position.Y)}
			origin := combatTileCenter(archer)
			origin.y += protocol.ArcherGripY
			hub.launchRangedEnemyProjectiles(room, protocol.EnemyArcher, origin, target, now)
			launch := readProjectileMessage(t, player)
			if !launch.Projectile.Valid(floor) || !launch.Projectile.Hostile || launch.Projectile.Item != protocol.ItemBow {
				t.Fatalf("invalid hostile projectile: %+v", launch.Projectile)
			}
			hub.advanceDungeonProjectiles(room, now.Add(100*time.Millisecond))
			if player.combat.vitals != protocol.DefaultVitals() {
				t.Fatal("player was damaged before the arrow could reach them")
			}
			if test.dodge {
				player.position.Y += 20
			}
			hub.advanceDungeonProjectiles(room, now.Add(time.Second))
			impact := readProjectileMessage(t, player).Impact
			wantHit := !test.dodge && !test.crate && !test.wall
			if !impact.Valid(floor) || !impact.Hostile || impact.Enemy || impact.Player != wantHit ||
				impact.ID != launch.Projectile.ID || room.combat.enemyHP[1] != protocol.EnemyMaxHP(protocol.EnemySkeleton) {
				t.Fatalf("invalid enemy arrow impact or friendly fire: %+v", impact)
			}
			if test.crate && room.combat.crates.hp[0] != protocol.CrateMaxHP {
				t.Fatal("the enemy arrow damaged the protective crate")
			}
			if wantHit {
				update := readProjectileMessage(t, player)
				if update.Combat.Vitals.Armor != protocol.MaxArmor-protocol.ArcherDamage ||
					update.Combat.Vitals.HP != protocol.MaxHP {
					t.Fatalf("the arrow did not consume armor first: %+v", update.Combat.Vitals)
				}
			} else if player.combat.vitals != protocol.DefaultVitals() {
				t.Fatal("the player took damage despite cover or dodging the arrow")
			}
		})
	}
}

func TestRangedEnemyUsesUnblockedOriginAtCorner(t *testing.T) {
	room, player, floor := projectileTestRoom(nil)
	hub := &onlineHub{}
	hub.mu.Lock()
	defer hub.mu.Unlock()
	defer room.setDungeonCombat(nil)

	wall := floor.Width + 4
	floor.Tiles = floor.Tiles[:wall] + "#" + floor.Tiles[wall+1:]
	position := combatPoint{x: 63, y: 36}
	target := combatPoint{x: 120, y: 36}
	origin, clear := room.enemyShotOrigin(position, target)
	if !clear || origin != position {
		t.Fatalf("the raised muzzle is blocked, but the lower ray is open: %+v, %t", origin, clear)
	}
	hub.launchRangedEnemyProjectiles(room, protocol.EnemyArcher, origin, target, time.Now())
	shot := readProjectileMessage(t, player).Projectile
	if !shot.Valid(floor) || shot.FromY != float32(origin.y) || shot.FlightMillis < 100 {
		t.Fatalf("arrow still clipped the corner: %+v", shot)
	}
	wall += floor.Width
	floor.Tiles = floor.Tiles[:wall] + "#" + floor.Tiles[wall+1:]
	if _, clear := room.enemyShotOrigin(position, target); clear {
		t.Fatal("neither ray should be clear with both sides of the corner blocked")
	}
}

func TestDungeonShotgunEmitsSlowSpread(t *testing.T) {
	room, player, floor := projectileTestRoom(nil)
	hub := &onlineHub{}
	hub.mu.Lock()
	defer hub.mu.Unlock()
	defer room.setDungeonCombat(nil)

	origin := combatPoint{104, 40}
	target := combatPoint{184, 40}
	hub.launchRangedEnemyProjectiles(room, protocol.EnemyShotgunner, origin, target, time.Now())
	weapon, _ := protocol.EnemyRangedWeapon(protocol.EnemyShotgunner)
	if len(room.combat.projectiles) != 7 || weapon.Pellets != 7 {
		t.Fatalf("expected a seven-pellet spread, got %d flights", len(room.combat.projectiles))
	}
	for i := 0; i < weapon.Pellets; i++ {
		shot := readProjectileMessage(t, player).Projectile
		if !shot.Valid(floor) || !shot.Hostile || shot.Item != protocol.ItemShotgun {
			t.Fatalf("invalid shotgun pellet: %+v", shot)
		}
		if i == 0 && shot.ToY >= float32(origin.y)-12 || i == weapon.Pellets-1 && shot.ToY <= float32(origin.y)+12 {
			t.Fatalf("shotgun spread is too narrow: %+v", shot)
		}
		if room.combat.projectiles[i].speed >= 180 {
			t.Fatal("the shotgun pellets should travel slower than the player")
		}
	}
}

func TestDungeonProjectileStopsAtDoorClosedDuringFlight(t *testing.T) {
	room, player, floor := projectileTestRoom([]protocol.EnemySpawn{
		{Tile: protocol.Tile{Column: 7, Row: 2}, Kind: protocol.EnemySlime},
	})
	floor.Rooms = []protocol.DungeonRoom{{Column: 4, Row: 1, Width: 5, Height: 3}}
	floor.Doors = []protocol.DungeonDoor{{Tile: protocol.Tile{Column: 4, Row: 2}, Room: 0}}
	room.setDungeonCombat(floor)
	hub := &onlineHub{}
	hub.mu.Lock()
	defer hub.mu.Unlock()
	defer room.setDungeonCombat(nil)

	now := time.Now()
	weapon, _ := protocol.Weapon(protocol.ItemPistol)
	hub.launchDungeonProjectile(player, protocol.ItemPistol, weapon, combatPoint{40, 40}, combatPoint{x: 1}, now)
	shot := readProjectileMessage(t, player).Projectile
	room.combat.doors.closedRooms[0] = true
	hub.advanceDungeonProjectiles(room, now.Add(300*time.Millisecond))
	impact := readProjectileMessage(t, player).Impact
	if !impact.Valid(floor) || impact.ID != shot.ID || impact.X != float32(4*protocol.TileSize) ||
		impact.Enemy || room.combat.enemyHP[0] != protocol.EnemyMaxHP(protocol.EnemySlime) ||
		len(room.combat.projectiles) != 0 {
		t.Fatalf("the projectile did not stop at the newly closed door: %+v", impact)
	}
}

func TestDungeonBowReleaseUsesServerDrawTime(t *testing.T) {
	for _, test := range []struct {
		name        string
		timeHeld    time.Duration
		cancel      bool
		changeFloor bool
		wantDamage  int
	}{
		{name: "tap", wantDamage: protocol.BowMinDamage},
		{name: "full draw", timeHeld: 2 * protocol.BowDrawTime, wantDamage: 28},
		{name: "cancelled", timeHeld: 2 * protocol.BowDrawTime, cancel: true, wantDamage: protocol.BowMinDamage},
		{name: "next floor", timeHeld: 2 * protocol.BowDrawTime, changeFloor: true, wantDamage: protocol.BowMinDamage},
	} {
		t.Run(test.name, func(t *testing.T) {
			room, player, floor := projectileTestRoom(nil)
			hub := &onlineHub{}
			hub.mu.Lock()
			defer hub.mu.Unlock()
			defer room.setDungeonCombat(nil)

			phase := protocol.Message{Action: protocol.ActionDungeonBowDraw, Room: room.id, World: room.world}
			if test.timeHeld > 0 {
				player.setDungeonBowDraw(phase, time.Now().Add(-test.timeHeld))
			}
			if test.cancel {
				phase.Action = protocol.ActionDungeonBowCancel
				player.setDungeonBowDraw(phase, time.Now())
			}
			if test.changeFloor {
				room.setDungeonCombat(floor)
				room.world = protocol.DungeonWorld(2)
			}
			hub.useDungeonItem(player, protocol.Message{
				Action: protocol.ActionDungeonUse, Room: room.id, World: room.world, Item: protocol.ItemBow,
				X: player.position.X + 32, Y: player.position.Y,
			})
			if len(room.combat.projectiles) != 1 || room.combat.projectiles[0].damage != test.wantDamage ||
				!player.combat.bowDrawAt.IsZero() {
				t.Fatalf("bow release produced %+v and draw time %s", room.combat.projectiles, player.combat.bowDrawAt)
			}
		})
	}
}

func projectileTestRoom(enemies []protocol.EnemySpawn) (*onlineRoom, *onlinePlayer, *protocol.DungeonFloor) {
	floor := &protocol.DungeonFloor{
		Width: 16, Height: 5, Level: 1, Enemies: enemies,
		Tiles: strings.Repeat("#", 16) + strings.Repeat("#..............#", 3) + strings.Repeat("#", 16),
	}
	room := &onlineRoom{id: "room-1", world: protocol.DungeonWorld(1)}
	player := &onlinePlayer{
		id: "archer", room: room,
		session:  &onlineSession{outgoing: make(chan protocol.Message, 8)},
		position: protocol.PlayerState{ID: "archer", X: 40, Y: 40},
	}
	room.members = map[string]*onlinePlayer{player.id: player}
	room.setDungeonCombat(floor)
	room.dungeon = floor
	return room, player, floor
}

func readProjectileMessage(t *testing.T, player *onlinePlayer) protocol.Message {
	t.Helper()
	select {
	case message := <-player.session.outgoing:
		return message
	default:
		t.Fatal("expected a flight update immediately")
		return protocol.Message{}
	}
}
