package client

import (
	"fmt"

	"game/internal/protocol"

	"github.com/PAW122/Go-game/engine/sprite"
	rl "github.com/gen2brain/raylib-go/raylib"
)

type gameTexture struct {
	name, path string
	texture    *rl.Texture2D
}

func (g *game) assetTextures() []gameTexture {
	return []gameTexture{
		{"Player", "assets/Characters/Basic Charakter Spritesheet.png", &g.playerTexture},
		{"Combat items", "assets/dungeon/items.png", &g.combatItemTexture},
		{"Slime", "assets/dungeon/enemies/slime.png", &g.slimeTexture},
		{"Skeleton and variants", "assets/dungeon/enemies/skeleton.png", &g.skeletonTexture},
		{"Portal animation", "assets/lobby/puny-dungeon.png", &g.portalEffect},
		{"Grass tiles", "assets/Tilesets/Grass.png", &g.grass},
		{"Lobby terrain", "assets/lobby/terrain.png", &g.lobbyTerrain},
		{"Chest tiles", "assets/Objects/Chest.png", &g.chest},
		{"Portal", "assets/lobby/portal.png", &g.portal},
		{"Mailbox", "assets/lobby/mailbox.png", &g.mailbox},
		{"Doors", "assets/lobby/doors.png", &g.inviteDoor},
		{"Book interface", "assets/Pixel_Paper_v1.0/2 Spritesheet/1_v2.png", &g.book},
		{"Heart", "assets/Objects/hart.png", &g.heart},
		{"Basic tools", "assets/Objects/Basic_tools_and_meterials.png", &g.tools},
	}
}

func (g *game) loadAssets() error {
	textures := g.assetTextures()
	for _, item := range textures {
		*item.texture = rl.LoadTexture(item.path)
		if !rl.IsTextureReady(*item.texture) {
			return fmt.Errorf("could not load texture %q", item.path)
		}
	}

	g.assets = make([]sprite.Sprite, 0, len(textures))
	for _, item := range textures {
		g.assets = append(g.assets, sprite.Sprite{
			Name:  item.name,
			Atlas: sprite.Atlas{Name: item.name, Path: item.path, Texture: *item.texture},
			Clips: g.assetClips(item.texture),
		})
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

func (g *game) assetClips(texture *rl.Texture2D) []sprite.Clip {
	switch texture {
	case &g.playerTexture:
		return playerSpriteClips()
	case &g.combatItemTexture:
		return combatItemClips()
	case &g.slimeTexture:
		return []sprite.Clip{slimeIdleClip}
	case &g.skeletonTexture:
		return []sprite.Clip{{Name: "Idle", Frames: []sprite.Frame{enemyAtlasFrame(protocol.EnemySkeleton, 0)}}}
	case &g.portalEffect:
		return []sprite.Clip{portalIdleClip}
	case &g.grass, &g.lobbyTerrain:
		return []sprite.Clip{mapTileClip(*texture, tileSize)}
	case &g.chest:
		return []sprite.Clip{mapTileClip(*texture, frameSize)}
	default:
		source := rl.NewRectangle(0, 0, float32(texture.Width), float32(texture.Height))
		return []sprite.Clip{{Name: "Full texture", Frames: []sprite.Frame{{Source: source}}}}
	}
}

func (g *game) unloadAssets() {
	if g.settings.MusicStream != nil {
		rl.UnloadMusicStream(g.music)
	}
	if rl.IsAudioDeviceReady() {
		rl.CloseAudioDevice()
	}
	for _, item := range g.assetTextures() {
		if rl.IsTextureReady(*item.texture) {
			rl.UnloadTexture(*item.texture)
		}
	}
}
