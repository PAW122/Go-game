package client

import (
	"fmt"
	"math"

	"game/internal/protocol"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (g *game) nearbyDungeonItem() (protocol.DungeonItemDrop, bool) {
	combat := g.onlineState.Combat
	if g.dungeonFloor == nil || combat == nil || !g.onlineState.RoomReady || g.dungeonPlayerDown() {
		return protocol.DungeonItemDrop{}, false
	}
	now := g.dungeonClock()
	reach := float32(protocol.DungeonPickupRange * protocol.DungeonPickupRange)
	if feature, found := g.nearbyDungeonFeature(); found {
		center := tileCenter(feature.Tile.Column, feature.Tile.Row)
		dx, dy := center.X-g.playerDest.X, center.Y-g.playerDest.Y
		reach = min(reach, dx*dx+dy*dy)
	}
	var nearest protocol.DungeonItemDrop
	for _, drop := range combat.ItemDrops {
		dx, dy := drop.X-g.playerDest.X, drop.Y-g.playerDest.Y
		distance := dx*dx + dy*dy
		if distance > reach || (drop.ChestAt > 0 && now-drop.ChestAt < protocol.DungeonItemDropFlightMillis) {
			continue
		}
		steps := max(1, int(math.Ceil(math.Sqrt(float64(distance))/2)))
		clear := true
		for step := 1; step <= steps; step++ {
			progress := float32(step) / float32(steps)
			if !g.worldUnobstructed(g.playerDest.X+dx*progress, g.playerDest.Y+dy*progress) {
				clear = false
				break
			}
		}
		if clear {
			nearest, reach = drop, distance
		}
	}
	return nearest, nearest.ID != 0
}

func (g *game) dungeonItemDropPose(drop protocol.DungeonItemDrop, now int64) (rl.Vector2, float32) {
	position := rl.NewVector2(drop.X, drop.Y)
	if drop.ChestAt > 0 && now-drop.ChestAt < protocol.DungeonItemDropFlightMillis {
		if chest, found := g.dungeonFloor.Feature(protocol.FeatureChest); found {
			progress := max(0, float32(now-drop.ChestAt)/protocol.DungeonItemDropFlightMillis)
			center := tileCenter(chest.Tile.Column, chest.Tile.Row)
			height := 48 * progress * (1 - progress)
			if g.elevatedDungeon() {
				height += elevatedChestRimHeight * (1 - progress)
			}
			return rl.Vector2Lerp(center, position, progress), height
		}
	}
	return position, 0
}

func (g *game) drawDungeonItemDrop(item protocol.ItemKind, position rl.Vector2, height float32) {
	rl.DrawEllipse(int32(position.X), int32(position.Y+3), 9, 3.5, rl.NewColor(23, 18, 30, 180))
	if g.elevatedDungeon() {
		position = raiseDungeonPoint(position, 4+height)
	} else {
		position.Y -= 3 + height
	}
	if sprite, _ := combatItemArt(item); sprite >= 0 {
		g.drawCombatItemSprite(sprite, position, 18, -22, rl.NewVector2(9, 9), false, rl.White)
	} else {
		drawDungeonShopWeapon(item, position, 15, -29)
	}
}

func (g *game) drawDungeonItemPrompt(drop protocol.DungeonItemDrop) {
	_, item := combatItemArt(drop.Item)
	if drop.Quantity > 1 {
		item = fmt.Sprintf("%s x%d", item, drop.Quantity)
	}
	current := g.onlineState.Combat.ActiveLoadout()[g.hotbarSlot]
	label := "[E] Take " + item
	if current != "" && (current != protocol.ItemHealingPotion ||
		(drop.Item != protocol.ItemHealingPotion && g.combatVitals().Potions > 0)) {
		_, name := combatItemArt(current)
		label += " / Drop " + name
	}
	g.drawDungeonInteractionPrompt(rl.NewVector2(drop.X, drop.Y-11), label)
}

func drawOpenDungeonChest(center rl.Vector2) {
	x, y := int32(center.X), int32(center.Y)
	outline := rl.NewColor(50, 29, 34, 255)
	wood := rl.NewColor(144, 81, 49, 255)
	trim := rl.NewColor(206, 145, 71, 255)
	rl.DrawEllipse(x, y+5, 14, 4, rl.NewColor(22, 16, 25, 115))
	rl.DrawRectangle(x-12, y-16, 24, 21, outline)
	rl.DrawRectangle(x-10, y-14, 20, 7, wood)
	rl.DrawRectangle(x-10, y-14, 20, 2, trim)
	rl.DrawRectangle(x-10, y-6, 20, 5, rl.NewColor(36, 24, 31, 255))
	rl.DrawRectangle(x-10, y, 20, 4, wood)
	rl.DrawRectangle(x-10, y-1, 20, 2, trim)
	rl.DrawRectangle(x-2, y, 4, 3, trim)
}
