package client

import (
	"slices"
	"time"

	"game/internal/controls"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (g *game) input() {
	handlingDungeonItems := false
	if !g.bowDrawStarted.IsZero() {
		defer func() {
			if !handlingDungeonItems {
				g.cancelDungeonBowDraw()
			}
		}()
	}
	g.movement = rl.Vector2{}
	g.moving = false
	escape := rl.IsKeyPressed(rl.KeyEscape)
	inspect := rl.IsKeyPressed(rl.KeyF8)
	if g.assetInspector.IsOpen() {
		if escape || inspect {
			g.assetInspector.Close()
		}
		return
	}
	if inspect && slices.Contains(g.bindings[:], int32(rl.KeyF8)) {
		inspect = rl.IsKeyDown(rl.KeyLeftControl) || rl.IsKeyDown(rl.KeyRightControl)
	}
	if inspect && !escape && len(g.assets) > 0 && !g.pause.IsOpen() && !g.inventoryOpen &&
		!g.lobbyMenu.IsOpen() && !g.dungeonShopOpen && !g.chatOpen {
		g.assetInspector.Open()
		return
	}
	if g.dungeonShopOpen && !escape {
		g.handleDungeonShop()
		return
	}
	for key := rl.GetKeyPressed(); key != rl.KeyNull; key = rl.GetKeyPressed() {
		if !escape && g.pause.Capturing() {
			g.pause.HandleKey(key, &g.bindings)
		}
	}
	if escape {
		if g.chatOpen {
			g.closeChat()
		} else if g.pause.IsOpen() {
			g.pause.Escape()
		} else if g.lobbyMenu.IsOpen() {
			g.lobbyMenu.Close()
		} else {
			g.dungeonShopOpen = false
			g.closeInventory()
			g.pause.Open()
		}
		return
	}
	if g.chatOpen {
		g.readChat()
		return
	}
	if g.pause.IsOpen() || g.lobbyMenu.IsOpen() {
		return
	}
	multiplayerTab := g.inventoryOpen && g.inventory.MultiplayerActive()
	if multiplayerTab && g.joinMenu.Editing() {
		g.joinMenu.HandleInput()
		return
	}
	if rl.IsKeyPressed(g.bindings.Key(controls.Inventory)) {
		if g.inventoryOpen {
			g.closeInventory()
		} else {
			g.inventoryOpen = true
		}
		return
	}
	if g.inventoryOpen {
		if multiplayerTab {
			g.joinMenu.HandleInput()
		}
		return
	}

	if g.onlineState.Room != "" && rl.IsKeyPressed(rl.KeySlash) {
		g.chatOpen = true
		for rl.GetCharPressed() != 0 {
			// Discard the slash that opened the input field.
		}
		return
	}
	if g.onlineState.DungeonClock.PausedAt != 0 {
		return
	}

	if g.dungeonFloor != nil {
		if rl.IsKeyPressed(g.bindings.Key(controls.ToggleMinimap)) {
			g.dungeonMapMode = (g.dungeonMapMode + 1) % minimapModeCount
		}
	}
	if !g.dungeonPlayerDown() {
		if g.dungeonFloor != nil {
			g.selectDungeonHotbar()
		}
		if rl.IsKeyPressed(rl.KeyE) && g.interact() {
			return
		}
		if g.dungeonFloor != nil {
			handlingDungeonItems = true
			g.useDungeonHotbarItem()
		}
	}
	g.readMovement()
	if rl.IsKeyPressed(g.bindings.Key(controls.ToggleMusic)) && g.settings.MusicStream != nil {
		g.musicPaused = !g.musicPaused
		if g.musicPaused {
			rl.PauseMusicStream(g.music)
		} else {
			rl.ResumeMusicStream(g.music)
			g.musicCheck = time.Time{}
		}
	}
}

func (g *game) readMovement() {
	speed := float32(playerSpeed)
	if g.dungeonPlayerDown() {
		speed = 240
	}
	if g.bindings.Down(controls.MoveUp) {
		g.movement.Y -= speed
		g.direction = 1
		g.moving = true
	}
	if g.bindings.Down(controls.MoveDown) {
		g.movement.Y += speed
		g.direction = 0
		g.moving = true
	}
	if g.bindings.Down(controls.MoveLeft) {
		g.movement.X -= speed
		g.direction = 2
		g.moving = true
	}
	if g.bindings.Down(controls.MoveRight) {
		g.movement.X += speed
		g.direction = 3
		g.moving = true
	}
}

func (g *game) closeInventory() {
	g.inventoryOpen = false
	g.joinMenu.Blur()
}
