package client

import (
	"fmt"
	"math"

	"game/internal/protocol"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var dungeonShopItems = [...]protocol.ItemKind{protocol.ItemHealingPotion, protocol.ItemSpear, protocol.ItemCrossbow}

func (g *game) nearbyDungeonFeature() (protocol.DungeonFeature, bool) {
	if g.dungeonFloor == nil || g.onlineState.Combat == nil || g.dungeonPlayerDown() {
		return protocol.DungeonFeature{}, false
	}
	player := protocol.Tile{Column: int(g.playerDest.X / tileSize), Row: int(g.playerDest.Y / tileSize)}
	for _, feature := range g.dungeonFloor.Features {
		if !g.dungeonFloor.Rooms[feature.Room].Contains(player) ||
			(feature.Kind == protocol.FeatureChest && g.onlineState.Combat.ChestOpened) {
			continue
		}
		center := tileCenter(feature.Tile.Column, feature.Tile.Row)
		dx, dy := center.X-g.playerDest.X, center.Y-g.playerDest.Y
		if dx*dx+dy*dy <= protocol.DungeonFeatureRange*protocol.DungeonFeatureRange {
			return feature, true
		}
	}
	return protocol.DungeonFeature{}, false
}

func (g *game) interactDungeonFeature() bool {
	feature, found := g.nearbyDungeonFeature()
	if !found || g.online == nil || !g.onlineState.RoomReady {
		return false
	}
	if feature.Kind == protocol.FeatureShop {
		g.dungeonShopOpen = true
	} else {
		g.online.OpenDungeonChest()
	}
	return true
}

func (g *game) drawDungeonFeaturePrompt() {
	feature, found := g.nearbyDungeonFeature()
	if !found || g.dungeonShopOpen {
		return
	}
	label := "[E] Open chest"
	if feature.Kind == protocol.FeatureShop {
		label = "[E] Shop"
	}
	center := tileCenter(feature.Tile.Column, feature.Tile.Row)
	center.Y -= 28
	screen := rl.GetWorldToScreen2D(center, g.camera)
	const size = 16
	width := rl.MeasureText(label, size) + 18
	x, y := int32(screen.X)-width/2, int32(screen.Y)-20
	drawCombatPanel(x, y, width, 23)
	rl.DrawText(label, x+9, y+4, size, rl.NewColor(250, 231, 195, 255))
}

func (g *game) handleDungeonShop() {
	feature, found := g.nearbyDungeonFeature()
	if !found || feature.Kind != protocol.FeatureShop || !g.onlineState.RoomReady ||
		rl.IsKeyPressed(rl.KeyEscape) || rl.IsKeyPressed(rl.KeyE) {
		g.dungeonShopOpen = false
		return
	}
	for i, item := range dungeonShopItems {
		row := dungeonShopRow(i)
		clicked := rl.IsMouseButtonPressed(rl.MouseButtonLeft) && rl.CheckCollisionPointRec(rl.GetMousePosition(), row)
		if !clicked && !rl.IsKeyPressed(rl.KeyOne+int32(i)) && !rl.IsKeyPressed(rl.KeyKp1+int32(i)) {
			continue
		}
		if g.canBuyDungeonShopItem(item) && g.online != nil {
			g.online.BuyDungeonItem(item)
		}
		return
	}
}

func (g *game) canBuyDungeonShopItem(item protocol.ItemKind) bool {
	combat := g.onlineState.Combat
	price := protocol.DungeonShopPrice(item)
	if combat == nil || price == 0 || combat.Coins < price {
		return false
	}
	slot := protocol.ShopLoadoutSlot(item)
	return slot < 0 || combat.ActiveLoadout()[slot] != item
}

func dungeonShopPanel() rl.Rectangle {
	width := float32(min(400, int(rl.GetScreenWidth())-24))
	const height = 240
	return rl.NewRectangle((float32(rl.GetScreenWidth())-width)/2, (float32(rl.GetScreenHeight())-height)/2, width, height)
}

func dungeonShopRow(index int) rl.Rectangle {
	panel := dungeonShopPanel()
	return rl.NewRectangle(panel.X+14, panel.Y+51+49*float32(index), panel.Width-28, 44)
}

func (g *game) drawDungeonShop() {
	panel := dungeonShopPanel()
	x, y, width := int32(panel.X), int32(panel.Y), int32(panel.Width)
	rl.DrawRectangle(0, 0, int32(rl.GetScreenWidth()), int32(rl.GetScreenHeight()), rl.NewColor(9, 8, 15, 150))
	drawCombatPanel(x, y, width, int32(panel.Height))
	bright := rl.NewColor(251, 233, 191, 255)
	rl.DrawText("Merchant", x+16, y+15, 21, bright)
	combat := g.onlineState.Combat
	if combat == nil {
		return
	}
	balance := fmt.Sprintf("%d coins", combat.Coins)
	rl.DrawText(balance, x+width-16-rl.MeasureText(balance, 16), y+17, 16, bright)
	for i, item := range dungeonShopItems {
		row := dungeonShopRow(i)
		ink := rl.NewColor(168, 160, 173, 255)
		fill := rl.NewColor(46, 42, 55, 255)
		if g.canBuyDungeonShopItem(item) {
			ink = bright
			if rl.CheckCollisionPointRec(rl.GetMousePosition(), row) {
				fill = rl.NewColor(72, 59, 61, 255)
			}
		}
		rl.DrawRectangleRec(row, fill)
		left, top := int32(row.X), int32(row.Y)
		rl.DrawText(fmt.Sprint(i+1), left+8, top+13, 16, ink)
		icon := rl.NewVector2(row.X+40, row.Y+22)
		sprite, name := combatItemArt(item)
		if sprite < 0 {
			drawDungeonShopWeapon(item, icon, 16, -25)
		} else {
			g.drawCombatItemSprite(sprite, icon, 30, 0, rl.NewVector2(15, 15), false, rl.White)
		}
		rl.DrawText(name, left+61, top+7, 17, ink)
		price := fmt.Sprintf("%d coins", protocol.DungeonShopPrice(item))
		if slot := protocol.ShopLoadoutSlot(item); slot >= 0 {
			rl.DrawText(fmt.Sprintf("Replaces slot %d", slot+1), left+61, top+26, 12, ink)
			if combat.ActiveLoadout()[slot] == item {
				price = "Equipped"
			}
		}
		rl.DrawText(price, left+int32(row.Width)-9-rl.MeasureText(price, 15), top+14, 15, ink)
	}
	rl.DrawText("E / Esc to close", x+16, y+208, 15, bright)
}

func (g *game) drawDungeonFeatures() {
	for _, feature := range g.dungeonFloor.Features {
		center := tileCenter(feature.Tile.Column, feature.Tile.Row)
		if feature.Kind == protocol.FeatureShop {
			drawDungeonMerchant(center)
		} else if g.onlineState.Combat == nil || !g.onlineState.Combat.ChestOpened {
			drawDungeonTreasure(center, false)
		}
	}
}

func drawDungeonMerchant(center rl.Vector2) {
	x, y := int32(center.X), int32(center.Y)
	rl.DrawEllipse(x, y+5, 17, 6, rl.NewColor(22, 16, 25, 115))
	rl.DrawRectangle(x-14, y-18, 28, 21, rl.NewColor(54, 41, 47, 255))
	rl.DrawRectangle(x-12, y-15, 24, 16, rl.NewColor(111, 71, 54, 255))
	rl.DrawRectangle(x-6, y-15, 12, 14, rl.NewColor(67, 109, 96, 255))
	rl.DrawRectangle(x-5, y-21, 10, 9, rl.NewColor(232, 173, 119, 255))
	rl.DrawRectangle(x-10, y-23, 20, 4, rl.NewColor(105, 179, 152, 255))
	rl.DrawRectangle(x-14, y-5, 28, 8, rl.NewColor(104, 57, 48, 255))
	rl.DrawRectangle(x-14, y-7, 28, 4, rl.NewColor(216, 168, 102, 255))
	drawDungeonCoin(rl.NewVector2(center.X+8, center.Y-7))
}

func drawDungeonTreasure(center rl.Vector2, mimic bool) {
	x, y := int32(center.X), int32(center.Y)+protocol.EnemySpriteBottomOffset-24
	outline := rl.NewColor(56, 32, 38, 255)
	wood := rl.NewColor(159, 93, 52, 255)
	trim := rl.NewColor(224, 172, 87, 255)
	rl.DrawRectangle(x-10, y, 20, 6, outline)
	rl.DrawRectangle(x-14, y+6, 28, 14, outline)
	rl.DrawRectangle(x-12, y+20, 24, 4, outline)
	rl.DrawRectangle(x-9, y+2, 18, 6, wood)
	rl.DrawRectangle(x-12, y+7, 24, 15, wood)
	rl.DrawRectangle(x-12, y+8, 24, 3, trim)
	if mimic {
		rl.DrawRectangle(x-10, y+11, 20, 8, rl.NewColor(47, 17, 24, 255))
		for i := int32(-8); i <= 8; i += 4 {
			rl.DrawRectangle(x+i, y+11, 2, 3, rl.NewColor(246, 232, 197, 255))
		}
		rl.DrawRectangle(x-6, y+5, 3, 3, rl.NewColor(254, 94, 92, 255))
		rl.DrawRectangle(x+3, y+5, 3, 3, rl.NewColor(254, 94, 92, 255))
	} else {
		rl.DrawRectangle(x-3, y+9, 6, 7, trim)
		rl.DrawPixel(x, y+12, outline)
	}
}

func drawDungeonShopWeapon(item protocol.ItemKind, center rl.Vector2, size, rotation float32) {
	const radians = math.Pi / 180
	sin, cos := math.Sincos(float64(rotation) * radians)
	direction := rl.NewVector2(float32(cos), float32(sin))
	scale := size / 18
	point := func(along, side float32) rl.Vector2 {
		return projectileOffset(center, direction, along*scale, side*scale)
	}
	wood := rl.NewColor(155, 97, 63, 255)
	steel := rl.NewColor(194, 215, 216, 255)
	switch item {
	case protocol.ItemSpear:
		rl.DrawLineEx(point(-12, 0), point(11, 0), 2.8*scale, wood)
		rl.DrawTriangle(point(16, 0), point(7, -3.2), point(7, 3.2), steel)
	case protocol.ItemCrossbow:
		rl.DrawLineEx(point(-8, 0), point(10, 0), 4.5*scale, wood)
		rl.DrawLineEx(point(1, -7), point(7, 0), 3*scale, steel)
		rl.DrawLineEx(point(7, 0), point(1, 7), 3*scale, steel)
		rl.DrawLineEx(point(1, -7), point(1, 7), 1.2*scale, wood)
	}
}
