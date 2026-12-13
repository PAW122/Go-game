package server

import (
	"testing"
	"time"

	"game/internal/protocol"
)

func TestDungeonWaterBlocksGroundMovementButNotProjectiles(t *testing.T) {
	water := protocol.Tile{Column: 4, Row: 2}
	room, player, floor := projectileTestRoom([]protocol.EnemySpawn{
		{Kind: protocol.EnemySkeleton, Tile: protocol.Tile{Column: 7, Row: 2}},
	})
	floor.Obstacles = []protocol.DungeonObstacle{
		{Tile: water, Kind: protocol.ObstacleWater},
		{Tile: protocol.Tile{Column: 3, Row: 3}, Kind: protocol.ObstacleWater},
	}
	room.setDungeonCombat(floor)
	hub := &onlineHub{}
	hub.mu.Lock()
	defer hub.mu.Unlock()
	defer room.stopCombat()

	player.position.X, player.position.Y = 56, 36
	for _, x := range []float32{72, 88} {
		player.lastPositionCorrection = time.Time{}
		hub.updateRoomPosition(player, dungeonObstacleTestPosition(player, x, 36))
		if correction := readProjectileMessage(t, player); player.position.X != 56 || correction.Action != protocol.ActionDungeonPositionCorrected || correction.X != 56 {
			t.Fatalf("movement to X %g bypassed water or was not corrected: %+v", x, correction)
		}
	}

	enemy := &room.combat.enemies[0]
	destination := combatPoint{56, 40}
	_, found := room.enemyWaypoint(enemy, destination, make(map[enemyRouteKey][]uint8))
	if !found || enemy.pathLen < 2 || room.enemyAllowsTile(enemy.home, water) {
		t.Fatalf("enemy did not take a route around water: %+v", enemy.path[:enemy.pathLen])
	}
	for _, step := range enemy.path[:enemy.pathLen] {
		if step == water {
			t.Fatal("enemy route crossed water")
		}
	}

	if !room.dungeonLineClear(combatPoint{56, 40}, 64, 0, 64) {
		t.Fatal("water blocked line of sight")
	}
	hub.useDungeonItem(player, protocol.Message{
		Room: room.id, World: room.world, Item: protocol.ItemPistol, X: 120, Y: 40,
	})
	shot := readProjectileMessage(t, player).Projectile
	if shot == nil || shot.ToX <= 120 || shot.FromY != 40 {
		t.Fatalf("water stopped the projectile or changed its origin: %+v", shot)
	}
	hub.advanceDungeonProjectiles(room, time.Now().Add(time.Second))
	if impact := readProjectileMessage(t, player).Impact; impact == nil || !impact.Enemy {
		t.Fatalf("the projectile missed the enemy on the other side: %+v", impact)
	}
	readProjectileMessage(t, player) // Updated enemy HP.
	player.position.Y = 46
	player.combat.nextUse = time.Time{}
	hub.useDungeonItem(player, protocol.Message{
		Room: room.id, World: room.world, Item: protocol.ItemPistol, X: 120, Y: 50,
	})
	if shot := readProjectileMessage(t, player).Projectile; shot == nil || shot.FromY != 50 {
		t.Fatalf("water interfered with a muzzle extending over its edge: %+v", shot)
	}

	bank := combatPoint{63, 40}
	if room.dungeonDropPoint(bank, 6, 0) != bank {
		t.Fatal("an item drop was placed in water")
	}
	room.dropDungeonCoins(0, bank)
	for _, coin := range room.combat.coins {
		if !room.dungeonGroundPositionWalkable(coin.X, coin.Y) {
			t.Fatalf("a coin was dropped in water: %+v", coin)
		}
	}

	player.combat.vitals.HP = 0
	hub.updateRoomPosition(player, dungeonObstacleTestPosition(player, 72, 36))
	if player.position.X != 72 || !player.position.Ghost {
		t.Fatal("water blocked a ghost")
	}
}

func TestDungeonSpikesHitPlayersCrossingThemOncePerImmunityWindow(t *testing.T) {
	room, player, floor := projectileTestRoom(nil)
	floor.Obstacles = []protocol.DungeonObstacle{{Tile: protocol.Tile{Column: 4, Row: 2}, Kind: protocol.ObstacleSpikes}}
	room.setDungeonCombat(floor)
	player.position.X = 56
	player.combat.vitals.Armor = 0
	room.dungeonPauseDuration = time.Since(time.UnixMilli(1800))
	hub := &onlineHub{}
	hub.updateRoomPosition(player, dungeonObstacleTestPosition(player, 88, 40))
	readProjectileMessage(t, player) // The accepted movement's animation.
	combat := readProjectileMessage(t, player).Combat
	if player.position.X != 88 || combat == nil || combat.Vitals.HP != protocol.MaxHP-protocol.DungeonSpikeDamage || len(combat.PlayerHits) != 1 {
		t.Fatalf("crossing raised spikes did not apply synchronized damage: position=%+v combat=%+v", player.position, combat)
	}
	if got := combat.PlayerHits[0]; got.PlayerID != player.id || protocol.DungeonSpikePhase(floor.Seed, got.At) != protocol.SpikesRaised {
		t.Fatalf("hurt effect did not use the trap's dungeon clock: %+v", got)
	}
	player.lastPosition = time.Time{}
	hub.updateRoomPosition(player, dungeonObstacleTestPosition(player, 56, 40))
	if player.position.X != 56 || player.combat.vitals.HP != combat.Vitals.HP || len(player.session.outgoing) != 0 {
		t.Fatal("an immediate second crossing ignored damage immunity")
	}
	player.lastPosition, player.combat.nextDamage = time.Time{}, time.Time{}
	player.combat.vitals.HP = protocol.DungeonSpikeDamage
	hub.updateRoomPosition(player, dungeonObstacleTestPosition(player, 72, 40))
	if player.combat.vitals.HP != 0 || !player.position.Ghost {
		t.Fatal("lethal spikes did not turn the player into a ghost")
	}
}

func TestDungeonSpikesDamageStandingPlayersWhenSoloResumes(t *testing.T) {
	room, player, floor := projectileTestRoom(nil)
	floor.Obstacles = []protocol.DungeonObstacle{{Tile: protocol.Tile{Column: 4, Row: 2}, Kind: protocol.ObstacleSpikes}}
	room.setDungeonCombat(floor)
	room.host = player
	player.position.X = 72
	now := time.Now()
	room.dungeonPauseDuration = now.Sub(time.UnixMilli(1800))
	hub := &onlineHub{}
	t.Cleanup(func() {
		hub.mu.Lock()
		defer hub.mu.Unlock()
		room.stopCombat()
	})
	pause := protocol.Message{Room: room.id, World: room.world, Paused: true}
	hub.mu.Lock()
	hub.setDungeonPaused(player, pause, now)
	hub.scheduleDungeonCombat(room)
	if room.combat.timer != nil || room.dungeonTime(now.Add(time.Second)) != room.dungeonTime(now) {
		hub.mu.Unlock()
		t.Fatal("solo pause did not stop the combat timer and dungeon clock")
	}
	pause.Paused = false
	hub.setDungeonPaused(player, pause, time.Now())
	hub.mu.Unlock()
	readProjectileMessage(t, player)
	readProjectileMessage(t, player)
	select {
	case update := <-player.session.outgoing:
		if update.Combat == nil || update.Combat.Vitals.Armor != protocol.MaxArmor-protocol.DungeonSpikeDamage || len(update.Combat.PlayerHits) != 1 {
			t.Fatalf("standing on raised spikes did not apply armor damage: %+v", update)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no standing spike damage was reported after resuming")
	}
}

func dungeonObstacleTestPosition(player *onlinePlayer, x, y float32) protocol.Message {
	return protocol.Message{Room: player.room.id, World: player.room.world, X: x, Y: y, ControlSum: protocol.PositionChecksum(x, y)}
}
