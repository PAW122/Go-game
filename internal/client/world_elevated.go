package client

import (
	"strconv"

	"game/internal/protocol"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (g *game) drawElevatedOverworld(remotePlayers []protocol.PlayerState) {
	if g.zone == protocol.WorldLobby {
		g.drawOcean()
	}
	if len(g.world.Layers) != 0 {
		for index, tile := range g.world.Layers[0] {
			if tile != "00" {
				g.drawMapTile(tile[0], mapSprite(tile), g.mapTilePoint(index))
			}
		}
		if g.zone == protocol.WorldLobby {
			g.drawLobbyDock(g.world.Layers[0])
		}
	}

	var objects []elevatedSceneObject
	for layerIndex, layer := range g.world.Layers {
		if layerIndex == 0 {
			continue
		}
		for index, tile := range layer {
			if tile == "00" {
				continue
			}
			point := g.mapTilePoint(index)
			sprite := mapSprite(tile)
			depth := point.Y + tileSize
			if g.zone == protocol.WorldLobby && tile[0] == 'l' {
				depth = drawLobbyDecorationGround(point, sprite)
			}
			objects = append(objects, elevatedSceneObject{depth, func() { g.drawMapTile(tile[0], sprite, point) }})
		}
	}
	if g.zone == protocol.WorldPractice {
		objects = g.addPracticeFence(objects)
	}
	for _, object := range g.stations() {
		point := tileCenter(object.column, object.row)
		objects = append(objects, elevatedSceneObject{point.Y, func() { g.drawStation(object) }})
	}
	now := g.networkClock()
	local := rl.NewVector2(g.playerDest.X, g.playerDest.Y)
	objects = append(objects, elevatedSceneObject{local.Y, func() { g.drawElevatedLocalPlayer(local, now) }})
	for _, player := range remotePlayers {
		if player.World == g.zone {
			point := rl.NewVector2(player.X, player.Y)
			objects = append(objects, elevatedSceneObject{point.Y, func() { g.drawElevatedRemotePlayer(point, player, now) }})
		}
	}
	drawElevatedSceneObjects(objects)
}

func mapSprite(tile string) int {
	sprite, _ := strconv.Atoi(tile[1:])
	return sprite
}

func (g *game) mapTilePoint(index int) rl.Vector2 {
	return rl.NewVector2(float32(index%g.world.Width*tileSize), float32(index/g.world.Width*tileSize))
}

func (g *game) drawMapTile(kind byte, sprite int, point rl.Vector2) {
	texture, size := g.grass, int32(tileSize)
	switch kind {
	case 'c':
		texture, size = g.chest, frameSize
	case 'l':
		texture = g.lobbyTerrain
	}
	columns, rows := texture.Width/size, texture.Height/size
	if sprite < 1 || sprite > int(columns*rows) {
		return
	}
	index := int32(sprite - 1)
	source := rl.NewRectangle(float32(index%columns*size), float32(index/columns*size), float32(size), float32(size))
	destination := rl.NewRectangle(point.X, point.Y, tileSize, tileSize)
	rl.DrawTexturePro(texture, source, destination, rl.Vector2{}, 0, rl.White)
}

func drawLobbyDecorationGround(point rl.Vector2, sprite int) float32 {
	const firstTreeTop, secondTreeTop = 68, 72
	const firstTreeBase, secondTreeBase = 70, 74
	switch sprite {
	case firstTreeTop, firstTreeTop + 1, secondTreeTop, secondTreeTop + 1:
		// The two atlas rows of each tree share the depth of its trunk.
		return point.Y + 2*tileSize - 2
	case firstTreeBase, secondTreeBase:
		rl.DrawEllipse(int32(point.X+tileSize+3), int32(point.Y+tileSize-2), 14, 4, rl.NewColor(48, 69, 51, 125))
	case 76, 77, 78, 79, 80, 81:
		rl.DrawEllipse(int32(point.X+tileSize/2+2), int32(point.Y+tileSize-2), 6, 2.8, rl.NewColor(48, 69, 51, 105))
	}
	return point.Y + tileSize - 2
}

func (g *game) drawLobbyDock(layer []string) {
	wood := rl.NewColor(104, 64, 46, 255)
	dark := rl.NewColor(72, 48, 43, 255)
	for index, tile := range layer {
		if tile < "l59" || tile > "l67" {
			continue
		}
		point := g.mapTilePoint(index)
		southEast := rl.NewVector2(point.X+tileSize, point.Y+tileSize)
		baseEnd := raiseDungeonPoint(southEast, -9)
		if tile >= "l65" {
			southWest := rl.NewVector2(point.X, point.Y+tileSize)
			drawDungeonQuad(southWest, southEast, baseEnd, raiseDungeonPoint(southWest, -9), wood)
			rl.DrawLineEx(raiseDungeonPoint(southWest, -7), raiseDungeonPoint(southEast, -7), 1.3, dark)
		}
		if tile == "l61" || tile == "l64" || tile == "l67" {
			northEast := rl.NewVector2(point.X+tileSize, point.Y)
			drawDungeonQuad(northEast, southEast, baseEnd, raiseDungeonPoint(northEast, -9), dark)
		}
		if tile == "l65" || tile == "l67" {
			post := rl.NewVector2(point.X+tileSize/2, point.Y+tileSize)
			rl.DrawLineEx(raiseDungeonPoint(post, -2), raiseDungeonPoint(post, -16), 4, dark)
			rl.DrawLineEx(raiseDungeonPoint(post, -3), raiseDungeonPoint(post, -15), 1.4, wood)
		}
	}
}

func (g *game) addPracticeFence(objects []elevatedSceneObject) []elevatedSceneObject {
	for row := 0; row < g.world.Height; row++ {
		for column := 0; column < g.world.Width; column++ {
			if g.world.Walkable(column, row) {
				continue
			}
			horizontal := g.world.Walkable(column, row-1)
			vertical := g.world.Walkable(column-1, row) || g.world.Walkable(column+1, row)
			if horizontal || vertical {
				position := tileCenter(column, row)
				objects = append(objects, elevatedSceneObject{position.Y, func() { drawPracticeFenceRail(position, horizontal) }})
			}
		}
	}
	return objects
}

func drawPracticeFenceRail(position rl.Vector2, horizontal bool) {
	const railHeight = 12
	top, side, front := rl.NewColor(209, 157, 98, 255), rl.NewColor(115, 77, 56, 255), rl.NewColor(159, 107, 71, 255)
	halfWidth, halfDepth := float32(1.7), float32(tileSize)/2
	if horizontal {
		halfWidth, halfDepth = halfDepth, halfWidth
	}
	rail := dungeonPropFootprint(position, halfWidth, halfDepth)
	rl.DrawEllipse(int32(position.X+3), int32(position.Y+2), halfWidth+2, halfDepth+1, rl.NewColor(52, 72, 41, 90))
	drawDungeonBox(raiseDungeonFootprint(rail, railHeight-5), raiseDungeonFootprint(rail, railHeight), top, side, front)
	post := dungeonPropFootprint(position, 2.2, 2.2)
	drawDungeonBox(post, raiseDungeonFootprint(post, railHeight+2), top, side, front)
}
