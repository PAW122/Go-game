package server

import (
	"slices"
	"testing"
	"time"

	"game/internal/protocol"
)

func TestOnlineDungeonCoinsSyncPickupAndCarryToNextFloor(t *testing.T) {
	address, hub := onlineTestServer(t, reconnectGrace)
	host, identity := onlineConnect(t, address, "Ada", "")
	guest, peer := onlineConnect(t, address, "Jan", "")
	joined := onlineJoinRoom(t, host, identity.ID, guest, peer.ID)
	floor := dungeonDoorTestRoom().dungeon
	floor.Doors = nil
	hub.mu.Lock()
	hub.switchRoomWorld(hub.players[identity.ID].room, protocol.DungeonWorld(1), floor)
	hub.mu.Unlock()
	first := readDungeonFloor(t, host, 1)
	readDungeonFloor(t, guest, 1)

	attackFrom := combatTileCenter(protocol.Tile{Column: 2, Row: 3})
	sendOnline(t, host, onlinePosition(joined.Room, first.World, float32(attackFrom.x), float32(attackFrom.y), false))
	readOnlineAction(t, host, "animation")
	target := combatTileCenter(floor.Enemies[0].Tile)
	sendOnline(t, host, protocol.Message{
		Action: protocol.ActionDungeonUse, Room: joined.Room, World: first.World,
		Item: protocol.ItemAxe, X: float32(target.x), Y: float32(target.y),
	})
	coinDrop := func(message protocol.Message) bool {
		return message.Action == protocol.ActionDungeonCombat && message.Combat != nil && len(message.Combat.CoinDrops) == 2
	}
	hostKill := readOnlineUntil(t, host, coinDrop)
	guestKill := readOnlineUntil(t, guest, coinDrop)
	hostDrop, guestDrop := hostKill.Combat, guestKill.Combat
	if !hostDrop.Valid(floor) || !guestDrop.Valid(floor) || !slices.Equal(hostDrop.CoinDrops, guestDrop.CoinDrops) ||
		hostDrop.EnemyHP[0] != 0 || hostDrop.Coins != 0 || guestDrop.Coins != 0 {
		t.Fatal("the two players did not receive the same unclaimed drop after the kill")
	}
	if !hostKill.Discoveries.Valid() || !guestKill.Discoveries.Valid() ||
		!slices.Equal(hostKill.Discoveries.Enemies, []string{floor.Enemies[0].Kind}) || len(guestKill.Discoveries.Enemies) != 0 {
		t.Fatalf("the host's melee kill was not private: host=%+v guest=%+v", hostKill.Discoveries, guestKill.Discoveries)
	}

	collector := combatTileCenter(protocol.Tile{Column: 4, Row: 3})
	sendOnline(t, guest, onlinePosition(joined.Room, first.World, float32(collector.x), float32(collector.y), false))
	collected := func(message protocol.Message) bool {
		return message.Action == protocol.ActionDungeonCombat && message.Combat != nil && len(message.Combat.CoinDrops) == 0
	}
	if hostCoins := readOnlineUntil(t, host, collected).Combat.Coins; hostCoins != 0 {
		t.Fatalf("the attacker got %d coins when the other player collected them", hostCoins)
	}
	if guestCoins := readOnlineUntil(t, guest, collected).Combat.Coins; guestCoins != 2 {
		t.Fatalf("the collector got %d coins, want 2", guestCoins)
	}
	if err := guest.Close(); err != nil {
		t.Fatal(err)
	}
	guest, _ = onlineConnect(t, address, "Jan", peer.Token)
	if restored := readDungeonFloor(t, guest, 1); restored.Combat.Coins != 2 || len(restored.Combat.CoinDrops) != 0 {
		t.Fatal("reconnecting changed the collected coins")
	}

	exit := combatTileCenter(floor.Exit)
	sendOnline(t, host, onlinePosition(joined.Room, first.World, float32(exit.x), float32(exit.y), true))
	readOnlineAction(t, host, "animation")
	sendOnline(t, host, protocol.Message{Action: "dungeon_next", Room: joined.Room, World: first.World})
	hostFloor := readDungeonFloor(t, host, 2)
	guestFloor := readDungeonFloor(t, guest, 2)
	hostNext, guestNext := hostFloor.Combat, guestFloor.Combat
	if hostNext.Coins != 0 || guestNext.Coins != 2 || len(hostNext.CoinDrops) != 0 || len(guestNext.CoinDrops) != 0 {
		t.Fatal("the new floor did not retain the players' personal coin totals")
	}
	if !hostFloor.Discoveries.Valid() || !guestFloor.Discoveries.Valid() ||
		!slices.Equal(hostFloor.Discoveries.Enemies, hostKill.Discoveries.Enemies) || len(guestFloor.Discoveries.Enemies) != 0 {
		t.Fatalf("the floor transition changed private discoveries: host=%+v guest=%+v", hostFloor.Discoveries, guestFloor.Discoveries)
	}
}

func TestDungeonEnemyDropsCoinsOnceAtDeathPosition(t *testing.T) {
	room, _, floor := projectileTestRoom([]protocol.EnemySpawn{
		{Kind: protocol.EnemySkeleton, Tile: protocol.Tile{Column: 7, Row: 2}},
	})
	position := combatPoint{49, 40}
	room.combat.enemies[0].position = position
	wall := 2*floor.Width + 2
	floor.Tiles = floor.Tiles[:wall] + "#" + floor.Tiles[wall+1:]

	if !room.damageEnemy(0, 1, nil) || len(room.combat.coins) != 0 {
		t.Fatal("an injured enemy dropped coins")
	}
	if !room.damageEnemy(0, 100, nil) || room.combat.enemyHP[0] != 0 || len(room.combat.coins) != 2 {
		t.Fatalf("killing the enemy did not produce its two coins: %+v", room.combat.coins)
	}
	if room.damageEnemy(0, 100, nil) || len(room.combat.coins) != 2 {
		t.Fatal("the same enemy dropped coins twice")
	}
	for index, coin := range room.combat.coins {
		if coin.ID != uint32(index+1) || coin.Value != 1 || coin.Y != float32(position.y) ||
			!room.dungeonPositionWalkable(coin.X, coin.Y) || coin.X > float32(position.x+6) {
			t.Fatalf("invalid coin from moving enemy: %+v", coin)
		}
	}
}

func TestDungeonCoinsMagnetToOneLivingPlayer(t *testing.T) {
	room, player, floor := projectileTestRoom(nil)
	guest := &onlinePlayer{
		id: "guest", room: room, position: protocol.PlayerState{ID: "guest", X: 90, Y: 40},
		session: &onlineSession{}, combat: dungeonPlayerCombat{vitals: protocol.DefaultVitals()},
	}
	room.members[guest.id] = guest
	room.combat.coins = []protocol.DungeonCoin{{ID: 1, X: 65, Y: 40, Value: 1}, {ID: 2, X: 180, Y: 40, Value: 1}}
	if !room.advanceDungeonCoins(100*time.Millisecond) || len(room.combat.coins) != 2 || room.combat.coins[0].X >= 65 ||
		room.combat.coins[1].X != 180 || player.combat.coins != 0 || guest.combat.coins != 0 {
		t.Fatalf("nearby coin should start moving toward the first player on a tie: %+v", room.combat.coins)
	}
	for range 4 {
		room.advanceDungeonCoins(100 * time.Millisecond)
	}
	if len(room.combat.coins) != 1 || player.combat.coins != 1 || guest.combat.coins != 0 {
		t.Fatal("players did not receive the expected single pickup")
	}
	player.combat.vitals.HP = 0
	guest.session.stopped = true
	room.combat.coins = append(room.combat.coins, protocol.DungeonCoin{ID: 3, X: 41, Y: 40, Value: 1},
		protocol.DungeonCoin{ID: 4, X: 90, Y: 40, Value: 1})
	if room.advanceDungeonCoins(time.Second) || player.combat.coins != 1 || guest.combat.coins != 0 {
		t.Fatal("a defeated or disconnected player collected coins")
	}
	room.setDungeonCombat(floor)
	if len(room.combat.coins) != 0 || player.combat.coins != 1 {
		t.Fatal("moving to a new floor did not retain the player's collected coins")
	}
	room.setDungeonCombat(nil)
	if player.combat.coins != 0 {
		t.Fatal("leaving the run kept the player's coins")
	}
}

func TestDungeonCoinMagnetCannotCrossObstacles(t *testing.T) {
	for _, kind := range []string{"wall", "crate", "door"} {
		t.Run(kind, func(t *testing.T) {
			room, player, floor := projectileTestRoom(nil)
			player.position.X = 47
			room.combat.coins = []protocol.DungeonCoin{{ID: 1, X: 65, Y: 40, Value: 1}}
			blocker := protocol.Tile{Column: 3, Row: 2}
			switch kind {
			case "wall":
				index := blocker.Row*floor.Width + blocker.Column
				floor.Tiles = floor.Tiles[:index] + "#" + floor.Tiles[index+1:]
			case "crate":
				room.combat.crates = newDungeonCrates([]protocol.Tile{blocker})
			case "door":
				room.combat.doors = dungeonDoors{byTile: map[protocol.Tile]int{blocker: 0}, closedRooms: []bool{true}}
			}
			if room.advanceDungeonCoins(time.Second) || len(room.combat.coins) != 1 ||
				room.combat.coins[0].X != 65 || player.combat.coins != 0 {
				t.Fatalf("a coin was attracted through a %s", kind)
			}
		})
	}
}

func TestDungeonCoinMagnetReachesAcrossFourTiles(t *testing.T) {
	room, player, _ := projectileTestRoom(nil)
	room.combat.coins = []protocol.DungeonCoin{{ID: 1, X: player.position.X + 63, Y: player.position.Y, Value: 1}}
	if !room.advanceDungeonCoins(100*time.Millisecond) || room.combat.coins[0].X >= player.position.X+63 {
		t.Fatal("a coin just under four tiles away did not start moving toward the player")
	}
	for range 10 {
		room.advanceDungeonCoins(100 * time.Millisecond)
	}
	if len(room.combat.coins) != 0 || player.combat.coins != 1 {
		t.Fatal("the distant coin did not reach the player")
	}
}
