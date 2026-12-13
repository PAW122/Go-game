package protocol

const (
	MaxDungeonObstacles = 100
	DungeonSpikeDamage  = 10
)

type DungeonObstacleKind string

const (
	ObstacleSpikes DungeonObstacleKind = "spikes"
	ObstacleWater  DungeonObstacleKind = "water"
)

// DungeonObstacle occupies a floor tile. Water prevents movement, spikes can be crossed.
type DungeonObstacle struct {
	Tile Tile                `json:"tile"`
	Kind DungeonObstacleKind `json:"kind"`
}

type SpikePhase uint8

const (
	SpikesDown SpikePhase = iota
	SpikesWarning
	SpikesRaised
)

// DungeonSpikePhase uses the dungeon's pause-aware clock in milliseconds.
func DungeonSpikePhase(seed, now int64) SpikePhase {
	const cycle = 2400
	offset := int64(uint64(seed) % cycle)
	position := (now%cycle + offset + cycle) % cycle
	switch {
	case position >= 1750:
		return SpikesRaised
	case position >= 1150:
		return SpikesWarning
	default:
		return SpikesDown
	}
}

func (floor *DungeonFloor) validObstacles(occupied map[Tile]struct{}) bool {
	if len(floor.Obstacles) > MaxDungeonObstacles {
		return false
	}
	for _, obstacle := range floor.Obstacles {
		if obstacle.Kind != ObstacleSpikes && obstacle.Kind != ObstacleWater {
			return false
		}
		if _, blocked := occupied[obstacle.Tile]; blocked || !floor.Walkable(obstacle.Tile) {
			return false
		}
		occupied[obstacle.Tile] = struct{}{}
	}
	return true
}
