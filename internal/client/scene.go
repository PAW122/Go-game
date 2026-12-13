package client

import (
	"cmp"
	"math"
	"slices"

	"game/internal/protocol"
	"game/internal/ui"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (g *game) drawScene(remotePlayers []protocol.PlayerState) {
	if g.dungeonFloor != nil {
		g.drawElevatedDungeonTerrain()
		g.drawDungeonObstacles()
		g.drawDungeonSpellGround()
		if g.settings.ShowEnemyPaths {
			g.drawDungeonEnemyPaths()
		}
		g.drawDungeonAttacks()
		g.drawElevatedDungeonObjects(remotePlayers)
		g.drawDungeonProjectiles()
		g.drawDungeonSpellAirborne()
		return
	}
	g.drawElevatedOverworld(remotePlayers)
}

type elevatedSceneObject struct {
	depth float32
	draw  func()
}

func drawElevatedSceneObjects(objects []elevatedSceneObject) {
	slices.SortStableFunc(objects, func(a, b elevatedSceneObject) int {
		return cmp.Compare(a.depth, b.depth)
	})
	for _, object := range objects {
		object.draw()
	}
}

func (g *game) drawOcean() {
	topLeft := rl.GetScreenToWorld2D(rl.Vector2{}, g.camera)
	bottomRight := rl.GetScreenToWorld2D(rl.NewVector2(float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())), g.camera)
	firstColumn := int(math.Floor(float64(topLeft.X / tileSize)))
	firstRow := int(math.Floor(float64(topLeft.Y / tileSize)))
	lastColumn, lastRow := int(bottomRight.X/tileSize), int(bottomRight.Y/tileSize)
	for row := firstRow; row <= lastRow; row++ {
		for column := firstColumn; column <= lastColumn; column++ {
			if row >= 0 && row < g.world.Height && column >= 0 && column < g.world.Width {
				continue
			}
			tile := float32((uint32(column)*31+uint32(row)*17)%3) * tileSize
			source := rl.NewRectangle(tile, 0, tileSize, tileSize)
			rl.DrawTextureRec(g.lobbyTerrain, source, rl.NewVector2(float32(column*tileSize), float32(row*tileSize)), rl.White)
		}
	}
}

func (g *game) stationTexture(object station) rl.Texture2D {
	switch object.page {
	case ui.LobbyMailbox:
		return g.mailbox
	case ui.LobbyInvite:
		return g.inviteDoor
	default:
		return g.portal
	}
}

const stationPlinthHeight = 7

func (g *game) drawStation(object station) {
	point := tileCenter(object.column, object.row)
	texture := g.stationTexture(object)
	width, height := float32(texture.Width), float32(texture.Height)
	halfWidth := width * 0.41
	base := dungeonPropFootprint(point, halfWidth, 7)
	rl.DrawEllipse(int32(point.X+3), int32(point.Y+4), halfWidth+7, 8, rl.NewColor(24, 21, 33, 100))
	top, side, front := rl.NewColor(114, 110, 125, 255), rl.NewColor(58, 52, 68, 255), rl.NewColor(81, 75, 91, 255)
	if object.page == ui.LobbyMailbox {
		top, side, front = rl.NewColor(157, 114, 73, 255), rl.NewColor(84, 55, 43, 255), rl.NewColor(112, 75, 51, 255)
	}
	drawDungeonBox(base, raiseDungeonFootprint(base, stationPlinthHeight), top, side, front)
	anchor := raiseDungeonPoint(point, stationPlinthHeight)
	x, y := anchor.X-width/2, anchor.Y-height+6
	rl.DrawTextureRec(texture, rl.NewRectangle(0, 0, width, height), rl.NewVector2(x, y), rl.White)
	if object.page == ui.LobbyStart || g.zone == protocol.WorldPractice || g.dungeonFloor != nil {
		now := g.networkClock()
		if g.dungeonFloor != nil {
			now = g.dungeonClock()
		}
		frame := float32(now/111%4) * 16
		source := rl.NewRectangle(256+frame, 144, 16, 16)
		rl.DrawTexturePro(g.portalEffect, source, rl.NewRectangle(anchor.X-14, y+18, 28, 28), rl.Vector2{}, 0, rl.White)
	}
}

func (g *game) drawStationLabels() {
	active := g.nearbyStation()
	for index, object := range g.stations() {
		point := raiseDungeonPoint(tileCenter(object.column, object.row), stationPlinthHeight)
		point.Y -= float32(g.stationTexture(object).Height) + 2
		screen := rl.GetWorldToScreen2D(point, g.camera)
		label, ink := object.label, rl.RayWhite
		if index == active {
			label = "[E] " + label
			ink = rl.NewColor(255, 227, 151, 255)
		}
		const size, margin = 20, 10
		width := rl.MeasureText(label, size)
		x, y := int32(screen.X)-width/2, int32(screen.Y)-size
		rl.DrawRectangle(x-margin, y-5, width+2*margin, size+10, rl.NewColor(18, 30, 36, 235))
		rl.DrawText(label, x, y, size, ink)
	}
}
