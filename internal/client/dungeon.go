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
		g.itemCooldown = hotbarCooldown{}
	}
	g.dungeonFloor = floor
	g.dungeonObstacles = nil
	if len(floor.Obstacles) != 0 {
		g.dungeonObstacles = make([]protocol.DungeonObstacleKind, len(floor.Tiles))
		for _, obstacle := range floor.Obstacles {
			tile := obstacle.Tile
			g.dungeonObstacles[tile.Row*floor.Width+tile.Column] = obstacle.Kind
		}
	}
	g.dungeonCrateIndex = nil
	if len(floor.Crates) != 0 {
		g.dungeonCrateIndex = make([]int, len(floor.Tiles))
		for i, tile := range floor.Crates {
			g.dungeonCrateIndex[tile.Row*floor.Width+tile.Column] = i + 1
		}
	}
	g.dungeonDoorIndex = nil
	g.dungeonGates = buildDungeonGateRuns(floor)
	if len(floor.Doors) != 0 {
		g.dungeonDoorIndex = make([]int, len(floor.Tiles))
		for i, door := range floor.Doors {
			g.dungeonDoorIndex[door.Tile.Row*floor.Width+door.Tile.Column] = i + 1
		}
	}
	g.dungeonMap.reset(floor)
	g.dungeonMap.discover(floor, spawn)
	g.enterScene(zone, world, tileCenter(spawn.Column, spawn.Row))
}

func dungeonSpawnTile(floor *protocol.DungeonFloor, slot int) protocol.Tile {
	spaced := []protocol.Tile{floor.Spawn}
	var nearby []protocol.Tile
	obstacles := make(map[protocol.Tile]bool, len(floor.Obstacles))
	for _, obstacle := range floor.Obstacles {
		obstacles[obstacle.Tile] = true
	}
	// Generated floors reserve a 9×9 area. Prefer two-tile gaps between
	// players, then use the intervening tiles if the party is larger.
	for radius := 1; radius <= 4; radius++ {
		for row := -radius; row <= radius; row++ {
			for column := -radius; column <= radius; column++ {
				if max(column, -column, row, -row) != radius {
					continue
				}
				tile := protocol.Tile{Column: floor.Spawn.Column + column, Row: floor.Spawn.Row + row}
				if !floor.Walkable(tile) || tile == floor.Exit || obstacles[tile] {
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
	topLeft := rl.GetScreenToWorld2D(rl.Vector2{}, g.camera)
	bottomRight := rl.GetScreenToWorld2D(rl.NewVector2(float32(rl.GetScreenWidth()), float32(rl.GetScreenHeight())), g.camera)
	if g.elevatedDungeon() {
		// A wide or tall object can enter the view before its ground anchor does.
		topLeft.X -= 64
		bottomRight.X += 64
		bottomRight.Y += 96
	}
	return topLeft, bottomRight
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
