package gameclient

import (
	"context"
	"math"
	"reflect"
	"slices"
	"testing"
	"time"

	"game/internal/protocol"
	"game/server"
)

func TestTwoOnlineClientsShareCombatThroughReconnect(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	lobby, err := server.StartLobby(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer lobby.Close()
	address := OnlineAddress{Host: server.LobbyHost(), Port: lobby.Port, Password: lobby.Password}
	host, guest := StartOnline(ctx, address, "Ada"), StartOnline(ctx, address, "Jan")
	defer host.Close()
	defer guest.Close()
	available := func(state OnlineSnapshot) bool { return state.RoomReady && len(state.Presence) == 2 }
	hostID := waitForOnlineState(t, host, available).ID
	guestID := waitForOnlineState(t, guest, available).ID
	if !host.Invite(guestID) {
		t.Fatal("could not invite the guest")
	}
	invite := waitForOnlineState(t, guest, func(state OnlineSnapshot) bool { return len(state.Invites) == 1 }).Invites[0]
	if !guest.Accept(invite.InviteID) {
		t.Fatal("could not accept the invite")
	}
	waitForOnlineState(t, host, func(state OnlineSnapshot) bool { return len(state.RoomMembers) == 2 })
	if !host.EnterDungeon() {
		t.Fatal("could not queue starting a dungeon")
	}
	inDungeon := func(state OnlineSnapshot) bool { return state.Dungeon != nil && state.Combat != nil }
	started := waitForOnlineState(t, host, inDungeon)
	waitForOnlineState(t, guest, inDungeon)
	targetIndex, room := reconnectCombatTarget(started)
	if targetIndex < 0 {
		t.Fatalf("dungeon seed %d has no active skeleton in a room without a healer", started.Dungeon.Seed)
	}
	enemy := started.Dungeon.Enemies[targetIndex]
	weapon, _ := protocol.Weapon(protocol.ItemSword)
	healthAfterHit := started.Combat.EnemyHP[targetIndex] - weapon.Damage
	tilePosition := func(tile protocol.Tile) (float32, float32) {
		return float32(tile.Column*protocol.TileSize + protocol.TileSize/2),
			float32(tile.Row*protocol.TileSize + protocol.TileSize/2)
	}
	moveHost := func(x, y float32) {
		t.Helper()
		host.SendPosition(protocol.Message{Room: started.Room, World: started.World, X: x, Y: y})
		waitForOnlineState(t, guest, func(state OnlineSnapshot) bool {
			return len(state.Players) == 1 && state.Players[0].ID == hostID &&
				state.Players[0].X == x && state.Players[0].Y == y
		})
	}
	x, y := tilePosition(enemy.Tile)
	// Enemy spawns reserve a clear 5×5 area. Look toward the room's edge from
	// its interior so the diagonal starts away from perimeter gates.
	const standOff = 2*protocol.TileSize + 6
	fromX, fromY := x+standOff, y+standOff
	if enemy.Tile.Column >= room.Column+room.Width/2 {
		fromX = x - standOff
	}
	if enemy.Tile.Row >= room.Row+room.Height/2 {
		fromY = y - standOff
	}
	moveHost(fromX, fromY)
	if !host.UseDungeonItem(protocol.ItemSword, x, y) {
		t.Fatal("could not queue a weapon use")
	}
	hit := func(state OnlineSnapshot) bool {
		return state.Combat != nil && state.Combat.EnemyHP[targetIndex] == healthAfterHit
	}
	hostHit := waitForOnlineState(t, host, hit)
	guestHit := waitForOnlineState(t, guest, hit)
	if len(hostHit.Attacks) != 1 || !reflect.DeepEqual(hostHit.Attacks, guestHit.Attacks) {
		t.Fatal("clients received different attack effects")
	}
	attack := hostHit.Attacks[0]
	action := hostHit.WeaponActions[hostID]
	if action != guestHit.WeaponActions[hostID] || action.Item != protocol.ItemSword ||
		action.At != attack.ServerTime || action.DX*(x-fromX) <= 0 || action.DY*(y-fromY) <= 0 {
		t.Fatalf("clients did not receive the same accepted weapon pose: %+v", action)
	}
	if attack.Item != protocol.ItemSword || attack.FromX != fromX || attack.FromY != fromY || len(attack.Sweep) < 3 {
		t.Fatalf("expected the sword sweep at (%v, %v), got %+v", fromX, fromY, attack)
	}
	if reach := math.Hypot(float64(attack.ToX-fromX), float64(attack.ToY-fromY)); math.Abs(reach-float64(weapon.Range)) > 0.01 {
		t.Fatalf("sword reached %.2f world pixels, want %.2f", reach, weapon.Range)
	}

	moveHost(x, y)
	wounded := waitForOnlineStateWithin(t, host, 6*time.Second, func(state OnlineSnapshot) bool {
		return state.Combat.Vitals.Armor == 0 && state.Combat.Vitals.HP < protocol.MaxHP
	})
	if !host.UseDungeonItem(protocol.ItemHealingPotion, 0, 0) {
		t.Fatal("could not queue using a potion")
	}
	healed := waitForOnlineState(t, host, func(state OnlineSnapshot) bool {
		return state.Combat.Vitals.HP > wounded.Combat.Vitals.HP && state.Combat.Vitals.Potions == protocol.StartingPotions-1
	})
	if guest.Snapshot().Combat.Vitals != protocol.DefaultVitals() {
		t.Fatal("the host's damage or potion changed the guest's vitals")
	}

	host.mu.Lock()
	conn := host.connection
	host.mu.Unlock()
	if err := conn.Close(); err != nil {
		t.Fatal(err)
	}
	waitForOnlineState(t, host, func(state OnlineSnapshot) bool { return !state.Online })
	if host.UseDungeonItem(protocol.ItemHealingPotion, 0, 0) {
		t.Fatal("accepted using an item while disconnected")
	}
	resumed := waitForOnlineState(t, host, func(state OnlineSnapshot) bool { return state.RoomReady })
	if resumed.ID != hostID || resumed.Room != started.Room ||
		resumed.Combat.Vitals.Potions != healed.Combat.Vitals.Potions {
		t.Fatal("reconnecting changed the player's identity, room or inventory")
	}
	waitForOnlineState(t, guest, func(state OnlineSnapshot) bool {
		return state.Combat != nil && slices.Equal(resumed.Combat.EnemyHP, state.Combat.EnemyHP)
	})
}

func reconnectCombatTarget(state OnlineSnapshot) (int, protocol.DungeonRoom) {
	for _, room := range state.Dungeon.Rooms {
		if slices.ContainsFunc(state.Dungeon.Enemies, func(enemy protocol.EnemySpawn) bool {
			return enemy.Kind == protocol.EnemyHealer && room.Contains(enemy.Tile)
		}) {
			continue
		}
		for index, enemy := range state.Dungeon.Enemies {
			if enemy.Kind == protocol.EnemySkeleton && room.Contains(enemy.Tile) && state.Combat.EnemyHP[index] > 0 {
				return index, room
			}
		}
	}
	return -1, protocol.DungeonRoom{}
}

func TestOnlineCombatUsesAndUpdatesOnlyCurrentFloor(t *testing.T) {
	session := Online{
		commands: make(chan protocol.Message, 2),
		tracks:   make(map[string]positionTrack),
	}
	now := time.Now()
	floor := &protocol.DungeonFloor{
		Width: 3, Height: 3, Level: 1, Tiles: ".........",
		Spawn:   protocol.Tile{Column: 1},
		Exit:    protocol.Tile{Column: 1, Row: 2},
		Enemies: []protocol.EnemySpawn{{Tile: protocol.Tile{Column: 1, Row: 1}, Kind: protocol.EnemySlime}},
	}
	combat := &protocol.DungeonCombat{
		Vitals:  protocol.DefaultVitals(),
		EnemyHP: []int{protocol.EnemyMaxHP(protocol.EnemySlime)},
	}
	room := protocol.Message{
		Action: "room", Room: "room", World: protocol.DungeonWorld(1), Dungeon: floor, Combat: combat,
	}
	session.receive(room, now, time.Time{})
	if session.UseDungeonItem(protocol.ItemSword, 24, 24) {
		t.Fatal("queued a weapon use before the player entered this floor")
	}
	if !session.BeginDungeonBowDraw() || !session.CancelDungeonBowDraw() {
		t.Fatal("could not queue bow draw commands on an active floor")
	}
	for _, action := range []string{protocol.ActionDungeonBowDraw, protocol.ActionDungeonBowCancel} {
		if command := <-session.commands; command.Action != action || command.Room != room.Room || command.World != room.World {
			t.Fatalf("unexpected bow command %+v, want %s", command, action)
		}
	}
	session.SendPosition(protocol.Message{Room: room.Room, World: room.World, X: 24, Y: 8})
	if !session.UseDungeonItem(protocol.ItemSword, 24, 24) {
		t.Fatal("could not queue a weapon use on an active floor")
	}
	if command := <-session.commands; command.Action != protocol.ActionDungeonUse || command.Room != room.Room ||
		command.World != room.World || command.Item != protocol.ItemSword || command.X != 24 || command.Y != 24 {
		t.Fatalf("unexpected weapon use message %+v", command)
	}
	if !session.UseDungeonItem(protocol.ItemHealingPotion, 24, 24) {
		t.Fatal("could not queue a potion use on an active floor")
	}
	if command := <-session.commands; command.Item != protocol.ItemHealingPotion || command.X != 0 || command.Y != 0 {
		t.Fatalf("unexpected potion use message %+v", command)
	}

	injured := &protocol.DungeonCombat{
		Vitals:  protocol.Vitals{HP: 73, Potions: 1},
		EnemyHP: []int{7},
	}
	update := protocol.Message{
		Action: protocol.ActionDungeonCombat, Room: "another room", World: room.World, Combat: injured,
	}
	session.receive(update, now, time.Time{})
	if got := session.Snapshot().Combat; got.Vitals != protocol.DefaultVitals() {
		t.Fatal("another room's combat update was accepted")
	}
	update.Room = room.Room
	session.receive(update, now, time.Time{})
	visible := session.Snapshot().Combat
	if visible.Vitals != injured.Vitals || visible.EnemyHP[0] != 7 {
		t.Fatal("combat update for the current floor was ignored")
	}
	visible.EnemyHP[0] = 0
	if session.Snapshot().Combat.EnemyHP[0] != 7 {
		t.Fatal("editing the snapshot changed the current enemy HP")
	}

	attack := protocol.Message{
		Action: protocol.ActionDungeonAttack, Room: room.Room, World: room.World, ServerTime: now.UnixMilli(),
		Attack: &protocol.DungeonAttack{
			Item: protocol.ItemSword, FromX: 24, FromY: 8, ToX: 24, ToY: 24,
			Sweep: []protocol.DungeonAttackPoint{{X: 34, Y: 21}, {X: 24, Y: 24}, {X: 14, Y: 21}},
		},
	}
	session.receive(attack, now, time.Time{})
	shown := session.Snapshot().Attacks
	if len(shown) != 1 || shown[0].Item != protocol.ItemSword || shown[0].ServerTime != attack.ServerTime ||
		!slices.Equal(shown[0].Sweep, attack.Attack.Sweep) {
		t.Fatalf("unexpected attack events %+v", shown)
	}
	shown[0].Item = protocol.ItemRifle
	shown[0].Sweep[0].X = 0
	kept := session.Snapshot().Attacks[0]
	if kept.Item != protocol.ItemSword || kept.Sweep[0].X != 34 {
		t.Fatal("editing the snapshot changed the current attack")
	}

	next := *floor
	next.Level++
	session.receive(protocol.Message{Action: "room", Room: room.Room, World: protocol.DungeonWorld(2), Dungeon: &next}, now, time.Time{})
	session.receive(update, now, time.Time{})
	session.receive(attack, now, time.Time{})
	state := session.Snapshot()
	if state.Dungeon.Level != 2 || state.Combat != nil || len(state.Attacks) != 0 ||
		session.UseDungeonItem(protocol.ItemSword, 24, 24) || session.BeginDungeonBowDraw() {
		t.Fatal("new floor without combat metadata kept stale combat state")
	}
}

func TestOnlineSnapshotPreservesHealedEnemyTargets(t *testing.T) {
	floor := &protocol.DungeonFloor{
		Level: 1, Width: 7, Height: 5,
		Tiles: "#######" + "#.....#" + "#.....#" + "#.....#" + "#######",
		Spawn: protocol.Tile{Column: 1, Row: 1},
		Exit:  protocol.Tile{Column: 5, Row: 3},
		Enemies: []protocol.EnemySpawn{
			{Tile: protocol.Tile{Column: 1, Row: 2}, Kind: protocol.EnemyHealer},
			{Tile: protocol.Tile{Column: 2, Row: 2}, Kind: protocol.EnemySkeleton},
			{Tile: protocol.Tile{Column: 3, Row: 2}, Kind: protocol.EnemySlime},
			{Tile: protocol.Tile{Column: 4, Row: 2}, Kind: protocol.EnemyArcher},
		},
	}
	now := time.Now()
	room := protocol.Message{
		Action: "room", Room: "room", World: protocol.DungeonWorld(1), Dungeon: floor,
		Combat: &protocol.DungeonCombat{Vitals: protocol.DefaultVitals(), EnemyHP: []int{46, 25, 36, 25}},
	}
	session := Online{}
	session.receive(room, now, time.Time{})
	targets := []int{1, 3}
	session.receive(protocol.Message{
		Action: protocol.ActionDungeonCombat, Room: room.Room, World: room.World,
		Combat: &protocol.DungeonCombat{
			Vitals: protocol.DefaultVitals(), EnemyHP: []int{46, 37, 36, 37},
			Spells: []protocol.DungeonSpell{{
				Kind: protocol.SpellHeal, X: 24, Y: 40, At: now.UnixMilli(),
				Targets: slices.Clone(targets),
			}},
		},
	}, now, time.Time{})

	combat := session.Snapshot().Combat
	if combat == nil || len(combat.Spells) != 1 || combat.Spells[0].Kind != protocol.SpellHeal ||
		!slices.Equal(combat.Spells[0].Targets, targets) {
		t.Fatalf("snapshot did not receive the healed enemy indices %v: %+v", targets, combat)
	}
	combat.Spells[0].Targets[0] = 2
	if got := session.Snapshot().Combat.Spells[0].Targets; !slices.Equal(got, targets) {
		t.Fatalf("editing snapshot targets changed the next snapshot: got %v, want %v", got, targets)
	}
}

func TestOnlineDungeonEnemiesAndCratesStayOnTheirFloor(t *testing.T) {
	floor := &protocol.DungeonFloor{
		Level: 1, Width: 5, Height: 4, Tiles: "#####" + "#...#" + "#...#" + "#####",
		Spawn: protocol.Tile{Column: 1, Row: 1}, Exit: protocol.Tile{Column: 3, Row: 2},
		Enemies: []protocol.EnemySpawn{{Tile: protocol.Tile{Column: 3, Row: 1}, Kind: protocol.EnemySlime}},
		Crates:  []protocol.Tile{{Column: 2, Row: 2}},
		Rooms:   []protocol.DungeonRoom{{Column: 2, Row: 1, Width: 2, Height: 2}},
		Doors:   []protocol.DungeonDoor{{Tile: protocol.Tile{Column: 2, Row: 1}, Room: 0}},
	}
	initial := &protocol.DungeonCombat{
		Vitals: protocol.DefaultVitals(), EnemyHP: []int{protocol.EnemyMaxHP(protocol.EnemySlime)},
		EnemyPositions: []protocol.DungeonEnemyState{{X: 56, Y: 24}},
		CrateHP:        []int{protocol.CrateMaxHP},
		ClosedRooms:    []bool{false},
	}
	room := protocol.Message{
		Action: "room", Room: "room", World: protocol.DungeonWorld(1), Dungeon: floor, Combat: initial,
	}
	session := Online{}
	now := time.Now()
	session.receive(room, now, time.Time{})
	initialSnapshot := session.Snapshot()
	if initialSnapshot.EnemyPositions[0] != initial.EnemyPositions[0] ||
		initialSnapshot.Combat.CrateHP[0] != protocol.CrateMaxHP {
		t.Fatal("the room snapshot did not initialize enemies and crates")
	}

	moved := *initial
	moved.EnemyPositions = []protocol.DungeonEnemyState{{X: 50, Y: 24, Moving: true}}
	moved.CrateHP = []int{0}
	moved.ClosedRooms = []bool{true}
	moved.EnemyPaths = [][]protocol.Tile{{{Column: 3, Row: 2}, {Column: 2, Row: 2}}}
	movement := protocol.Message{
		Action: protocol.ActionDungeonCombat, Room: "other-room", World: room.World, Combat: &moved,
	}
	step := now.Add(100 * time.Millisecond)
	session.receive(movement, step, time.Time{})
	if session.Snapshot().Combat.CrateHP[0] != protocol.CrateMaxHP {
		t.Fatal("another room's update destroyed the current floor's crate")
	}

	movement.Room = room.Room
	session.receive(movement, step, time.Time{})
	snapshot := session.Snapshot()
	if snapshot.Combat.CrateHP[0] != 0 || snapshot.Combat.EnemyPositions[0] != moved.EnemyPositions[0] ||
		!snapshot.Combat.ClosedRooms[0] || len(snapshot.Combat.EnemyPaths[0]) != 2 {
		t.Fatal("the current floor did not apply authoritative crate and enemy updates")
	}
	midway := session.displayDungeonEnemies(moved.EnemyPositions, step.Add(maxBlend/2))
	if midway[0].X != 53 || midway[0].Y != 24 || !midway[0].Moving {
		t.Fatalf("moving enemy was not interpolated: %+v", midway[0])
	}
	session.receive(movement, step.Add(maxBlend/2), time.Time{})
	settled := session.displayDungeonEnemies(moved.EnemyPositions, step.Add(maxBlend))
	if settled[0] != moved.EnemyPositions[0] {
		t.Fatal("a repeated position restarted interpolation")
	}

	snapshot.Dungeon.Crates[0] = protocol.Tile{}
	snapshot.Dungeon.Doors[0] = protocol.DungeonDoor{}
	snapshot.Combat.CrateHP[0] = protocol.CrateMaxHP
	snapshot.Combat.ClosedRooms[0] = false
	snapshot.Combat.EnemyPaths[0][0] = protocol.Tile{}
	snapshot.Combat.EnemyPositions[0].X = 0
	snapshot.EnemyPositions[0].X = 0
	kept := session.Snapshot()
	if kept.Dungeon.Crates[0] != floor.Crates[0] || kept.Combat.CrateHP[0] != 0 ||
		kept.Dungeon.Doors[0] != floor.Doors[0] || !kept.Combat.ClosedRooms[0] ||
		kept.Combat.EnemyPaths[0][0] != moved.EnemyPaths[0][0] ||
		kept.Combat.EnemyPositions[0] != moved.EnemyPositions[0] || kept.EnemyPositions[0].X == 0 {
		t.Fatal("a caller could mutate the active dungeon state")
	}

	next := *floor
	next.Level++
	next.Layout = protocol.DungeonLayoutCastle
	nextRoom := protocol.Message{
		Action: "room", Room: room.Room, World: protocol.DungeonWorld(2), Dungeon: &next, Combat: initial,
	}
	session.receive(nextRoom, step.Add(2*maxBlend), time.Time{})
	session.receive(movement, step.Add(2*maxBlend), time.Time{})
	fresh := session.Snapshot()
	if fresh.Dungeon.Layout != protocol.DungeonLayoutCastle || fresh.Combat.CrateHP[0] != protocol.CrateMaxHP ||
		fresh.EnemyPositions[0] != initial.EnemyPositions[0] ||
		fresh.Combat.ClosedRooms[0] || len(fresh.Combat.EnemyPaths) != 0 {
		t.Fatal("a new floor inherited combat state or interpolation")
	}
}

func TestOnlineProjectileFlightAndImpactStayOnTheirFloor(t *testing.T) {
	var session Online
	now := time.Now()
	floor := &protocol.DungeonFloor{
		Width: 3, Height: 3, Level: 1, Tiles: ".........",
		Spawn: protocol.Tile{Column: 1}, Exit: protocol.Tile{Column: 1, Row: 2},
	}
	room := protocol.Message{Action: "room", Room: "room", World: protocol.DungeonWorld(1), Dungeon: floor}
	session.receive(room, now, time.Time{})

	projectile := protocol.Message{
		Action: protocol.ActionDungeonProjectile, Room: "other-room", World: room.World, ServerTime: now.UnixMilli(),
		Projectile: &protocol.DungeonProjectile{ID: 1, Item: protocol.ItemBow, FromX: 8, ToX: 40, FlightMillis: 140},
	}
	session.receive(projectile, now, time.Time{})
	if len(session.Snapshot().Projectiles) != 0 {
		t.Fatal("a projectile from another room was accepted")
	}

	projectile.Room = room.Room
	projectile.ServerTime = now.Add(-time.Second).UnixMilli()
	session.receive(projectile, now, time.Time{})
	if len(session.Snapshot().Projectiles) != 0 {
		t.Fatal("an expired projectile remained in flight")
	}

	projectile.ServerTime = now.UnixMilli()
	session.receive(projectile, now, time.Time{})
	visible := session.Snapshot()
	if len(visible.Projectiles) != 1 || visible.Projectiles[0].ServerTime != projectile.ServerTime {
		t.Fatal("a launch on the current floor did not start a flight")
	}
	visible.Projectiles[0].ID = 2
	if session.Snapshot().Projectiles[0].ID != 1 {
		t.Fatal("editing the snapshot changed the active flight")
	}

	impact := protocol.Message{
		Action: protocol.ActionDungeonImpact, Room: room.Room, World: room.World, ServerTime: now.UnixMilli(),
		Impact: &protocol.DungeonImpact{ID: 1, Item: protocol.ItemBow, X: 24, Enemy: true},
	}
	session.receive(impact, now, time.Time{})
	session.receive(impact, now, time.Time{})
	session.receive(projectile, now, time.Time{})
	visible = session.Snapshot()
	if len(visible.Projectiles) != 0 || len(visible.Impacts) != 1 || !visible.Impacts[0].Enemy {
		t.Fatal("an impact did not close the matching flight and survive for rendering once")
	}

	next := *floor
	next.Level++
	session.receive(protocol.Message{Action: "room", Room: room.Room, World: protocol.DungeonWorld(2), Dungeon: &next}, now, time.Time{})
	session.receive(projectile, now, time.Time{})
	session.receive(impact, now, time.Time{})
	visible = session.Snapshot()
	if len(visible.Projectiles) != 0 || len(visible.Impacts) != 0 {
		t.Fatal("projectile effects from the previous floor were retained")
	}
}

func TestOnlineDungeonPositionCorrectionStaysWithThePlayerAndFloor(t *testing.T) {
	session := Online{state: OnlineSnapshot{ID: "player"}}
	floor := &protocol.DungeonFloor{
		Level: 1, Width: 5, Height: 3, Tiles: "#####" + "#...#" + "#####",
		Spawn: protocol.Tile{Column: 1, Row: 1}, Exit: protocol.Tile{Column: 3, Row: 1},
	}
	now := time.Now()
	room := protocol.Message{Action: "room", Room: "room", World: protocol.DungeonWorld(1), Dungeon: floor}
	session.receive(room, now, time.Time{})
	correction := protocol.Message{
		Action: protocol.ActionDungeonPositionCorrected, Room: room.Room, World: room.World,
		ID: "other-player", Seq: 3, X: 24, Y: 24, ServerTime: now.UnixMilli(),
	}
	session.receive(correction, now, time.Time{})
	correction.ID, correction.X = "player", 8 // The corrected point is inside a wall.
	session.receive(correction, now, time.Time{})
	if session.Snapshot().DungeonCorrection.Seq != 0 {
		t.Fatal("accepted a correction for somebody else or outside walkable space")
	}
	correction.X = 24
	session.receive(correction, now, time.Time{})
	correction.Seq, correction.X = 2, 40
	session.receive(correction, now, time.Time{})
	if got := session.Snapshot().DungeonCorrection; got.Seq != 3 || got.X != 24 {
		t.Fatalf("the latest authoritative correction was replaced: %+v", got)
	}
	next := *floor
	next.Level++
	session.receive(protocol.Message{Action: room.Action, Room: room.Room, World: protocol.DungeonWorld(2), Dungeon: &next}, now, time.Time{})
	correction.Seq = 4
	session.receive(correction, now, time.Time{})
	if session.Snapshot().DungeonCorrection.Seq != 0 {
		t.Fatal("a correction from the previous floor was retained")
	}
}
