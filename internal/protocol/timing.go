package protocol

import "math"

func AnimationFrame(at, started int64, moving bool) int {
	elapsed := max(int64(0), at-started)
	if moving {
		return int(elapsed / 133 % 4)
	}
	return int(elapsed / 750 % 2)
}

func MusicPosition(at, started int64, duration float64) float64 {
	if duration <= 0 {
		return 0
	}
	elapsed := float64(max(int64(0), at-started)) / 1000
	return math.Mod(elapsed, duration)
}
