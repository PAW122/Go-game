package protocol

const ActionDungeonPause = "dungeon_pause"

// DungeonClock keeps combat timestamps independent of time spent in the solo pause menu.
type DungeonClock struct {
	PausedAt     int64 `json:"paused_at,omitempty"`
	PausedMillis int64 `json:"paused_millis,omitempty"`
}

func (clock DungeonClock) Time(serverNow int64) int64 {
	if clock.PausedAt != 0 {
		serverNow = clock.PausedAt
	}
	return serverNow - clock.PausedMillis
}
