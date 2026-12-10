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
	if _, nearby := player.dungeonFeatureInReach(message, protocol.FeatureShop); !nearby {
		player.showError("Move closer to the merchant")
		return
	}
	combat := &player.combat
	loadout := combat.activeLoadout()
	slot := protocol.ShopLoadoutSlot(message.Item)
	if slot >= 0 && loadout[slot] == message.Item {
		player.showError("You already own this weapon")
		return
	}
	if combat.coins < price {
		player.showError("Not enough coins")
		return
	}
	if slot >= 0 {
		loadout[slot] = message.Item
		combat.loadout = loadout
		combat.bowDrawAt = time.Time{}
	} else {
		combat.vitals.Potions++
	}
	combat.coins -= price
	player.sendCombat(player.room.combat.snapshot(), time.Now())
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
	room.combat.chestOpened = true
	if room.combat.chestMimic {
		for index, spawn := range room.dungeon.Enemies {
			if spawn.Kind != protocol.EnemyMimic || spawn.Tile != tile {
				continue
			}
			room.combat.enemyHP[index] = protocol.EnemyMaxHP(protocol.EnemyMimic)
			enemy := &room.combat.enemies[index]
			enemy.home = -1
			enemy.chestOpener = player.id
			enemy.lastSeen = combatPoint{float64(player.position.X), float64(player.position.Y)}
			enemy.hasLastSeen = true
			player.showError("Mimic! The chest has come to life.")
			break
		}
	} else {
		player.combat.coins += 8
		player.combat.vitals.Potions++
	}
	h.broadcastDungeonCombat(room, time.Now())
}
