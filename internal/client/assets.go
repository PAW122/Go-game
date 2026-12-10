package client

import (
	"fmt"

	"game/internal/assetsmanager"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (g *game) loadAssets() error {
	for _, item := range []struct {
		path    string
		texture *rl.Texture2D
	}{
		{"assets/Tilesets/Grass.png", &g.grass},
		{"assets/Objects/Chest.png", &g.chest},
		{"assets/lobby/terrain.png", &g.lobbyTerrain},
		{"assets/lobby/portal.png", &g.portal},
		{"assets/lobby/puny-dungeon.png", &g.portalEffect},
		{"assets/lobby/mailbox.png", &g.mailbox},
		{"assets/lobby/doors.png", &g.inviteDoor},
		{"assets/Characters/Basic Charakter Spritesheet.png", &g.playerTexture},
		{"assets/dungeon/enemies/slime.png", &g.slimeTexture},
		{"assets/dungeon/enemies/skeleton.png", &g.skeletonTexture},
		{"assets/dungeon/items.png", &g.combatItemTexture},
		{"assets/Objects/hart.png", &g.heart},
		{"assets/Pixel_Paper_v1.0/2 Spritesheet/1_v2.png", &g.book},
		{"assets/Objects/Basic_tools_and_meterials.png", &g.tools},
	} {
		*item.texture = rl.LoadTexture(item.path)
		if !rl.IsTextureReady(*item.texture) {
			return fmt.Errorf("could not load texture %q", item.path)
		}
	}

	g.assets = assetsmanager.NewAssetManager()
	g.assets.LoadTexture("items_basic_SpriteSheet", &g.tools)
	g.assets.LoadTexture("basic_player_SpriteSheet", &g.playerTexture)
	g.assets.LoadTexture("grass_SpriteSheet", &g.grass)
	g.assets.LoadTexture("heart_SpriteSheet", &g.heart)
	g.assets.LoadTexture("eqSprite_SpriteSheet", &g.book)

	var idleAnimations []assetsmanager.Animation
	for i, direction := range []string{"down", "up", "left", "right"} {
		y := float32(i * frameSize)
		idleAnimations = append(idleAnimations, assetsmanager.Animation{
			Name: "Idle_" + direction,
			Frames: []assetsmanager.AssetsCoordinates{
				{Y: y, Width: frameSize, Height: frameSize},
				{X: frameSize, Y: y, Width: frameSize, Height: frameSize},
			},
		})
	}
	for _, asset := range []struct {
		name       string
		texture    string
		idle       assetsmanager.AssetsCoordinates
		animations []assetsmanager.Animation
	}{
		{"items_basic_axe_obj", "items_basic_SpriteSheet", assetsmanager.AssetsCoordinates{X: 17, Width: 16, Height: 16}, nil},
		{"basic_player_Asset_obj", "basic_player_SpriteSheet", assetsmanager.AssetsCoordinates{Width: frameSize, Height: frameSize}, idleAnimations},
		{"Heart_Asset_Obj", "heart_SpriteSheet", assetsmanager.AssetsCoordinates{Width: 7, Height: 5}, nil},
		{"EqBook_progress_bar_empty_1_Asset_Obj", "eqSprite_SpriteSheet", assetsmanager.AssetsCoordinates{X: 448, Y: 2981, Width: 12, Height: 7}, nil},
	} {
		if err := g.assets.CreateAsset(asset.name, asset.texture, len(asset.animations) > 0, asset.idle, asset.animations); err != nil {
			return err
		}
	}

	if g.settings.MusicDisabled {
		return nil
	}
	rl.InitAudioDevice()
	if rl.IsAudioDeviceReady() {
		g.music = rl.LoadMusicStream("assets/Avery's Farm.mp3")
		if rl.IsMusicReady(g.music) {
			g.settings.MusicStream = &g.music
			rl.SetAudioStreamVolume(g.music.Stream, g.settings.AudioVolume)
			rl.PlayMusicStream(g.music)
		}
	}
	return nil
}

func (g *game) unloadAssets() {
	if g.settings.MusicStream != nil {
		rl.UnloadMusicStream(g.music)
	}
	if rl.IsAudioDeviceReady() {
		rl.CloseAudioDevice()
	}
	for _, texture := range []rl.Texture2D{
		g.tools, g.book, g.heart, g.combatItemTexture, g.skeletonTexture, g.slimeTexture, g.playerTexture,
		g.inviteDoor, g.mailbox, g.portalEffect, g.portal, g.lobbyTerrain, g.chest, g.grass,
	} {
		if rl.IsTextureReady(texture) {
			rl.UnloadTexture(texture)
		}
	}
}
