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

	rl.DrawEllipse(x, y-15, 58, 24, shadow)
	rect(-45, -19, 90, 43, outline)
	rect(-43, -19, 86, 40, rl.NewColor(95, 55, 81, 255))
	rect(-40, -19, 80, 37, rl.NewColor(146, 79, 99, 255))
	rect(-38, 13, 76, 2, gold)
	for i := int32(-39); i < 41; i += 6 {
		rect(i, 20, 3, 5, gold)
	}

	// Timber frame.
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

func drawElevatedShopMat(center rl.Vector2) {
	left, top := int32(center.X)-36, int32(center.Y)-24
	rl.DrawRectangle(left, top, 72, 53, rl.NewColor(56, 35, 44, 255))
	rl.DrawRectangle(left+1, top+1, 70, 51, rl.NewColor(95, 55, 81, 255))
	rl.DrawRectangle(left+4, top+4, 64, 45, rl.NewColor(146, 79, 99, 255))
	gold := rl.NewColor(240, 190, 108, 255)
	rl.DrawRectangle(left+4, top+5, 64, 1, gold)
	rl.DrawRectangle(left+4, top+46, 64, 1, gold)
	for stitch := range int32(11) {
		rl.DrawRectangle(left+5+6*stitch, top+51, 2, 4, gold)
	}
}

func (g *game) drawElevatedShopStall(center rl.Vector2) {
	const (
		counterHeight   = 20
		frontPostOffset = 32
		frontPostY      = 7
		frontRoofHeight = 62
		backPostY       = -20
		backRoofHeight  = 68
	)
	outline := rl.NewColor(56, 35, 44, 255)
	woodDark := rl.NewColor(104, 57, 48, 255)
	wood := rl.NewColor(150, 88, 59, 255)
	woodLight := rl.NewColor(207, 142, 84, 255)
	gold := rl.NewColor(240, 190, 108, 255)
	teal := rl.NewColor(50, 124, 112, 255)
	shadow := rl.NewColor(29, 21, 36, 104)
	for _, side := range [...]float32{-1, 1} {
		post := dungeonPropFootprint(rl.NewVector2(center.X+side*29, center.Y+backPostY), 1.8, 1.8)
		drawDungeonBox(post, raiseShopFootprint(post, backRoofHeight), woodLight, outline, woodDark)
	}
	back := dungeonPropFootprint(rl.NewVector2(center.X, center.Y+backPostY), 29, 2)
	drawDungeonBox(back, raiseShopFootprint(back, 35), woodLight, outline, woodDark)

	merchant := rl.NewVector2(center.X, center.Y-2)
	drawDungeonMerchant(merchant, outline, gold, teal, shadow)
	counter := dungeonPropFootprint(rl.NewVector2(center.X, center.Y+12), 30, 7)
	counterTop := raiseShopFootprint(counter, counterHeight)
	drawDungeonBox(counter, counterTop, woodLight, woodDark, wood)
	for plank := 1; plank < 6; plank++ {
		seam := rl.Vector2Lerp(counter[3], counter[2], float32(plank)/6)
		rl.DrawLineEx(raiseShopPoint(seam, 1), raiseShopPoint(seam, counterHeight-3), 0.8, woodDark)
	}
	rl.DrawLineEx(counterTop[2], counterTop[3], 2, gold)
	rl.DrawLineEx(counter[2], counter[3], 1, outline)
	for _, side := range [...]float32{-1, 1} {
		post := rl.NewVector2(center.X+side*frontPostOffset, center.Y+frontPostY)
		base := dungeonPropFootprint(post, 2, 2)
		drawDungeonBox(base, raiseShopFootprint(base, frontRoofHeight), woodLight, woodDark, wood)

		hook := rl.NewVector2(post.X+side*1.5, post.Y+3)
		lamp := raiseShopPoint(hook, 40)
		rl.DrawLineEx(raiseShopPoint(hook, 51), lamp, 1.2, outline)
		rl.DrawCircleV(lamp, 10, rl.NewColor(255, 195, 91, 35))
		rl.DrawRectangle(int32(lamp.X)-3, int32(lamp.Y)-4, 6, 8, outline)
		rl.DrawRectangle(int32(lamp.X)-2, int32(lamp.Y)-3, 4, 6, gold)
		rl.DrawRectangle(int32(lamp.X)-1, int32(lamp.Y)-2, 1, 4, rl.NewColor(255, 226, 148, 255))
	}
	for index, item := range dungeonShopItems {
		stock := raiseShopPoint(rl.NewVector2(center.X+float32(index-1)*19, center.Y+12), counterHeight)
		rl.DrawEllipse(int32(stock.X), int32(stock.Y), 5, 1.5, woodDark)
		stock.Y -= 4
		if sprite, _ := combatItemArt(item); sprite >= 0 {
			g.drawCombatItemSprite(sprite, stock, 16, 0, rl.NewVector2(8, 8), false, rl.White)
		} else {
			drawDungeonShopWeapon(item, stock, 12, -24)
		}
	}

	backLeft := raiseShopPoint(rl.NewVector2(center.X-33, center.Y+backPostY-2), backRoofHeight)
	backRight := raiseShopPoint(rl.NewVector2(center.X+33, center.Y+backPostY-2), backRoofHeight)
	frontLeft := raiseShopPoint(rl.NewVector2(center.X-37, center.Y+frontPostY+2), frontRoofHeight)
	frontRight := raiseShopPoint(rl.NewVector2(center.X+37, center.Y+frontPostY+2), frontRoofHeight)
	drawShopCanopy(backLeft, backRight, frontLeft, frontRight, outline, woodLight)
}

func drawShopCanopy(backLeft, backRight, frontLeft, frontRight rl.Vector2, outline, trim rl.Color) {
	for stripe := range 8 {
		start, end := float32(stripe)/8, float32(stripe+1)/8
		rearA, rearB := rl.Vector2Lerp(backLeft, backRight, start), rl.Vector2Lerp(backLeft, backRight, end)
		frontA, frontB := rl.Vector2Lerp(frontLeft, frontRight, start), rl.Vector2Lerp(frontLeft, frontRight, end)
		canvas, lit, hem := rl.NewColor(65, 150, 128, 255), rl.NewColor(82, 166, 140, 255), rl.NewColor(43, 107, 96, 255)
		if stripe%2 == 1 {
			canvas, lit, hem = rl.NewColor(235, 185, 122, 255), rl.NewColor(249, 203, 143, 255), rl.NewColor(191, 131, 83, 255)
		}
		drawDungeonQuad(rearA, rearB, frontB, frontA, canvas)
		lightEndA := rl.Vector2Lerp(rearA, frontA, 0.33)
		lightEndB := rl.Vector2Lerp(rearB, frontB, 0.33)
		drawDungeonQuad(rearA, rearB, lightEndB, lightEndA, lit)
		width := frontB.X - frontA.X
		rl.DrawRectangleRec(rl.NewRectangle(frontA.X, frontA.Y, width, 4), hem)
		rl.DrawRectangleRec(rl.NewRectangle(frontA.X+1.3, frontA.Y+4, width-2.6, 1.5), hem)
	}
	rl.DrawLineEx(backLeft, backRight, 2, outline)
	rl.DrawLineEx(rl.NewVector2(backLeft.X+1, backLeft.Y+1.4), rl.NewVector2(backRight.X-1, backRight.Y+1.4), 1.2, trim)
	rl.DrawLineEx(backLeft, frontLeft, 1.2, outline)
	rl.DrawLineEx(backRight, frontRight, 1.2, outline)
	rl.DrawLineEx(frontLeft, frontRight, 0.7, rl.NewColor(251, 220, 167, 130))
}

func raiseShopPoint(point rl.Vector2, height float32) rl.Vector2 {
	elevated := raiseDungeonPoint(point, height)
	// This front-facing stall keeps its tall posts nearly vertical.
	elevated.X = point.X + (elevated.X-point.X)*0.18
	return elevated
}

func raiseShopFootprint(footprint [4]rl.Vector2, height float32) [4]rl.Vector2 {
	for index, point := range footprint {
		footprint[index] = raiseShopPoint(point, height)
	}
	return footprint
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
