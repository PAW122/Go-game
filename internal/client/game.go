package client

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"game/internal/assetsmanager"
	"game/internal/controls"
	"game/internal/gameclient"
	"game/internal/interactions/mouse"
	"game/internal/player"
	"game/internal/protocol"
	"game/internal/types"
	"game/internal/ui"
	"game/internal/worldmap"
	"game/server"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	screenWidth  = 1620
	screenHeight = 860
	tileSize     = protocol.TileSize
	frameSize    = 48
	playerSpeed  = 180
)

type game struct {
	world           worldmap.Map
	lobbyWorld      worldmap.Map
	practiceWorld   worldmap.Map
	zone            string
	assets          *assetsmanager.AssetsManager
	grass           rl.Texture2D
	chest           rl.Texture2D
	lobbyTerrain    rl.Texture2D
	portal          rl.Texture2D
	portalEffect    rl.Texture2D
	mailbox         rl.Texture2D
	inviteDoor      rl.Texture2D
	playerTexture   rl.Texture2D
	slimeTexture    rl.Texture2D
	skeletonTexture rl.Texture2D
	heart           rl.Texture2D
	book            rl.Texture2D
	tools           rl.Texture2D
	music           rl.Music
	musicPaused     bool
	musicEpoch      int64
	musicCheck      time.Time
	chatFont        rl.Font

	playerSrc, playerDest rl.Rectangle
	moving, wasMoving     bool
	direction             int
	movement              rl.Vector2
	frame                 int
	animationStart        int64
	animationDirection    int
	camera                rl.Camera2D

	inventoryOpen         bool
	inventory             ui.Inventory
	pause                 ui.PauseMenu
	bindings              controls.Bindings
	quit                  bool
	buttons               types.ButtonList
	stats                 types.PlayerObj
	settings              types.Settings
	lobbyMenu             ui.LobbyMenu
	notices               []ui.LobbyNotice
	lobbyStatus           string
	dungeonFloor          *protocol.DungeonFloor
	localLobby            *server.Lobby
	dungeonEntryUntil     time.Time
	waitingToEnterDungeon bool

	online       *gameclient.Online
	onlineState  gameclient.OnlineSnapshot
	name         string
	joinMenu     ui.MultiplayerMenu
	lastPosition protocol.PlayerState
	chatOpen     bool
	chatDraft    []rune
	chatError    string
	actionNotice string
	noticeUntil  time.Time
}

func Run(address gameclient.OnlineAddress, name string, noMusic bool) error {
	g := game{
		name:     name,
		joinMenu: ui.NewMultiplayerMenu(),
	}
	g.joinMenu.OnJoin = g.joinServer
	g.joinMenu.OnDisconnect = func() {
		leftRoom := g.onlineState.Room != ""
		g.disconnect()
		if leftRoom {
			g.enterWorld(protocol.WorldLobby)
		}
	}
	g.connect(address)
	defer g.disconnect()

	var err error
	g.lobbyWorld, err = worldmap.Load("maps/lobby.map")
	if err != nil {
		return fmt.Errorf("load lobby: %w", err)
	}
	g.practiceWorld, err = worldmap.Load("maps/one.map")
	if err != nil {
		return fmt.Errorf("load practice map: %w", err)
	}
	g.notices, err = loadLobbyNotices("assets/lobby/notices.json")
	if err != nil {
		return fmt.Errorf("load lobby notices: %w", err)
	}

	rl.InitWindow(screenWidth, screenHeight, "Pawiu Game")
	if !rl.IsWindowReady() {
		return fmt.Errorf("could not initialize the game window")
	}
	defer rl.CloseWindow()
	rl.SetExitKey(0)
	rl.SetTargetFPS(60)

	configPath := ""
	if dir, err := os.UserConfigDir(); err == nil {
		configPath = filepath.Join(dir, "Go-game", "settings.json")
	} else {
		log.Printf("player settings: %v", err)
	}
	initial, err := readPreferences(configPath)
	if err != nil {
		log.Printf("read player settings: %v", err)
	}
	g.bindings = initial.bindings
	g.settings = types.Settings{
		AudioVolume: initial.volume, MusicDisabled: noMusic, ItemListMaxSlots: 64, ShowFPS: initial.showFPS,
	}
	g.stats = player.GetDefaultStats()
	g.playerSrc = rl.NewRectangle(0, 0, frameSize, frameSize)
	g.playerDest = rl.NewRectangle(0, 0, 100, 100)
	g.camera = rl.NewCamera2D(rl.NewVector2(screenWidth/2, screenHeight/2), rl.Vector2{}, 0, 1.5)
	g.enterWorld(protocol.WorldLobby)

	defer g.unloadAssets()
	if err := g.loadAssets(); err != nil {
		return err
	}
	g.loadChatFont()
	defer g.unloadChatFont()

	for !g.quit && !rl.WindowShouldClose() {
		g.pollOnline()
		g.input()
		if g.zone == protocol.WorldPractice && !g.pause.IsOpen() && !g.inventoryOpen && !g.lobbyMenu.IsOpen() && !g.chatOpen {
			mouseinteraction.UseItem(rl.IsMouseButtonPressed(rl.MouseButtonLeft), rl.IsMouseButtonPressed(rl.MouseButtonRight))
		}
		g.update()
		g.updateMusic()
		g.publishPosition()
		g.render(g.onlineState.Players)
	}
	current := preferences{bindings: g.bindings, volume: g.settings.AudioVolume, showFPS: g.settings.ShowFPS}
	if configPath != "" && current != initial {
		if err := current.save(configPath); err != nil {
			log.Printf("save player settings: %v", err)
		}
	}
	return nil
}

func (g *game) position() protocol.PlayerState {
	return protocol.PlayerState{
		X:         g.playerDest.X,
		Y:         g.playerDest.Y,
		Direction: g.direction,
		World:     g.zone,
		Moving:    g.moving,
	}
}

func (g *game) render(remotePlayers []protocol.PlayerState) {
	rl.BeginDrawing()
	background := rl.NewColor(147, 211, 196, 255)
	if g.zone == protocol.WorldLobby {
		background = rl.NewColor(24, 55, 74, 255)
	} else if g.dungeonFloor != nil {
		background = rl.NewColor(20, 19, 27, 255)
	}
	rl.ClearBackground(background)
	rl.BeginMode2D(g.camera)
	g.drawScene(remotePlayers)
	if g.zone == protocol.WorldPractice {
		ui.DrawHealth(g.assets, g.stats, g.camera)
	}
	rl.EndMode2D()
	g.buttons = g.buttons[:0]
	if g.pause.IsOpen() {
		g.pause.Draw(g.book, &g.bindings, &g.settings, &g.buttons, func() { g.quit = true })
	} else if g.inventoryOpen {
		g.inventory.Draw(g.book, &g.buttons, &g.settings, &g.joinMenu)
	} else if g.lobbyMenu.IsOpen() {
		g.lobbyMenu.Draw(g.book, &g.buttons, g.lobbyView())
	} else {
		g.drawStationLabels()
		g.drawChat(remotePlayers)
		g.drawDungeonLevel()
	}
	g.handleButtons()
	g.drawOnlineNotice()
	if g.settings.ShowFPS {
		rl.DrawRectangle(10, 10, 112, 33, rl.NewColor(18, 30, 36, 235))
		rl.DrawFPS(17, 16)
	}
	rl.EndDrawing()
}

func (g *game) handleButtons() {
	if !rl.IsMouseButtonPressed(rl.MouseLeftButton) {
		return
	}
	mouse := rl.GetMousePosition()
	for _, button := range g.buttons {
		if rl.CheckCollisionPointRec(mouse, button.Rect) {
			button.Action()
			return
		}
	}
}
