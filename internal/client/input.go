package client

import (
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
	if g.dungeonShopOpen {
		g.handleDungeonShop()
		return
	}
	escape := rl.IsKeyPressed(rl.KeyEscape)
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

	if g.dungeonFloor != nil {
		if rl.IsKeyPressed(g.bindings.Key(controls.ToggleMinimap)) {
			g.dungeonMapMode = (g.dungeonMapMode + 1) % minimapModeCount
		}
		if g.dungeonPlayerDown() {
			if rl.IsKeyPressed(rl.KeyE) && g.online != nil {
				g.online.Leave()
			}
			return
		}
		g.selectDungeonHotbar()
	}
	if rl.IsKeyPressed(rl.KeyE) && g.interact() {
		return
	}
	if g.dungeonFloor != nil {
		handlingDungeonItems = true
		g.useDungeonHotbarItem()
	}
	if g.bindings.Down(controls.MoveUp) {
		g.movement.Y -= playerSpeed
		g.direction = 1
		g.moving = true
	}
	if g.bindings.Down(controls.MoveDown) {
		g.movement.Y += playerSpeed
		g.direction = 0
		g.moving = true
	}
	if g.bindings.Down(controls.MoveLeft) {
		g.movement.X -= playerSpeed
		g.direction = 2
		g.moving = true
	}
	if g.bindings.Down(controls.MoveRight) {
		g.movement.X += playerSpeed
		g.direction = 3
		g.moving = true
	}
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

func (g *game) closeInventory() {
	g.inventoryOpen = false
	g.joinMenu.Blur()
}
