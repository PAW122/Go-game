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
	spawn := dungeonSpawnTile(floor, g.spawnSlot())
	if g.dungeonFloor == nil {
		g.hotbarSlot = 0
	}
	g.dungeonFloor = floor
	g.dungeonCrateIndex = nil
	if len(floor.Crates) != 0 {
		g.dungeonCrateIndex = make([]int, len(floor.Tiles))
		for i, tile := range floor.Crates {
			g.dungeonCrateIndex[tile.Row*floor.Width+tile.Column] = i + 1
		}
	}
	g.dungeonDoorIndex = nil
	if len(floor.Doors) != 0 {
		g.dungeonDoorIndex = make([]int, len(floor.Tiles))
		for i, door := range floor.Doors {
			g.dungeonDoorIndex[door.Tile.Row*floor.Width+door.Tile.Column] = i + 1
		}
	}
	g.nextItemUse = time.Time{}
	g.playerHurtUntil = time.Time{}
	g.dungeonMap.reset(floor)
	g.dungeonMap.discover(floor, spawn)
	g.enterScene(zone, world, tileCenter(spawn.Column, spawn.Row))
}

func dungeonSpawnTile(floor *protocol.DungeonFloor, slot int) protocol.Tile {
	spaced := []protocol.Tile{floor.Spawn}
	var nearby []protocol.Tile
	// Generated floors reserve a 9×9 area. Prefer two-tile gaps between
	// players, then use the intervening tiles if the party is larger.
	for radius := 1; radius <= 4; radius++ {
		for row := -radius; row <= radius; row++ {
			for column := -radius; column <= radius; column++ {
				if max(column, -column, row, -row) != radius {
					continue
				}
				tile := protocol.Tile{Column: floor.Spawn.Column + column, Row: floor.Spawn.Row + row}
				if !floor.Walkable(tile) || tile == floor.Exit {
					continue
				}
				if column%2 == 0 && row%2 == 0 {
					spaced = append(spaced, tile)
				} else {
					nearby = append(nearby, tile)
				}
			}
		}
	}
	positions := append(spaced, nearby...)
	return positions[slot%len(positions)]
}

func (g *game) dungeonViewport() (rl.Vector2, rl.Vector2) {
	return rl.GetScreenToWorld2D(rl.Vector2{}, g.camera),
		rl.GetScreenToWorld2D(rl.NewVector2(float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())), g.camera)
}

func (g *game) drawDungeonTerrain() {
	topLeft, bottomRight := g.dungeonViewport()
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
	castle := g.dungeonFloor.Layout == protocol.DungeonLayoutCastle
	if castle {
		floorColors = [...]rl.Color{
			rl.NewColor(91, 100, 91, 255), rl.NewColor(96, 106, 98, 255),
			rl.NewColor(103, 109, 97, 255), rl.NewColor(99, 105, 99, 255),
		}
		grout = rl.NewColor(72, 81, 75, 255)
		shadow = rl.NewColor(49, 58, 52, 255)
		wall = rl.NewColor(60, 69, 64, 255)
		wallTop = rl.NewColor(125, 134, 117, 255)
	}
	for row := firstRow; row <= lastRow; row++ {
		for column := firstColumn; column <= lastColumn; column++ {
			x, y := int32(column*tileSize), int32(row*tileSize)
			if g.world.Walkable(column, row) {
				stoneColumn, verticalJoint := column, true
				if castle {
					// Castle flagstones span two tiles and stagger on every row.
					stoneColumn = (column + row%2) / 2
					verticalJoint = (column+row%2)%2 == 1
				}
				variation := uint64(g.dungeonFloor.Seed) ^ (uint64(stoneColumn) * 73856093) ^ (uint64(row) * 19349663)
				rl.DrawRectangle(x, y, tileSize, tileSize, floorColors[variation%4])
				rl.DrawRectangle(x, y+tileSize-1, tileSize, 1, grout)
				if verticalJoint {
					rl.DrawRectangle(x+tileSize-1, y, 1, tileSize, grout)
				}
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
	name := "Dungeon"
	if g.dungeonFloor.Layout == protocol.DungeonLayoutCastle {
		name = "Castle undercroft"
	}
	label := fmt.Sprintf("%s - Floor %d", name, g.dungeonFloor.Level)
	x := int32(rl.GetScreenWidth()) - rl.MeasureText(label, 20) - 22
	rl.DrawText(label, x, 20, 20, rl.RayWhite)
	combat := g.onlineState.Combat
	if combat == nil || len(combat.RoomWaves) == 0 || len(combat.ClosedRooms) != len(combat.RoomWaves) {
		return
	}
	player := protocol.Tile{Column: int(g.playerDest.X / tileSize), Row: int(g.playerDest.Y / tileSize)}
	for i, room := range g.dungeonFloor.Rooms {
		if room.Waves > 0 && combat.ClosedRooms[i] && room.Contains(player) {
			label := fmt.Sprintf("Wave %d / %d", combat.RoomWaves[i], room.Waves)
			x := int32(rl.GetScreenWidth()) - rl.MeasureText(label, 18) - 22
			rl.DrawText(label, x, 47, 18, rl.NewColor(255, 207, 123, 255))
			return
		}
	}
}
