package client

import (
	"game/internal/protocol"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (g *game) drawElevatedDungeonObjects(remotePlayers []protocol.PlayerState) {
	now := g.dungeonClock()
	topLeft, bottomRight := g.dungeonViewport()
	visible := func(position rl.Vector2) bool {
		return position.X >= topLeft.X && position.X <= bottomRight.X &&
			position.Y >= topLeft.Y && position.Y <= bottomRight.Y
	}
	var objects []elevatedSceneObject
	add := func(position rl.Vector2, draw func()) {
		objects = append(objects, elevatedSceneObject{position.Y, draw})
	}
	gateMasonry := &dungeonSlate
	if g.dungeonFloor.Layout == protocol.DungeonLayoutCastle {
		gateMasonry = &castleLimestone
	}
	for _, gate := range g.dungeonGates {
		if !gate.visible(topLeft, bottomRight) {
			continue
		}
		closed := g.dungeonDoorClosed(gate.room)
		gate.drawThreshold(closed)
		left, right := float32(-3), gate.width()+3
		add(gate.point(left, 0), func() { gate.drawJamb(left, gateMasonry) })
		add(gate.point(gate.width()/2, 0), func() { gate.drawPortcullis(closed) })
		add(gate.point(right, 0), func() { gate.drawJamb(right, gateMasonry) })
	}
	for index, tile := range g.dungeonFloor.Crates {
		position := tileCenter(tile.Column, tile.Row)
		if hp := g.dungeonCrateHP(index); hp > 0 && visible(position) {
			add(position, func() { drawElevatedDungeonCrate(position, hp) })
		}
	}
	for _, feature := range g.dungeonFloor.Features {
		position := tileCenter(feature.Tile.Column, feature.Tile.Row)
		if !visible(position) {
			continue
		}
		if feature.Kind == protocol.FeatureShop {
			drawElevatedShopMat(position)
		}
		add(position, func() { g.drawDungeonFeature(feature, position) })
	}
	for _, object := range g.stations() {
		position := tileCenter(object.column, object.row)
		if visible(position) {
			add(position, func() { g.drawStation(object) })
		}
	}
	if combat := g.onlineState.Combat; combat != nil {
		for _, coin := range combat.CoinDrops {
			position := rl.NewVector2(coin.X, coin.Y)
			if visible(position) {
				add(position, func() { g.drawDungeonGroundCoin(coin, now) })
			}
		}
		for _, drop := range combat.ItemDrops {
			position, height := g.dungeonItemDropPose(drop, now)
			if visible(position) {
				add(position, func() { g.drawDungeonItemDrop(drop.Item, position, height) })
			}
		}
	}
	levelLabel := g.dungeonEnemyLevelLabel()
	for index := range g.dungeonFloor.Enemies {
		enemy := g.dungeonEnemyVisual(index)
		if enemy.hp == 0 {
			continue
		}
		g.drawDungeonEnemyLaser(enemy, now)
		if visible(enemy.position) {
			g.drawDungeonEnemyMelee(enemy, now)
			add(enemy.position, func() { g.drawDungeonEnemy(index, enemy, now, levelLabel) })
		}
	}
	local := rl.NewVector2(g.playerDest.X, g.playerDest.Y)
	add(local, func() { g.drawElevatedLocalPlayer(local, now) })
	for _, player := range remotePlayers {
		position := rl.NewVector2(player.X, player.Y)
		if player.World != g.zone || !visible(position) {
			continue
		}
		add(position, func() { g.drawElevatedRemotePlayer(position, player, now) })
	}
	// Equal ground rows keep the order of props, loot, enemies and players.
	drawElevatedSceneObjects(objects)
}

func (g *game) drawElevatedLocalPlayer(position rl.Vector2, now int64) {
	if g.dungeonPlayerDown() {
		drawElevatedDungeonGhost(position, now)
		return
	}
	pose := g.dungeonPlayerHitPose(g.onlineState.ID, now)
	g.drawElevatedPlayerSprite(position, g.playerSrc, pose)
	hand := rl.Vector2Add(position, pose.offset)
	if g.dungeonFloor != nil {
		if !g.drawPlayerWeaponAction(g.onlineState.ID, hand, g.direction, now) {
			g.drawHeldItemAt(g.onlineState.Combat.ActiveLoadout()[g.hotbarSlot], hand)
		}
	} else if g.zone == protocol.WorldPractice {
		g.drawHeldItemAt(protocol.ItemAxe, hand)
	}
}

func (g *game) drawElevatedRemotePlayer(position rl.Vector2, state protocol.PlayerState, now int64) {
	if state.Ghost {
		drawElevatedDungeonGhost(position, now)
		return
	}
	frame := protocol.AnimationFrame(g.networkClock(), state.AnimationStart, state.Moving)
	direction := min(max(0, state.Direction), 3)
	source := rl.NewRectangle(float32(frame*frameSize), float32(direction*frameSize), frameSize, frameSize)
	pose := g.dungeonPlayerHitPose(state.ID, now)
	g.drawElevatedPlayerSprite(position, source, pose)
	if g.dungeonFloor != nil {
		g.drawPlayerWeaponAction(state.ID, rl.Vector2Add(position, pose.offset), state.Direction, now)
	}
}

func (g *game) drawElevatedPlayerSprite(anchor rl.Vector2, source rl.Rectangle, pose dungeonActorPose) {
	rl.DrawEllipse(int32(anchor.X), int32(anchor.Y), 11, 3.8, rl.NewColor(22, 18, 30, 130))
	width, height := g.playerDest.Width, g.playerDest.Height
	destination := rl.NewRectangle(anchor.X+pose.offset.X, anchor.Y+pose.offset.Y, width, height)
	// Each 48-pixel frame has transparent padding below the feet.
	origin := rl.NewVector2(width/2, height*32/frameSize)
	rl.DrawTexturePro(g.playerTexture, source, destination, origin, pose.rotation, pose.tint)
}

func drawElevatedDungeonGhost(anchor rl.Vector2, now int64) {
	anchor.Y -= 9
	drawDungeonGhost(anchor, now)
}

func dungeonPropFootprint(center rl.Vector2, halfWidth, halfDepth float32) [4]rl.Vector2 {
	return [4]rl.Vector2{
		rl.NewVector2(center.X-halfWidth, center.Y-halfDepth),
		rl.NewVector2(center.X+halfWidth, center.Y-halfDepth),
		rl.NewVector2(center.X+halfWidth, center.Y+halfDepth),
		rl.NewVector2(center.X-halfWidth, center.Y+halfDepth),
	}
}

func raiseDungeonFootprint(footprint [4]rl.Vector2, height float32) [4]rl.Vector2 {
	for index, point := range footprint {
		footprint[index] = raiseDungeonPoint(point, height)
	}
	return footprint
}

func drawDungeonBox(base, top [4]rl.Vector2, lid, right, front rl.Color) {
	drawDungeonQuad(base[1], base[2], top[2], top[1], right)
	drawDungeonQuad(base[2], base[3], top[3], top[2], front)
	drawDungeonQuad(top[0], top[1], top[2], top[3], lid)
}
