package client

import "time"

func (g *game) soloPaused() bool {
	return (g.pause.IsOpen() || g.assetInspector.IsOpen()) && (g.onlineState.Room == "" || len(g.onlineState.RoomMembers) == 1)
}

func (g *game) syncDungeonPause() {
	if g.online == nil || g.dungeonFloor == nil || !g.onlineState.RoomReady {
		g.dungeonPauseRetry = time.Time{}
		return
	}
	wantPaused := g.soloPaused()
	if wantPaused == (g.onlineState.DungeonClock.PausedAt != 0) {
		return
	}
	now := time.Now()
	if wantPaused == g.dungeonPauseRequest && now.Before(g.dungeonPauseRetry) {
		return
	}
	if g.online.SetDungeonPaused(wantPaused) {
		g.dungeonPauseRequest = wantPaused
		g.dungeonPauseRetry = now.Add(250 * time.Millisecond)
	}
}

func (g *game) dungeonClock() int64 {
	return g.onlineState.DungeonClock.Time(g.networkClock())
}
