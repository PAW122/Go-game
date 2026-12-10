package server

import (
	"testing"

	"game/internal/protocol"
)

func TestOnlineDungeonShopAndChestSynchronizePersonalAndSharedState(t *testing.T) {
	address, hub := onlineTestServer(t, reconnectGrace)
	host, identity := onlineConnect(t, address, "Ada", "")
	guest, peer := onlineConnect(t, address, "Jan", "")
	party := onlineJoinRoom(t, host, identity.ID, guest, peer.ID)
	shopTile, chestTile := protocol.Tile{Column: 5, Row: 2}, protocol.Tile{Column: 11, Row: 2}
	_, _, floor := projectileTestRoom([]protocol.EnemySpawn{{Kind: protocol.EnemyMimic, Tile: chestTile}})
	floor.Spawn, floor.Exit = protocol.Tile{Column: 1, Row: 2}, protocol.Tile{Column: 14, Row: 2}
	floor.Rooms = []protocol.DungeonRoom{
		{Column: 4, Row: 1, Width: 4, Height: 3}, {Column: 10, Row: 1, Width: 4, Height: 3},
	}
	floor.Features = []protocol.DungeonFeature{
		{Kind: protocol.FeatureShop, Tile: shopTile, Room: 0}, {Kind: protocol.FeatureChest, Tile: chestTile, Room: 1},
	}
	if !floor.Valid() {
		t.Fatal("invalid paired shop and chest fixture")
	}
	weaponPrice := protocol.DungeonShopPrice(protocol.ItemCrossbow)
	potionPrice := protocol.DungeonShopPrice(protocol.ItemHealingPotion)
	world := protocol.DungeonWorld(1)
	hub.mu.Lock()
	room := hub.players[identity.ID].room
	hub.switchRoomWorld(room, world, floor)
	room.combat.chestMimic = false
	hub.players[identity.ID].combat.coins = weaponPrice + potionPrice
	hub.mu.Unlock()
	readDungeonFloor(t, host, 1)
	readDungeonFloor(t, guest, 1)

	merchant := combatTileCenter(shopTile)
	sendOnline(t, host, onlinePosition(party.Room, world, float32(merchant.x), float32(merchant.y), false))
	readOnlineAction(t, host, "animation")
	sendOnline(t, host, protocol.Message{Action: protocol.ActionDungeonBuy, Room: party.Room, World: world, Item: protocol.ItemCrossbow})
	spent := readOnlineAction(t, host, protocol.ActionDungeonCombat).Combat
	if !spent.Valid(floor) || spent.Coins != potionPrice || spent.ActiveLoadout()[2] != protocol.ItemCrossbow {
		t.Fatalf("host did not receive the crossbow purchase: %+v", spent)
	}
	sendOnline(t, host, protocol.Message{Action: protocol.ActionDungeonBuy, Room: party.Room, World: world, Item: protocol.ItemHealingPotion})
	spent = readOnlineAction(t, host, protocol.ActionDungeonCombat).Combat
	if !spent.Valid(floor) || spent.Coins != 0 || spent.Vitals.Potions != protocol.StartingPotions+1 {
		t.Fatalf("host did not receive the potion purchase: %+v", spent)
	}
	sendOnline(t, host, protocol.Message{Action: protocol.ActionDungeonUse, Room: party.Room, World: world,
		Item: protocol.ItemCrossbow, X: float32(merchant.x + 45), Y: float32(merchant.y)})
	hostShot := readOnlineAction(t, host, protocol.ActionDungeonProjectile).Projectile
	guestShot := readOnlineAction(t, guest, protocol.ActionDungeonProjectile).Projectile
	if !hostShot.Valid(floor) || !guestShot.Valid(floor) || *hostShot != *guestShot || hostShot.Item != protocol.ItemCrossbow {
		t.Fatal("the purchased crossbow did not fire a synchronized projectile")
	}

	chest := combatTileCenter(chestTile)
	sendOnline(t, guest, onlinePosition(party.Room, world, float32(chest.x), float32(chest.y), false))
	readOnlineAction(t, guest, "animation")
	sendOnline(t, guest, protocol.Message{Action: protocol.ActionDungeonOpenChest, Room: party.Room, World: world})
	for index, opened := range []*protocol.DungeonCombat{
		readOnlineAction(t, host, protocol.ActionDungeonCombat).Combat,
		readOnlineAction(t, guest, protocol.ActionDungeonCombat).Combat,
	} {
		wantCoins, wantLoadout := 0, spent.Loadout
		if index == 1 {
			wantCoins, wantLoadout = 8, protocol.DungeonLoadout()
		}
		if !opened.Valid(floor) || !opened.ChestOpened || opened.Coins != wantCoins || opened.Loadout != wantLoadout || opened.EnemyHP[0] != 0 {
			t.Fatalf("member %d did not receive shared chest and their own inventory: %+v", index, opened)
		}
	}
	if err := host.Close(); err != nil {
		t.Fatal(err)
	}
	host, _ = onlineConnect(t, address, "Ada", identity.Token)
	restored := readDungeonFloor(t, host, 1).Combat
	if !restored.Valid(floor) || !restored.ChestOpened || restored.ActiveLoadout()[2] != protocol.ItemCrossbow || restored.Vitals.Potions != protocol.StartingPotions+1 {
		t.Fatalf("reconnecting changed the purchased inventory or chest state: %+v", restored)
	}
}

func TestDungeonShopChecksReachCoinsAndOwnership(t *testing.T) {
	room, player, floor := projectileTestRoom(nil)
	floor.Rooms = []protocol.DungeonRoom{{Column: 1, Row: 1, Width: 7, Height: 3}}
	floor.Features = []protocol.DungeonFeature{{Kind: protocol.FeatureShop, Tile: protocol.Tile{Column: 4, Row: 2}}}
	hub := &onlineHub{}
	price := protocol.DungeonShopPrice(protocol.ItemSpear)
	player.combat.coins = price
	item := protocol.Message{Room: room.id, World: room.world, Item: protocol.ItemSpear, X: 140, Y: 40}
	hub.useDungeonItem(player, item)
	if !player.combat.nextUse.IsZero() {
		t.Fatal("an unowned weapon consumed a combat action")
	}
	hub.buyDungeonItem(player, item)
	if player.combat.coins != price || player.combat.ownsItem(protocol.ItemSpear) {
		t.Fatal("the merchant sold an item to an out-of-range player")
	}
	if errorMessage := readProjectileMessage(t, player); errorMessage.Action != "error" {
		t.Fatal("an out-of-range purchase did not receive feedback")
	}
	player.position.X = 56
	hub.buyDungeonItem(player, item)
	snapshot := readProjectileMessage(t, player).Combat
	if !snapshot.Valid(floor) || snapshot.Coins != 0 || !player.combat.ownsItem(protocol.ItemSpear) ||
		player.combat.ownsItem(protocol.ItemSword) || snapshot.Loadout[1] != protocol.ItemSpear {
		t.Fatalf("the purchase did not replace the sword and debit exactly %d coins: %+v", price, snapshot)
	}
	player.combat.coins = price
	hub.buyDungeonItem(player, item)
	if player.combat.coins != price {
		t.Fatal("a duplicate weapon purchase charged the player again")
	}
	readProjectileMessage(t, player)
	hub.useDungeonItem(player, item)
	if message := readProjectileMessage(t, player); message.Attack == nil || message.Attack.Item != protocol.ItemSpear || !message.Attack.Valid(floor) {
		t.Fatalf("the purchased spear did not produce a valid attack: %+v", message.Attack)
	}
	room.setDungeonCombat(floor)
	if !player.combat.ownsItem(protocol.ItemSpear) || player.combat.coins != price {
		t.Fatal("advancing the dungeon discarded the purchased weapon or balance")
	}
}

func TestDungeonChestSharedRewardOrRoamingMimic(t *testing.T) {
	for _, variant := range []struct {
		name  string
		mimic bool
	}{{name: "reward"}, {name: "mimic", mimic: true}} {
		t.Run(variant.name, func(t *testing.T) {
			tile := protocol.Tile{Column: 2, Row: 2}
			room, player, floor := projectileTestRoom([]protocol.EnemySpawn{{Kind: protocol.EnemyMimic, Tile: tile}})
			floor.Rooms = []protocol.DungeonRoom{{Column: 1, Row: 1, Width: 3, Height: 3}}
			floor.Features = []protocol.DungeonFeature{{Kind: protocol.FeatureChest, Tile: tile}}
			room.setDungeonCombat(floor)
			room.combat.chestMimic = variant.mimic
			guest := &onlinePlayer{id: "guest", room: room, combat: dungeonPlayerCombat{vitals: protocol.DefaultVitals()},
				position: protocol.PlayerState{ID: "guest", X: 48, Y: 40}, session: &onlineSession{outgoing: make(chan protocol.Message, 8)}}
			room.members[guest.id] = guest
			if room.combat.enemyHP[0] != 0 || room.combat.chestOpened {
				t.Fatal("the chest was opened or aggressive before interaction")
			}
			message := protocol.Message{Room: room.id, World: room.world}
			hub := &onlineHub{}
			hub.openDungeonChest(player, message)
			opened := readProjectileMessage(t, guest).Combat
			if !opened.Valid(floor) || !opened.ChestOpened {
				t.Fatal("the chest opening was not synchronized to the second player")
			}
			hub.openDungeonChest(guest, message)
			if guest.combat.coins != 0 || guest.combat.vitals.Potions != protocol.StartingPotions {
				t.Fatal("the second player received a duplicate chest reward")
			}
			if !variant.mimic {
				if player.combat.coins != 8 || player.combat.vitals.Potions != protocol.StartingPotions+1 || opened.EnemyHP[0] != 0 {
					t.Fatal("a normal chest did not grant just the coins and potion")
				}
				return
			}
			if player.combat.coins != 0 || player.combat.vitals.Potions != protocol.StartingPotions ||
				opened.EnemyHP[0] != protocol.EnemyMaxHP(protocol.EnemyMimic) {
				t.Fatal("the mimic did not activate or produced a normal reward")
			}
			player.position.X = 120
			for i := 0; i < 10; i++ {
				room.advanceDungeonEnemies(dungeonCombatInterval)
			}
			position := room.enemyPosition(0)
			if floor.Rooms[0].Contains(enemyTile(position)) || room.dungeonContactDamage(combatPoint{120, 40}) == 0 {
				t.Fatalf("mimic failed to pursue and reach the player outside its chest room: %+v", position)
			}
		})
	}
}
