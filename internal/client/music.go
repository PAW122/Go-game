package client

import (
	"math"
	"time"

	"game/internal/protocol"

	rl "github.com/gen2brain/raylib-go/raylib"
)

func (g *game) updateMusic() {
	if g.settings.MusicStream == nil || g.musicPaused {
		return
	}
	rl.UpdateMusicStream(g.music)
	epoch := g.onlineState.MusicEpoch
	if !g.onlineState.Online || g.onlineState.Room == "" || epoch == 0 {
		g.musicEpoch = 0
		return
	}
	now := time.Now()
	if epoch == g.musicEpoch && now.Before(g.musicCheck) {
		return
	}
	duration := float64(rl.GetMusicTimeLength(g.music))
	if duration <= 0 {
		return
	}
	target := protocol.MusicPosition(g.networkClock(), epoch, duration)
	current := float64(rl.GetMusicTimePlayed(g.music))
	drift := math.Mod(math.Abs(current-target), duration)
	drift = min(drift, duration-drift)
	if epoch != g.musicEpoch || drift > 0.16 {
		rl.SeekMusicStream(g.music, float32(target))
	}
	g.musicEpoch = epoch
	g.musicCheck = now.Add(time.Second)
}
