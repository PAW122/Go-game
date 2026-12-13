package server

import (
	"slices"
	"testing"
	"time"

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
	starter := protocol.DungeonLoadout()
	for _, entry := range []protocol.Message{readDungeonFloor(t, host, 1), readDungeonFloor(t, guest, 1)} {
		discoveries := entry.Discoveries
		if !discoveries.Valid() || !slices.Equal(discoveries.Items, starter[:]) || len(discoveries.Enemies) != 0 {
			t.Fatalf("floor entry did not discover only the starting loadout: %+v", discoveries)
		}
	}

	merchant := combatTileCenter(shopTile)
	sendOnline(t, host, onlinePosition(party.Room, world, float32(merchant.x), float32(merchant.y), false))
	readOnlineAction(t, host, "animation")
	sendOnline(t, host, protocol.Message{Action: protocol.ActionDungeonBuy, Room: party.Room, World: world, Item: protocol.ItemCrossbow})
	purchase := readOnlineAction(t, host, protocol.ActionDungeonCombat)
	spent := purchase.Combat
	if !spent.Valid(floor) || spent.Coins != potionPrice || spent.ActiveLoadout()[2] != protocol.ItemCrossbow ||
		len(spent.ItemDrops) != 1 || spent.ItemDrops[0].Item != protocol.ItemBow {
		t.Fatalf("host did not receive the crossbow purchase: %+v", spent)
	}
	if !purchase.Discoveries.Valid() || !slices.Contains(purchase.Discoveries.Items, protocol.ItemCrossbow) ||
		!slices.Contains(purchase.Discoveries.Items, protocol.ItemBow) {
		t.Fatalf("buying a crossbow lost the bow discovery or missed the purchase: %+v", purchase.Discoveries)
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
	chestOpened := func(message protocol.Message) bool {
		return message.Action == protocol.ActionDungeonCombat && message.Combat != nil && message.Combat.ChestOpened
	}
	hostOpened := readOnlineUntil(t, host, chestOpened).Combat
	guestChest := readOnlineUntil(t, guest, chestOpened)
	guestOpened := guestChest.Combat
	for index, opened := range []*protocol.DungeonCombat{hostOpened, guestOpened} {
		wantLoadout, wantPotions := spent.Loadout, protocol.StartingPotions+1
		if index == 1 {
			wantLoadout, wantPotions = protocol.DungeonLoadout(), protocol.StartingPotions
		}
		if !opened.Valid(floor) || opened.Coins != 0 || opened.Loadout != wantLoadout || opened.Vitals.Potions != wantPotions ||
			opened.EnemyHP[0] != 0 || len(opened.ItemDrops) != 3 || len(opened.CoinDrops) != protocol.DungeonChestCoins {
			t.Fatalf("member %d did not receive shared chest and their own inventory: %+v", index, opened)
		}
	}
	if !slices.Equal(hostOpened.ItemDrops, guestOpened.ItemDrops) {
		t.Fatal("players saw different chest items")
	}
	weaponIndex := slices.IndexFunc(guestOpened.ItemDrops, func(drop protocol.DungeonItemDrop) bool {
		return drop.ChestAt > 0 && drop.Item != protocol.ItemHealingPotion
	})
	if weaponIndex < 0 {
		t.Fatal("the opened chest did not drop a weapon")
	}
	weapon := guestOpened.ItemDrops[weaponIndex]
	if !guestChest.Discoveries.Valid() || len(guestChest.Discoveries.Enemies) != 0 || !slices.Equal(guestChest.Discoveries.Items, starter[:]) {
		t.Fatalf("opening a chest spoiled a monster or uncollected item: %+v", guestChest.Discoveries)
	}
	pickup := protocol.Message{
		Action: protocol.ActionDungeonPickup, Room: party.Room, World: world, DropID: weapon.ID, HotbarSlot: 4,
	}
	time.Sleep(protocol.DungeonItemDropFlightMillis * time.Millisecond)
	sendOnline(t, host, pickup)
	if rejection := readOnlineAction(t, host, "error"); rejection.Text != "Move closer to the item" {
		t.Fatalf("out-of-reach weapon pickup did not receive feedback: %+v", rejection)
	}
	sendOnline(t, guest, pickup)
	itemSwapped := func(message protocol.Message) bool {
		return message.Action == protocol.ActionDungeonCombat && message.Combat != nil &&
			slices.ContainsFunc(message.Combat.ItemDrops, func(drop protocol.DungeonItemDrop) bool {
				return drop.Item == protocol.ItemRifle && drop.ID != weapon.ID
			})
	}
	hostSwapMessage := readOnlineUntil(t, host, itemSwapped)
	guestSwapMessage := readOnlineUntil(t, guest, itemSwapped)
	hostSwap, guestSwap := hostSwapMessage.Combat, guestSwapMessage.Combat
	if !hostSwap.Valid(floor) || !guestSwap.Valid(floor) || !slices.Equal(hostSwap.ItemDrops, guestSwap.ItemDrops) ||
		hostSwap.Loadout != spent.Loadout || guestSwap.ActiveLoadout()[4] != weapon.Item ||
		slices.ContainsFunc(guestSwap.ItemDrops, func(drop protocol.DungeonItemDrop) bool { return drop.ID == weapon.ID }) {
		t.Fatalf("weapon pickup did not swap the guest's active slot and sync the dropped rifle: host=%+v guest=%+v", hostSwap, guestSwap)
	}
	if !hostSwapMessage.Discoveries.Valid() || !guestSwapMessage.Discoveries.Valid() ||
		!slices.Equal(hostSwapMessage.Discoveries.Items, purchase.Discoveries.Items) ||
		!slices.Equal(guestSwapMessage.Discoveries.Items, append(starter[:], weapon.Item)) {
		t.Fatalf("weapon swap was not discovered only by its recipient: host=%+v guest=%+v", hostSwapMessage.Discoveries, guestSwapMessage.Discoveries)
	}
	if err := host.Close(); err != nil {
		t.Fatal(err)
	}
	host, _ = onlineConnect(t, address, "Ada", identity.Token)
	resumed := readDungeonFloor(t, host, 1)
	restored := resumed.Combat
	if !restored.Valid(floor) || !restored.ChestOpened || restored.ActiveLoadout()[2] != protocol.ItemCrossbow ||
		restored.Vitals.Potions != protocol.StartingPotions+1 || !slices.Equal(restored.ItemDrops, hostSwap.ItemDrops) {
		t.Fatalf("reconnecting changed the purchased inventory or chest state: %+v", restored)
	}
	if !resumed.Discoveries.Valid() || !slices.Equal(resumed.Discoveries.Items, purchase.Discoveries.Items) {
		t.Fatalf("reconnecting lost inventory discoveries: %+v", resumed.Discoveries)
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
		player.combat.ownsItem(protocol.ItemSword) || snapshot.Loadout[1] != protocol.ItemSpear ||
		len(snapshot.ItemDrops) != 1 || snapshot.ItemDrops[0].Item != protocol.ItemSword {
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

func TestDungeonShopReservesGroundSpaceForChest(t *testing.T) {
	shopTile, chestTile := protocol.Tile{Column: 5, Row: 2}, protocol.Tile{Column: 11, Row: 2}
	room, player, floor := projectileTestRoom([]protocol.EnemySpawn{{Kind: protocol.EnemyMimic, Tile: chestTile}})
	floor.Spawn, floor.Exit = protocol.Tile{Column: 1, Row: 2}, protocol.Tile{Column: 14, Row: 2}
	floor.Rooms = []protocol.DungeonRoom{{Column: 4, Row: 1, Width: 4, Height: 3}, {Column: 10, Row: 1, Width: 4, Height: 3}}
	floor.Features = []protocol.DungeonFeature{{Kind: protocol.FeatureShop, Tile: shopTile, Room: 0}, {Kind: protocol.FeatureChest, Tile: chestTile, Room: 1}}
	room.setDungeonCombat(floor)
	room.combat.chestMimic = false
	merchant := combatTileCenter(shopTile)
	player.position.X, player.position.Y = float32(merchant.x), float32(merchant.y)
	price := protocol.DungeonShopPrice(protocol.ItemSpear)
	player.combat.coins = price
	for range protocol.MaxDungeonItemDrops - 2 {
		room.dropDungeonItem(protocol.ItemSword, 1, merchant, 0)
	}
	hub := &onlineHub{}
	purchase := protocol.Message{Room: room.id, World: room.world, Item: protocol.ItemSpear}
	hub.buyDungeonItem(player, purchase)
	if rejected := readProjectileMessage(t, player); rejected.Action != "error" ||
		player.combat.coins != price || player.combat.ownsItem(protocol.ItemSpear) {
		t.Fatalf("purchase used space reserved for the chest or charged the player: %+v", rejected)
	}

	room.combat.items = room.combat.items[1:]
	hub.buyDungeonItem(player, purchase)
	if bought := readProjectileMessage(t, player).Combat; !bought.Valid(floor) || bought.Coins != 0 ||
		bought.ActiveLoadout()[1] != protocol.ItemSpear || len(bought.ItemDrops) != protocol.MaxDungeonItemDrops-2 {
		t.Fatalf("purchase did not leave the displaced sword on the ground: %+v", bought)
	}
	chest := combatTileCenter(chestTile)
	player.position.X, player.position.Y = float32(chest.x), float32(chest.y)
	hub.openDungeonChest(player, protocol.Message{Room: room.id, World: room.world})
	if opened := readProjectileMessage(t, player).Combat; !opened.Valid(floor) || !opened.ChestOpened ||
		len(opened.ItemDrops) != protocol.MaxDungeonItemDrops {
		t.Fatalf("chest did not fill the remaining ground slots: %+v", opened)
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
			floor.Level = 3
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
			if !opened.Valid(floor) || !opened.ChestOpened || opened.ChestMimic != variant.mimic {
				t.Fatal("the chest opening was not synchronized to the second player")
			}
			hub.openDungeonChest(guest, message)
			if guest.combat.coins != 0 || guest.combat.vitals.Potions != protocol.StartingPotions {
				t.Fatal("the second player received a duplicate chest reward")
			}
			if !variant.mimic {
				if player.combat.coins != 0 || player.combat.vitals.Potions != protocol.StartingPotions || opened.EnemyHP[0] != 0 ||
					len(room.combat.items) != 2 || len(room.combat.coins) != protocol.DungeonChestCoins {
					t.Fatal("a normal chest did not leave exactly one set of coins and items on the floor")
				}
				return
			}
			if player.combat.coins != 0 || player.combat.vitals.Potions != protocol.StartingPotions ||
				opened.EnemyHP[0] != floor.EnemyMaxHP(protocol.EnemyMimic) || len(room.combat.items) != 0 || len(room.combat.coins) != 0 {
				t.Fatal("the mimic did not activate or produced a normal reward")
			}
			player.position.X = 120
			for i := 0; i < 10; i++ {
				room.advanceDungeonEnemies(dungeonCombatInterval)
			}
			position := room.enemyPosition(0)
			if floor.Rooms[0].Contains(enemyTile(position)) || !room.dungeonEnemyCanStrike(0, combatPoint{120, 40}) {
				t.Fatalf("mimic failed to pursue and reach the player outside its chest room: %+v", position)
			}
		})
	}
}

func TestDungeonPotionStackCanBeSwappedAndBoughtAgain(t *testing.T) {
	room, player, floor := projectileTestRoom(nil)
	tile := protocol.Tile{Column: 2, Row: 2}
	floor.Rooms = []protocol.DungeonRoom{{Column: 1, Row: 1, Width: 3, Height: 3}}
	floor.Features = []protocol.DungeonFeature{{Kind: protocol.FeatureShop, Tile: tile}}
	hub := &onlineHub{}
	room.dropDungeonItem(protocol.ItemSpear, 1, combatTileCenter(tile), 0)
	pickup := protocol.Message{
		Room: room.id, World: room.world, DropID: room.combat.items[0].ID, HotbarSlot: 5,
	}
	player.combat.vitals.HP = 0
	hub.pickupDungeonItem(player, pickup)
	if len(room.combat.items) != 1 || room.combat.items[0].ID != pickup.DropID {
		t.Fatal("a defeated player picked up the spear")
	}
	player.combat.vitals.HP = protocol.MaxHP
	hub.pickupDungeonItem(player, pickup)
	swapped := readProjectileMessage(t, player).Combat
	if !swapped.Valid(floor) || swapped.Vitals.Potions != 0 || swapped.ActiveLoadout()[5] != protocol.ItemSpear ||
		len(swapped.ItemDrops) != 1 || swapped.ItemDrops[0].Item != protocol.ItemHealingPotion ||
		swapped.ItemDrops[0].Quantity != protocol.StartingPotions || swapped.ItemDrops[0].ID == pickup.DropID {
		t.Fatalf("the discarded potion stack was lost or split: %+v", swapped)
	}
	hub.pickupDungeonItem(player, pickup)
	if len(room.combat.items) != 1 || room.combat.items[0] != swapped.ItemDrops[0] {
		t.Fatal("replaying the pickup swapped the discarded potion stack")
	}

	player.combat.coins = protocol.DungeonShopPrice(protocol.ItemHealingPotion)
	hub.buyDungeonItem(player, protocol.Message{Room: room.id, World: room.world, Item: protocol.ItemHealingPotion})
	bought := readProjectileMessage(t, player).Combat
	if !bought.Valid(floor) || bought.Vitals.Potions != 0 || bought.Coins != 0 || len(bought.ItemDrops) != 2 ||
		bought.ItemDrops[1].Item != protocol.ItemHealingPotion || bought.ItemDrops[1].Quantity != 1 {
		t.Fatalf("a player without a potion slot could not buy a potion on the ground: %+v", bought)
	}
	readProjectileMessage(t, player) // Merchant feedback.
	pickup.DropID, pickup.HotbarSlot = swapped.ItemDrops[0].ID, 0
	hub.pickupDungeonItem(player, pickup)
	picked := readProjectileMessage(t, player).Combat
	if !picked.Valid(floor) || picked.Vitals.Potions != protocol.StartingPotions ||
		picked.ActiveLoadout()[0] != protocol.ItemHealingPotion || picked.ItemDrops[1].Item != protocol.ItemAxe {
		t.Fatalf("the dropped potion stack could not be swapped into a different slot: %+v", picked)
	}
}
