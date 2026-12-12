package client

import (
	"game/internal/protocol"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (g *game) drawDungeonShopStall(center rl.Vector2) {
	x, y := int32(center.X), int32(center.Y)
	rect := func(dx, dy, width, height int32, color rl.Color) {
		rl.DrawRectangle(x+dx, y+dy, width, height, color)
	}
	outline := rl.NewColor(56, 35, 44, 255)
	woodDark := rl.NewColor(104, 57, 48, 255)
	wood := rl.NewColor(150, 88, 59, 255)
	woodLight := rl.NewColor(207, 142, 84, 255)
	gold := rl.NewColor(240, 190, 108, 255)
	teal := rl.NewColor(50, 124, 112, 255)
	shadow := rl.NewColor(29, 21, 36, 104)

	// Woven mat and the stall's timber frame.
	rl.DrawEllipse(x, y-15, 58, 24, shadow)
	rect(-45, -19, 90, 43, outline)
	rect(-43, -19, 86, 40, rl.NewColor(95, 55, 81, 255))
	rect(-40, -19, 80, 37, rl.NewColor(146, 79, 99, 255))
	rect(-38, 13, 76, 2, gold)
	for i := int32(-39); i < 41; i += 6 {
		rect(i, 20, 3, 5, gold)
	}
	rect(-44, -58, 88, 40, outline)
	rect(-39, -55, 78, 35, woodDark)
	rect(-39, -51, 78, 15, rl.NewColor(79, 47, 49, 255))
	for _, post := range [...]int32{-45, 37} {
		rect(post, -59, 8, 49, outline)
		rect(post+2, -57, 4, 45, wood)
		rect(post+2, -57, 1, 45, woodLight)
	}

	// Lamps hang under the canopy, outside the display counter.
	for _, lamp := range [...]int32{-48, 48} {
		rl.DrawCircle(x+lamp, y-32, 13, rl.NewColor(255, 195, 91, 28))
		rect(lamp-1, -48, 2, 11, outline)
		rect(lamp-4, -38, 8, 11, outline)
		rect(lamp-3, -36, 6, 7, gold)
		rect(lamp-1, -35, 2, 4, rl.NewColor(255, 235, 162, 255))
	}

	// The stock on the counter matches the three trade offers.
	rect(-44, -29, 88, 19, outline)
	rect(-42, -28, 84, 15, wood)
	rect(-46, -31, 92, 7, woodLight)
	rect(-46, -25, 92, 2, woodDark)
	for i := int32(-37); i < 42; i += 12 {
		rect(i, -22, 1, 8, woodDark)
	}
	for i, item := range dungeonShopItems {
		stockX := center.X + float32(i-1)*25
		rl.DrawEllipse(int32(stockX), y-28, 8, 2, woodDark)
		icon := rl.NewVector2(stockX, center.Y-35)
		if item == protocol.ItemHealingPotion {
			sprite, _ := combatItemArt(item)
			g.drawCombatItemSprite(sprite, icon, 23, 0, rl.NewVector2(11.5, 11.5), false, rl.White)
		} else {
			drawDungeonShopWeapon(item, icon, 16, -24)
		}
	}
	for _, crate := range [...]int32{-49, 36} {
		rect(crate, -17, 14, 14, outline)
		rect(crate+2, -15, 10, 10, wood)
		rect(crate+2, -14, 10, 2, woodLight)
		rl.DrawLine(x+crate+3, y-6, x+crate+11, y-13, woodLight)
	}

	// Striped canvas, with stepped edges and scalloped valances.
	rect(-43, -77, 86, 4, outline)
	rect(-48, -73, 96, 7, outline)
	rect(-51, -66, 102, 19, outline)
	for i := range int32(8) {
		left := -48 + i*12
		canopy, ridge, hem := teal, rl.NewColor(94, 171, 146, 255), rl.NewColor(37, 91, 86, 255)
		if i%2 == 1 {
			canopy, ridge, hem = rl.NewColor(230, 187, 131, 255), rl.NewColor(249, 216, 159, 255), rl.NewColor(173, 120, 83, 255)
		}
		rect(left, -70, 12, 16, canopy)
		rect(left+1, -70, 11, 3, ridge)
		rect(left, -54, 12, 5, hem)
		rect(left+2, -49, 8, 3, hem)
	}
	rect(-42, -76, 84, 5, wood)
	rect(-41, -75, 82, 2, woodLight)

	drawDungeonMerchant(center, outline, gold, teal, shadow)
}

func drawDungeonMerchant(center rl.Vector2, outline, gold, teal, shadow rl.Color) {
	x, y := int32(center.X), int32(center.Y)
	rl.DrawEllipse(x, y+5, 11, 4, shadow)
	rl.DrawRectangle(x-7, y, 5, 6, outline)
	rl.DrawRectangle(x+2, y, 5, 6, outline)
	rl.DrawRectangle(x-10, y-13, 20, 16, outline)
	rl.DrawRectangle(x-8, y-12, 16, 13, teal)
	rl.DrawRectangle(x-7, y-5, 14, 3, rl.NewColor(72, 49, 47, 255))
	rl.DrawRectangle(x-1, y-6, 3, 4, gold)
	rl.DrawRectangle(x-7, y-24, 14, 13, outline)
	rl.DrawRectangle(x-6, y-22, 12, 9, rl.NewColor(223, 163, 114, 255))
	rl.DrawRectangle(x-5, y-15, 10, 3, rl.NewColor(219, 205, 182, 255))
	rl.DrawPixel(x-3, y-18, outline)
	rl.DrawPixel(x+3, y-18, outline)
	rl.DrawRectangle(x-6, y-27, 12, 5, teal)
	rl.DrawRectangle(x-10, y-24, 20, 3, outline)
	rl.DrawRectangle(x-9, y-24, 18, 2, gold)
	rl.DrawRectangle(x+7, y-8, 3, 4, rl.NewColor(223, 163, 114, 255))
}
