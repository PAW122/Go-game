package client

import (
	"math"
	"strconv"

	"game/internal/protocol"
	"game/internal/ui"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (g *game) drawScene(remotePlayers []protocol.PlayerState) {
	if g.zone == protocol.WorldLobby {
		g.drawOcean()
	} else if g.dungeonFloor != nil {
		g.drawDungeonTerrain()
	}
	for _, layer := range g.world.Layers {
		for i, tile := range layer {
			if tile == "00" {
				continue
			}
			texture, size := g.grass, int32(tileSize)
			switch tile[0] {
			case 'c':
				texture, size = g.chest, frameSize
			case 'l':
				texture = g.lobbyTerrain
			}
			sprite, _ := strconv.Atoi(tile[1:])
			columns, rows := texture.Width/size, texture.Height/size
			if sprite < 1 || sprite > int(columns*rows) {
				continue
			}

			index := int32(sprite - 1)
			source := rl.NewRectangle(float32(index%columns*size), float32(index/columns*size), float32(size), float32(size))
			destination := rl.NewRectangle(float32(i%g.world.Width*tileSize), float32(i/g.world.Width*tileSize), tileSize, tileSize)
			rl.DrawTexturePro(texture, source, destination, rl.Vector2{}, 0, rl.White)
		}
	}

	g.drawStations()
	if g.dungeonFloor != nil {
		g.drawDungeonEnemies()
	}
	origin := rl.NewVector2(g.playerDest.Width/2, g.playerDest.Height/2)
	rl.DrawTexturePro(g.playerTexture, g.playerSrc, g.playerDest, origin, 0, rl.White)
	if g.zone == protocol.WorldPractice {
		g.drawItemInHand()
	}
	for _, state := range remotePlayers {
		if state.World != g.zone {
			continue
		}
		frame := protocol.AnimationFrame(g.networkClock(), state.AnimationStart, state.Moving)
		source := rl.NewRectangle(float32(frame*frameSize), float32(state.Direction*frameSize), frameSize, frameSize)
		destination := rl.NewRectangle(state.X, state.Y, g.playerDest.Width, g.playerDest.Height)
		rl.DrawTexturePro(g.playerTexture, source, destination, origin, 0, rl.White)
	}
}

func (g *game) drawOcean() {
	topLeft := rl.GetScreenToWorld2D(rl.Vector2{}, g.camera)
	bottomRight := rl.GetScreenToWorld2D(rl.NewVector2(screenWidth, screenHeight), g.camera)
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

func (g *game) drawStations() {
	for _, object := range g.stations() {
		point := tileCenter(object.column, object.row)
		texture := g.stationTexture(object)
		width, height := float32(texture.Width), float32(texture.Height)
		x, y := point.X-width/2, point.Y-height+6
		rl.DrawTextureRec(texture, rl.NewRectangle(0, 0, width, height), rl.NewVector2(x, y), rl.White)
		if object.page == ui.LobbyStart || g.zone == protocol.WorldPractice || g.dungeonFloor != nil {
			frame := float32(int(rl.GetTime()*9)%4) * 16
			source := rl.NewRectangle(256+frame, 144, 16, 16)
			rl.DrawTexturePro(g.portalEffect, source, rl.NewRectangle(point.X-14, y+18, 28, 28), rl.Vector2{}, 0, rl.White)
		}
	}
}

func (g *game) drawStationLabels() {
	active := g.nearbyStation()
	for index, object := range g.stations() {
		point := tileCenter(object.column, object.row)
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

func (g *game) drawItemInHand() {
	axe, err := g.assets.GetAssetObj("items_basic_axe_obj")
	if err != nil {
		return
	}

	destination := rl.NewRectangle(g.playerDest.X-10, g.playerDest.Y+5, 24, 24)
	center := rl.GetWorldToScreen2D(rl.NewVector2(g.playerDest.X, g.playerDest.Y), g.camera)
	dx := float64(rl.GetMouseX()) - float64(center.X)
	dy := float64(rl.GetMouseY()) - float64(center.Y)
	axe.Rotation.RotationValue = float32(math.Atan2(dy, dx)*180/math.Pi) + 100
	axe.Rotation.RotationOrigin.X = destination.Width / 2
	axe.Rotation.RotationOrigin.Y = destination.Height / 2
	axe.DrawTextureFromData_Idle(destination)
}
