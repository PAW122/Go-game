package server

import (
	"math"
	"math/rand/v2"
	"slices"
	"time"

	"game/internal/protocol"
)

func rollDungeonMimic(floor *protocol.DungeonFloor) bool {
	_, hasChest := floor.Feature(protocol.FeatureChest)
	return hasChest && rand.IntN(20) == 0
}

func (c *dungeonPlayerCombat) activeLoadout() [6]protocol.ItemKind {
	if c.loadout == ([6]protocol.ItemKind{}) {
		return protocol.DungeonLoadout()
	}
	return c.loadout
}

func (c *dungeonPlayerCombat) ownsItem(item protocol.ItemKind) bool {
	loadout := c.activeLoadout()
	return slices.Contains(loadout[:], item)
}

func (p *onlinePlayer) dungeonFeatureInReach(message protocol.Message, kind protocol.DungeonFeatureKind) (protocol.Tile, bool) {
	if !p.canUseDungeonItem(message) || p.room.dungeon == nil || p.position.ID == "" {
		return protocol.Tile{}, false
	}
	room := p.room
	from := combatPoint{float64(p.position.X), float64(p.position.Y)}
	feature, found := room.dungeon.Feature(kind)
	if !found || !room.dungeon.Rooms[feature.Room].Contains(enemyTile(from)) {
		return protocol.Tile{}, false
	}
	center := combatTileCenter(feature.Tile)
	dx, dy := center.x-from.x, center.y-from.y
	distance := math.Hypot(dx, dy)
	return feature.Tile, distance <= protocol.DungeonFeatureRange && room.dungeonLineClear(from, dx, dy, distance)
}

func (h *onlineHub) buyDungeonItem(player *onlinePlayer, message protocol.Message) {
	price := protocol.DungeonShopPrice(message.Item)
	if price <= 0 {
		return
	}
	tile, nearby := player.dungeonFeatureInReach(message, protocol.FeatureShop)
	if !nearby {
		player.showError("Move closer to the merchant")
		return
	}
	combat := &player.combat
	loadout := combat.activeLoadout()
	slot := protocol.ShopLoadoutSlot(message.Item)
	if slot >= 0 && combat.ownsItem(message.Item) {
		player.showError("You already own this weapon")
		return
	}
	if combat.coins < price {
		player.showError("Not enough coins")
		return
	}
	room := player.room
	dropItem, dropQuantity := protocol.ItemKind(""), 0
	if slot >= 0 {
		dropItem = loadout[slot]
		switch dropItem {
		case protocol.ItemHealingPotion:
			dropQuantity = combat.vitals.Potions
		case "":
		default:
			dropQuantity = 1
		}
	} else if !combat.ownsItem(protocol.ItemHealingPotion) {
		dropItem, dropQuantity = message.Item, 1
	}
	groundCapacity := protocol.MaxDungeonItemDrops
	if _, hasChest := room.dungeon.Feature(protocol.FeatureChest); hasChest && !room.combat.chestOpened {
		groundCapacity -= 2
	}
	if dropQuantity > 0 && len(room.combat.items) >= groundCapacity {
		player.showError("Pick up an item to make space on the floor")
		return
	}
	if slot >= 0 {
		if dropItem == protocol.ItemHealingPotion {
			combat.vitals.Potions = 0
		}
		loadout[slot] = message.Item
		combat.loadout = loadout
		combat.bowDrawAt = time.Time{}
	} else if dropQuantity == 0 {
		combat.vitals.Potions++
	}
	player.recordDungeonInventory()
	combat.coins -= price
	now := room.dungeonTime(time.Now())
	if dropQuantity > 0 {
		point := room.dungeonDropPoint(combatTileCenter(tile), 17, 15)
		room.dropDungeonItem(dropItem, dropQuantity, point, 0)
		h.broadcastDungeonCombat(room, now)
		if slot < 0 {
			player.showError("Your potion is next to the stall")
		}
	} else {
		player.sendCombat(room.dungeonCombatSnapshot(now), now)
	}
}

func (h *onlineHub) openDungeonChest(player *onlinePlayer, message protocol.Message) {
	tile, nearby := player.dungeonFeatureInReach(message, protocol.FeatureChest)
	if !nearby {
		player.showError("Move closer to the chest")
		return
	}
	room := player.room
	if room.combat.chestOpened {
		return
	}
	now := room.dungeonTime(time.Now())
	room.combat.chestOpened = true
	if room.combat.chestMimic {
		for index, spawn := range room.dungeon.Enemies {
			if spawn.Kind != protocol.EnemyMimic || spawn.Tile != tile {
				continue
			}
			room.combat.enemyHP[index] = room.dungeon.EnemyMaxHP(spawn.Kind)
			enemy := &room.combat.enemies[index]
			enemy.home = -1
			enemy.chestOpener = player.id
			enemy.lastSeen = combatPoint{float64(player.position.X), float64(player.position.Y)}
			enemy.hasLastSeen = true
			player.showError("Mimic! The chest has come to life.")
			break
		}
	} else {
		room.dropDungeonChestRewards(tile, now)
	}
	h.broadcastDungeonCombat(room, now)
}
