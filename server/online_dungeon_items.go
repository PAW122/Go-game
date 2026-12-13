package server

import (
	"math"
	"math/rand/v2"
	"slices"
	"time"

	"game/internal/protocol"
)

func (r *onlineRoom) dropDungeonItem(item protocol.ItemKind, quantity int, position combatPoint, chestAt int64) {
	r.combat.nextItemDropID++
	r.combat.items = append(r.combat.items, protocol.DungeonItemDrop{
		ID: r.combat.nextItemDropID, Item: item, Quantity: quantity,
		X: float32(position.x), Y: float32(position.y), ChestAt: chestAt,
	})
}

func (r *onlineRoom) dungeonDropPoint(origin combatPoint, dx, dy float64) combatPoint {
	point := combatPoint{origin.x + dx, origin.y + dy}
	if r.dungeonGroundPositionWalkable(float32(point.x), float32(point.y)) {
		return point
	}
	return origin
}

func (r *onlineRoom) dropDungeonChestRewards(tile protocol.Tile, now time.Time) {
	origin := combatTileCenter(tile)
	weapons := [...]protocol.ItemKind{protocol.ItemSpear, protocol.ItemCrossbow}
	r.dropDungeonItem(weapons[rand.IntN(len(weapons))], 1, r.dungeonDropPoint(origin, -15, 11), now.UnixMilli())
	r.dropDungeonItem(protocol.ItemHealingPotion, 1, r.dungeonDropPoint(origin, 15, 11), now.UnixMilli())
	for index := range protocol.DungeonChestCoins {
		angle := float64(index) * (2 * math.Pi / protocol.DungeonChestCoins)
		sin, cos := math.Sincos(angle)
		point := r.dungeonDropPoint(origin, 9*cos, 9*sin+7)
		r.combat.coins = append(r.combat.coins, protocol.DungeonCoin{
			ID: uint32(4*protocol.MaxDungeonEnemies + index + 1), X: float32(point.x), Y: float32(point.y), Value: 1,
		})
	}
}

func (h *onlineHub) pickupDungeonItem(player *onlinePlayer, message protocol.Message) {
	slot := message.HotbarSlot
	if !player.canUseDungeonItem(message) || player.position.ID == "" ||
		slot < 0 || slot >= len(protocol.DungeonLoadout()) || message.DropID == 0 {
		return
	}
	room := player.room
	index := slices.IndexFunc(room.combat.items, func(drop protocol.DungeonItemDrop) bool {
		return drop.ID == message.DropID
	})
	if index < 0 {
		return
	}
	drop := room.combat.items[index]
	now := room.dungeonTime(time.Now())
	if drop.ChestAt > 0 && now.UnixMilli()-drop.ChestAt < protocol.DungeonItemDropFlightMillis {
		return
	}
	position := combatPoint{float64(player.position.X), float64(player.position.Y)}
	dx, dy := float64(drop.X)-position.x, float64(drop.Y)-position.y
	distance := math.Hypot(dx, dy)
	if distance > protocol.DungeonPickupRange || !room.dungeonLineClear(position, dx, dy, distance) {
		player.showError("Move closer to the item")
		return
	}

	combat := &player.combat
	loadout := combat.activeLoadout()
	replaced := loadout[slot]
	replacedQuantity := 1
	if drop.Item == protocol.ItemHealingPotion {
		if potionSlot := slices.Index(loadout[:], protocol.ItemHealingPotion); potionSlot == slot {
			replacedQuantity = 0 // Merge the picked-up potion into the equipped stack.
		} else if potionSlot >= 0 {
			loadout[potionSlot] = ""
		}
		combat.vitals.Potions += drop.Quantity
	} else if replaced == protocol.ItemHealingPotion {
		replacedQuantity = combat.vitals.Potions
		combat.vitals.Potions = 0
	}
	loadout[slot] = drop.Item
	combat.loadout = loadout
	combat.bowDrawAt = time.Time{}
	player.recordDungeonInventory()
	room.combat.items = slices.Delete(room.combat.items, index, index+1)
	if replaced != "" && replacedQuantity > 0 {
		// Put the previous item where the player found the new one.
		room.dropDungeonItem(replaced, replacedQuantity, combatPoint{float64(drop.X), float64(drop.Y)}, 0)
	}
	h.broadcastDungeonCombat(room, now)
}
