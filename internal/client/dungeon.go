package client

import (
	"context"
	"fmt"
	"time"

	"game/internal/gameclient"
	"game/internal/protocol"
	"game/internal/worldmap"
	"game/server"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (g *game) startDungeon() {
	if !g.dungeonEntryUntil.IsZero() {
		return
	}
	if !g.onlineState.Online && g.onlineState.Room == "" {
		lobby, err := server.StartLobby(context.Background())
		if err != nil {
			g.lobbyStatus = "Could not start the local dungeon server. Try again."
			return
		}
		g.connect(gameclient.OnlineAddress{Host: server.LobbyHost(), Port: lobby.Port, Password: lobby.Password})
		g.localLobby = lobby
	}
	g.waitingToEnterDungeon = true
	g.dungeonEntryUntil = time.Now().Add(5 * time.Second)
}

func (g *game) updateDungeonEntry(previous gameclient.OnlineSnapshot) {
	if g.dungeonEntryUntil.IsZero() {
		return
	}
	switch {
	case g.dungeonFloor != nil:
		g.finishDungeonEntry("")
	case g.onlineState.CommandErrorVersion != previous.CommandErrorVersion && !g.waitingToEnterDungeon:
		g.finishDungeonEntry(g.onlineState.CommandError)
	case time.Now().After(g.dungeonEntryUntil):
		g.finishDungeonEntry("The dungeon server did not respond. Try again.")
	case g.waitingToEnterDungeon && g.onlineState.RoomReady:
		if g.online.EnterDungeon() {
			g.waitingToEnterDungeon = false
		}
	}
}

func (g *game) finishDungeonEntry(status string) {
	g.waitingToEnterDungeon = false
	g.dungeonEntryUntil = time.Time{}
	g.lobbyStatus = status
	if status != "" && !g.lobbyMenu.IsOpen() {
		g.notify(status)
	}
}

func (g *game) requestNextDungeonFloor() {
	if g.onlineState.Host != g.onlineState.ID {
		g.notify("The host opens the portal to the next floor.")
		return
	}
	if g.online == nil || !g.online.NextDungeon() {
		g.notify("Waiting for the dungeon server. Try again.")
	}
}

func (g *game) enterDungeon(zone string, floor *protocol.DungeonFloor) {
	world := worldmap.Map{Width: floor.Width, Height: floor.Height, Collision: make([]string, len(floor.Tiles))}
	for index := range len(floor.Tiles) {
		world.Collision[index] = "#"
		if floor.Tiles[index] == '.' {
			world.Collision[index] = "@"
		}
	}
	spawn := floor.Spawn
	slot := (g.spawnSlot() + 4) % 9
	column, row := spawn.Column+slot%3-1, spawn.Row+slot/3-1
	if world.Walkable(column, row) {
		spawn = protocol.Tile{Column: column, Row: row}
	}
	g.dungeonFloor = floor
	g.enterScene(zone, world, tileCenter(spawn.Column, spawn.Row))
}

func (g *game) drawDungeonTerrain() {
	topLeft := rl.GetScreenToWorld2D(rl.Vector2{}, g.camera)
	bottomRight := rl.GetScreenToWorld2D(rl.NewVector2(float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())), g.camera)
	firstColumn, firstRow := max(0, int(topLeft.X/tileSize)), max(0, int(topLeft.Y/tileSize))
	lastColumn := min(g.world.Width-1, int(bottomRight.X/tileSize))
	lastRow := min(g.world.Height-1, int(bottomRight.Y/tileSize))

	floorColors := [...]rl.Color{
		rl.NewColor(88, 82, 102, 255), rl.NewColor(94, 88, 107, 255),
		rl.NewColor(98, 91, 110, 255), rl.NewColor(90, 85, 104, 255),
	}
	grout := rl.NewColor(77, 70, 88, 255)
	shadow := rl.NewColor(56, 49, 68, 255)
	wall := rl.NewColor(53, 48, 67, 255)
	wallTop := rl.NewColor(122, 113, 137, 255)
	for row := firstRow; row <= lastRow; row++ {
		for column := firstColumn; column <= lastColumn; column++ {
			x, y := int32(column*tileSize), int32(row*tileSize)
			if g.world.Walkable(column, row) {
				variation := uint64(g.dungeonFloor.Seed) ^ (uint64(column) * 73856093) ^ (uint64(row) * 19349663)
				rl.DrawRectangle(x, y, tileSize, tileSize, floorColors[variation%4])
				rl.DrawRectangle(x, y+tileSize-1, tileSize, 1, grout)
				rl.DrawRectangle(x+tileSize-1, y, 1, tileSize, grout)
				if !g.world.Walkable(column, row-1) {
					rl.DrawRectangle(x, y, tileSize, 4, shadow)
				}
			} else if g.world.Walkable(column, row+1) || g.world.Walkable(column, row-1) ||
				g.world.Walkable(column-1, row) || g.world.Walkable(column+1, row) {
				rl.DrawRectangle(x, y, tileSize, tileSize, wall)
				rl.DrawRectangle(x, y+3, tileSize, 3, wallTop)
			}
		}
	}
}

func (g *game) drawDungeonLevel() {
	if g.dungeonFloor == nil {
		return
	}
	label := fmt.Sprintf("Dungeon floor %d", g.dungeonFloor.Level)
	x := int32(rl.GetScreenWidth()) - rl.MeasureText(label, 20) - 22
	rl.DrawText(label, x, 20, 20, rl.RayWhite)
}
