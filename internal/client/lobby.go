package client

import (
	"encoding/json"
	"errors"
	"os"
	"time"

	"game/internal/protocol"
	"game/internal/ui"
	"game/internal/worldmap"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type station struct {
	column, row int
	label       string
	page        ui.LobbyPage
}

var lobbyStations = []station{
	{column: 16, row: 5, label: "Start Game", page: ui.LobbyStart},
	{column: 8, row: 13, label: "Mailbox", page: ui.LobbyMailbox},
	{column: 24, row: 13, label: "Invite to Lobby", page: ui.LobbyInvite},
}

// The return portal on the practice map switches scenes without opening a book.
var practiceStations = []station{{column: 10, row: 15, label: "Return to Lobby"}}

func loadLobbyNotices(path string) ([]ui.LobbyNotice, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var notices []ui.LobbyNotice
	err = json.Unmarshal(data, &notices)
	return notices, err
}

func tileCenter(column, row int) rl.Vector2 {
	return rl.NewVector2(float32(column*tileSize+tileSize/2), float32(row*tileSize+tileSize/2))
}

func (g *game) enterWorld(zone string) {
	g.dungeonFloor = nil
	g.dungeonObstacles = nil
	g.dungeonCrateIndex = nil
	g.dungeonDoorIndex = nil
	g.dungeonGates = nil
	g.dungeonMap = dungeonMinimap{}
	if zone == protocol.WorldPractice {
		g.recordDiscoveries(protocol.DungeonDiscoveries{Items: []protocol.ItemKind{protocol.ItemAxe}})
		g.enterScene(zone, g.practiceWorld, g.practiceSpawn())
		return
	}
	g.enterScene(zone, g.lobbyWorld, g.lobbySpawn())
}

func (g *game) enterScene(zone string, world worldmap.Map, spawn rl.Vector2) {
	g.dungeonShopOpen = false
	g.zone, g.world = zone, world
	g.playerDest.X, g.playerDest.Y = spawn.X, spawn.Y
	g.direction, g.frame, g.animationStart = 0, 0, 0
	g.lastPosition = protocol.PlayerState{}
	g.bowDrawStarted = time.Time{}
	g.playerSrc.X, g.playerSrc.Y = 0, 0
	g.movement = rl.Vector2{}
	g.moving = false
	g.closeChat()
	g.lobbyMenu.Close()
	g.updateCamera()
}

func (g *game) lobbySpawn() rl.Vector2 {
	columns := [...]int{16, 14, 18, 12, 20}
	slot := g.spawnSlot() % (2 * len(columns))
	column, row := columns[slot%len(columns)], 20-2*(slot/len(columns))
	if g.lobbyWorld.Walkable(column, row) {
		return tileCenter(column, row)
	}
	return tileCenter(16, 20)
}

func (g *game) practiceSpawn() rl.Vector2 {
	columns := [...]int{10, 8, 12, 6, 14, 4, 16, 2, 18}
	slot := g.spawnSlot() % (3 * len(columns))
	column, row := columns[slot%len(columns)], 7-2*(slot/len(columns))
	if g.practiceWorld.Walkable(column, row) {
		return tileCenter(column, row)
	}
	return tileCenter(10, 7)
}

func (g *game) spawnSlot() int {
	for index, member := range g.onlineState.RoomMembers {
		if member.ID == g.onlineState.ID {
			return index
		}
	}
	return 0
}

func (g *game) updateCamera() {
	if g.zone == protocol.WorldLobby {
		width, height := float32(g.world.Width*tileSize), float32(g.world.Height*tileSize)
		g.camera.Target = rl.NewVector2(width/2, height/2)
		g.camera.Zoom = min(float32(rl.GetScreenWidth())/(width+20), float32(rl.GetScreenHeight())/(height+40))
		return
	}
	g.camera.Target = rl.NewVector2(g.playerDest.X, g.playerDest.Y)
	g.camera.Zoom = 1.65
}

func (g *game) stations() []station {
	if g.zone == protocol.WorldLobby {
		return lobbyStations
	}
	if g.dungeonFloor != nil {
		exit := g.dungeonFloor.Exit
		return []station{{column: exit.Column, row: exit.Row, label: "Next floor"}}
	}
	return practiceStations
}

func (g *game) nearbyStation() int {
	if g.dungeonPlayerDown() {
		return -1
	}
	radius := 36
	if g.dungeonFloor != nil {
		// Leave room for the interval between position updates to the server.
		radius = 30
	}
	nearest, maxDistance := -1, float32(radius*radius)
	for index, object := range g.stations() {
		point := tileCenter(object.column, object.row)
		dx, dy := point.X-g.playerDest.X, point.Y-g.playerDest.Y
		if distance := dx*dx + dy*dy; distance <= maxDistance {
			nearest, maxDistance = index, distance
		}
	}
	return nearest
}

func (g *game) interact() bool {
	if g.dungeonPlayerDown() {
		return false
	}
	if g.interactDungeonFeature() {
		return true
	}
	index := g.nearbyStation()
	if index == -1 {
		return false
	}
	object := g.stations()[index]
	if g.dungeonFloor != nil {
		g.requestNextDungeonFloor()
		return true
	}
	if g.zone == protocol.WorldPractice {
		g.requestWorld(protocol.WorldLobby)
		return true
	}
	g.lobbyStatus = ""
	if object.page == ui.LobbyStart {
		g.lobbyStatus = "Explore the dungeon and find the portal to the next floor."
	}
	g.lobbyMenu.Open(object.page)
	return true
}

func (g *game) lobbyView() ui.LobbyView {
	var start func()
	status := g.lobbyStatus
	switch {
	case !g.dungeonEntryUntil.IsZero():
		status = "Opening the dungeon..."
	case g.onlineState.Room != "" && g.onlineState.Host != g.onlineState.ID:
		status = "Waiting for the lobby host to start."
	default:
		start = g.startDungeon
	}
	return ui.LobbyView{
		Notices:     g.notices,
		Start:       start,
		Status:      status,
		Connected:   g.onlineState.Online,
		Multiplayer: &g.joinMenu,
	}
}

func (g *game) requestWorld(zone string) {
	if g.onlineState.Room == "" {
		g.enterWorld(zone)
		return
	}
	if g.onlineState.Host != g.onlineState.ID {
		g.notify("The host controls the shared portal.")
		return
	}
	if !g.online.SetWorld(zone) {
		g.notify("Waiting for the server connection.")
	}
}
